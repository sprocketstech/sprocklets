#include <SprockletCore.h>

#include "board.h"

// Each pin feeds an optocoupler LED to GND, so high = relay on. From reset until onSetup() the pins float
// and both relays are off.
static const uint8_t PIN_BIT[2] = {PB4, PB3};

#define ANY_WRITE 0x80

GRLY01::GRLY01()
{
}

GRLY01::~GRLY01()
{
}

void GRLY01::onBoot()
{
  init();
  // Not in onSetup(): the host's first writes can arrive before that runs.
  memset(_relays, 0, sizeof(_relays));
  _written = 0;
  _lastWrite = millis();
  // The other relay may have been on until this reset, so the interlock time counts from here.
  _relays[0].offSince = _relays[1].offSince = _lastWrite;
}

void GRLY01::onSetup()
{
  for (uint8_t i = 0; i < 2; ++i)
  {
    uint8_t mask = 1 << PIN_BIT[i];
    // The I2C interrupt changes other bits of DDRB and PORTB, so a read-modify-write must not be interrupted.
    cli();
    PORTB &= ~mask;
    DDRB |= mask;
    sei();
  }
}

void GRLY01::onRegisterUpdate(uint8_t registerNumber)
{
  // Can run in the I2C interrupt, so the work is left to onLoop().
  uint8_t bit = ANY_WRITE;
  if (registerNumber == GRLY01_RELAY1_REGISTER)
  {
    bit |= 1;
  }
  else if (registerNumber == GRLY01_RELAY2_REGISTER)
  {
    bit |= 2;
  }
  _written = _written | bit;
}

void GRLY01::onLoop()
{
  uint32_t now = millis();
  volatile uint8_t *registers = getRegisters();
  uint8_t level[2], pulse[2];

  // One write may set several registers: take them all, or none.
  cli();
  uint8_t written = _written;
  _written = 0;
  for (uint8_t i = 0; i < 2; ++i)
  {
    pulse[i] = registers[GRLY01_PULSE1_REGISTER + i];
    registers[GRLY01_PULSE1_REGISTER + i] = 0;
    if (pulse[i])
    {
      registers[GRLY01_RELAY1_REGISTER + i] = 0; // it ends off
    }
    level[i] = registers[GRLY01_RELAY1_REGISTER + i];
  }
  uint8_t interlock = registers[GRLY01_INTERLOCK_REGISTER];
  uint8_t hostTimeout = registers[GRLY01_HOST_TIMEOUT_REGISTER];
  sei();

  if (written)
  {
    _lastWrite = now;
  }

  uint8_t requested = 0; // relays the host has just asked to switch on
  for (uint8_t i = 0; i < 2; ++i)
  {
    Relay &r = _relays[i];
    if (pulse[i])
    {
      r.wanted = true;
      r.pulse = pulse[i] * 100u;
      r.pulseStart = now; // again when the output switches on, if it is off now
      requested |= 1 << i;
    }
    else if (written & (1 << i))
    {
      r.wanted = level[i];
      r.pulse = 0;
      if (level[i])
      {
        requested |= 1 << i;
      }
    }
  }

  if (hostTimeout && now - _lastWrite >= hostTimeout * 1000ul)
  {
    drop(0);
    drop(1);
  }

  if (interlock && _relays[0].wanted && _relays[1].wanted)
  {
    // The last request wins. Without a last one, neither relay is safe to pick.
    if (requested != 1)
    {
      drop(0);
    }
    if (requested != 2)
    {
      drop(1);
    }
  }

  for (uint8_t i = 0; i < 2; ++i)
  {
    Relay &r = _relays[i];
    if (r.on && r.pulse && now - r.pulseStart >= r.pulse)
    {
      drop(i);
    }
  }

  // Off before on, so that both are never on together.
  for (uint8_t i = 0; i < 2; ++i)
  {
    Relay &r = _relays[i];
    if (r.on && !r.wanted)
    {
      drive(i, false);
      r.offSince = now;
    }
  }
  for (uint8_t i = 0; i < 2; ++i)
  {
    Relay &r = _relays[i];
    const Relay &other = _relays[1 - i];
    if (r.wanted && !r.on && (!interlock || (!other.on && now - other.offSince >= interlock * 100ul)))
    {
      drive(i, true);
      r.pulseStart = now;
    }
  }
}

void GRLY01::drop(uint8_t i)
{
  _relays[i].wanted = false;
  _relays[i].pulse = 0;
  // Show the host that the relay is off, but don't lose a request that has just arrived.
  cli();
  if (!(_written & (1 << i)))
  {
    getRegisters()[GRLY01_RELAY1_REGISTER + i] = 0;
  }
  sei();
}

void GRLY01::drive(uint8_t i, bool on)
{
  uint8_t mask = 1 << PIN_BIT[i];
  cli();
  if (on)
  {
    PORTB |= mask;
  }
  else
  {
    PORTB &= ~mask;
  }
  sei();
  _relays[i].on = on;
  getRegisters()[GRLY01_STATE1_REGISTER + i] = on;
}
