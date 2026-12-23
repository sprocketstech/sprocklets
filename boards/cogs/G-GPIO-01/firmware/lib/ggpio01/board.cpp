#include <SprockletCore.h>

#include "board.h"

// IO1 = PB4 (ADC2, OC1B), IO2 = PB3 (ADC3). PB3's only timer output is the inverse of OC1B, so it has no
// PWM of its own.
static const uint8_t PIN_BIT[2] = {PB4, PB3};
static const uint8_t ANALOG_PIN[2] = {A2, A3};

#define DEBOUNCE_MS 20

// The host reads the two bytes of an analog result in separate transactions. Results stay unchanged this
// long, so at most one update falls into a read, and reading high, low, high detects it.
#define ANALOG_MS 50
#define MAX_SAMPLES 64 // 64 x 1023 still fits the uint16_t sum

GGPIO01::GGPIO01()
{
}

GGPIO01::~GGPIO01()
{
}

void GGPIO01::onBoot()
{
  // The pins stay as they are after reset (floating) until the host sets a mode.
  init();
}

void GGPIO01::onSetup()
{
  memset(_channels, 0, sizeof(_channels)); // GGPIO01_MODE_OFF
  _lastAnalog = (uint16_t)millis();

  // Timer1 as on G-LED-5V: 8 MHz / 8 / 256 = 3.9 kHz on PB4 (OC1B), inverted, so 255 is off.
  OCR1C = 255;
  OCR1B = 255;
  // COM1A = 3 hands PB1 (CPGM_OUT) to OC1A. With OCR1A at 0 that output is steadily high, which the next
  // cog needs: a low pulse there would reset the rest of the chain. Never write another value.
  OCR1A = 0;
  TCCR1 = (1 << CTC1) | (1 << PWM1A) | (3 << COM1A0) | (0b0100 << CS10);
  // PWM mode, but OC1B is only connected to PB4 while IO1 is in PWM mode.
  GTCCR = 1 << PWM1B;
}

void GGPIO01::onLoop()
{
  update(0);
  update(1);

  if ((uint16_t)((uint16_t)millis() - _lastAnalog) >= ANALOG_MS)
  {
    _lastAnalog = (uint16_t)millis();
    publishAnalog(0);
    publishAnalog(1);
  }
}

void GGPIO01::onRegisterUpdate(uint8_t registerNumber)
{
  // Can run in the I2C interrupt, so the pins are left to onLoop().
}

void GGPIO01::update(uint8_t i)
{
  // Mode first: if a write lands in between, the new output value is used with the old mode, never the
  // old value with the new mode.
  uint8_t mode = getRegisters()[GGPIO01_IO1_MODE_REGISTER + i];
  uint8_t output = getRegisters()[GGPIO01_IO1_OUTPUT_REGISTER + i];

  // Host-writable: anything unknown is off.
  if (mode > GGPIO01_MODE_PWM || (mode == GGPIO01_MODE_PWM && i != 0))
  {
    mode = GGPIO01_MODE_OFF;
  }

  if (mode == GGPIO01_MODE_PWM)
  {
    OCR1B = 255 - output;
  }
  else if (mode == GGPIO01_MODE_OUTPUT)
  {
    uint8_t mask = 1 << PIN_BIT[i];
    // The I2C interrupt changes other bits of DDRB and PORTB, so a read-modify-write must not be interrupted.
    cli();
    if (output)
    {
      PORTB |= mask;
    }
    else
    {
      PORTB &= ~mask;
    }
    sei();
  }

  if (mode != _channels[i].mode)
  {
    enterMode(i, mode);
  }

  switch (mode)
  {
  case GGPIO01_MODE_INPUT:
  case GGPIO01_MODE_INPUT_PULLUP:
    readDigital(i);
    break;
  case GGPIO01_MODE_ANALOG:
    sampleAnalog(i);
    break;
  }
}

void GGPIO01::enterMode(uint8_t i, uint8_t mode)
{
  uint8_t mask = 1 << PIN_BIT[i];

  cli();
  if (mode == GGPIO01_MODE_PWM)
  {
    GTCCR |= 3 << COM1B0;
    DDRB |= mask;
  }
  else if (mode == GGPIO01_MODE_OUTPUT)
  {
    // update() has already set the level.
    if (i == 0)
    {
      GTCCR &= ~(3 << COM1B0);
    }
    DDRB |= mask;
  }
  else
  {
    DDRB &= ~mask;
    if (i == 0)
    {
      GTCCR &= ~(3 << COM1B0);
    }
    if (mode == GGPIO01_MODE_INPUT_PULLUP)
    {
      PORTB |= mask;
    }
    else
    {
      PORTB &= ~mask;
    }
  }
  sei();

  if (i == 0 && mode != GGPIO01_MODE_PWM)
  {
    OCR1B = 255; // the next PWM mode starts from off
  }

  Channel &c = _channels[i];
  c.mode = mode;
  c.settled = false;
  c.level = PINB & mask;
  c.levelSince = (uint16_t)millis();
  c.sum = 0;
  c.samples = 0;
  getRegisters()[GGPIO01_IO1_STATE_REGISTER + i] = 0;
  getRegisters()[GGPIO01_IO1_COUNT_REGISTER + i] = 0;
  setRegister<uint16_t>(GGPIO01_IO1_ANALOG_REGISTER + 2 * i, 0);
}

void GGPIO01::readDigital(uint8_t i)
{
  Channel &c = _channels[i];
  bool level = PINB & (1 << PIN_BIT[i]);
  uint16_t now = (uint16_t)millis();
  if (level != c.level)
  {
    c.level = level;
    c.levelSince = now;
    return;
  }
  if ((uint16_t)(now - c.levelSince) < DEBOUNCE_MS)
  {
    return;
  }
  volatile uint8_t &state = getRegisters()[GGPIO01_IO1_STATE_REGISTER + i];
  if (!c.settled)
  {
    // The level found at the start is not a change.
    c.settled = true;
    state = level;
  }
  else if (state != level)
  {
    state = level;
    volatile uint8_t &count = getRegisters()[GGPIO01_IO1_COUNT_REGISTER + i];
    count = count + 1;
  }
}

void GGPIO01::sampleAnalog(uint8_t i)
{
  // One sample (about 0.1 ms) per loop, so the I2C bus is still served in between.
  Channel &c = _channels[i];
  if (c.samples < MAX_SAMPLES)
  {
    c.sum += analogRead(ANALOG_PIN[i]);
    ++c.samples;
  }
}

void GGPIO01::publishAnalog(uint8_t i)
{
  Channel &c = _channels[i];
  if (c.samples)
  {
    setRegister<uint16_t>(GGPIO01_IO1_ANALOG_REGISTER + 2 * i, c.sum / c.samples);
    c.sum = 0;
    c.samples = 0;
  }
}
