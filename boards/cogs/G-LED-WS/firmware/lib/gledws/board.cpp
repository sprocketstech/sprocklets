#include <SprockletCore.h>

#include <SprockletSwitch.h>

#include "board.h"
#include "ws_strip.h"
#include "power_limit.h"

#define SW_PIN PB4

// A host sends a frame of pixels as many writes, about 3 ms apart. Wait this long after the last one:
// showing half a frame would scale its pixels to the power limit twice, and a write that arrives while
// this is busy with the strip has to wait on the bus.
#define QUIET_MS 5

#define switchState() !(PINB & (1 << SW_PIN))

DLEDWS::DLEDWS()
{
}

DLEDWS::~DLEDWS()
{
}

void DLEDWS::onBoot()
{
  init();
}

void DLEDWS::onSetup()
{
  // Set the SW pin as input.
  DDRB &= ~(1 << SW_PIN);
  // activate the internal pullup on the switch pin
  PORTB |= (1 << SW_PIN);

  _switch.setup(&(getRegisters()[DLEDWS_SWITCH_TYPE_REGISTER]));
  _lastSwitchState = false;
  _globalDirty = false;

  // Blank the whole strip, whatever its length: LEDs keep their colour when only the cog restarts.
  _bytesSent = PIXEL_BYTES;
  showPixels();
}

void DLEDWS::onLoop()
{
  if ((uint8_t)((uint8_t)millis() - _lastWrite) >= QUIET_MS)
  {
    if (_globalDirty)
    {
      setGlobals();
    }
    if (_pixelsDirty)
    {
      showPixels();
    }
  }

  bool state = switchState();
  _switch.tick(state);
  processSwitch(_switch.state());
}

void DLEDWS::processSwitch(bool state)
{
  if (_lastSwitchState != state)
  {
    // switchAction is host-writable; anything unknown does nothing.
    switch (switchAction())
    {
    case DLEDWS_ACTION_TOGGLE_LED:
      ledState(!ledState());
      break;
    case DLEDWS_ACTION_LED_OFF:
      ledState(0);
      break;
    case DLEDWS_ACTION_LED_ON:
      ledState(1);
      break;
    }
    _pixelsDirty = true;
  }
  _lastSwitchState = state;
}

void DLEDWS::onRegisterUpdate(uint8_t registerNumber)
{
  _lastWrite = (uint8_t)millis();
  if (registerNumber >= DLEDWS_GLOBAL_BRIGHTNESS_REGISTER && registerNumber <= DLEDWS_GLOBAL_CHANNEL4_REGISTER)
  {
    _globalDirty = true;
  }
  else if (registerNumber >= DLEDWS_NUM_LEDS_REGISTER)
  {
    _pixelsDirty = true;
  }
}

uint8_t DLEDWS::channels()
{
  return ledType() == DLEDWS_LED_4_CHANNEL ? 4 : 3;
}

uint8_t DLEDWS::ledCount()
{
  // numLeds is host-writable; never index past the register buffer.
  uint8_t n = numLeds();
  uint8_t most = channels() == 4 ? MAX_LEDS_4CH : MAX_LEDS_3CH;
  return n > most ? most : n;
}

uint16_t DLEDWS::readPowerLimit()
{
  // The I2C ISR writes the two bytes separately; re-read until both reads agree.
  uint16_t a, b;
  do
  {
    a = powerLimit();
    b = powerLimit();
  } while (a != b);
  return a;
}

void DLEDWS::showPixels()
{
  // Clear first, so a register write that lands during the send triggers another frame.
  _pixelsDirty = false;
  uint8_t n = ledCount();
  uint8_t bytes = n * channels();
  uint8_t *pixels = (uint8_t *)&(getRegisters()[DLEDWS_PIXEL_START_REGISTER]);
  uint8_t lit = 0;
  if (ledState())
  {
    // Scale the pixel registers in place to fit the budget before anything is sent.
    powerEstimate(wsLimitPower(pixels, bytes, n, readPowerLimit()));
    lit = bytes;
  }
  else
  {
    powerEstimate(wsEstimate_mA(n, 0));
  }
  // Blank the rest of the previous frame too, so LEDs dropped by a lower numLeds don't stay lit.
  uint8_t total = bytes > _bytesSent ? bytes : _bytesSent;
  _bytesSent = bytes;
  wsSendFrame(pixels, lit, total - lit);
}

void DLEDWS::setGlobals()
{
  // Clear first, so a register write that lands during the update triggers another pass.
  _globalDirty = false;
  uint8_t count = channels();
  uint16_t scale = globalBrightness() + 1;
  volatile uint8_t *pixel = &(getRegisters()[DLEDWS_PIXEL_START_REGISTER]);
  for (uint8_t n = ledCount(); n; --n)
  {
    for (uint8_t i = 0; i < count; ++i)
    {
      *pixel++ = (getRegisters()[DLEDWS_GLOBAL_CHANNEL1_REGISTER + i] * scale) >> 8;
    }
  }
  _pixelsDirty = true;
}
