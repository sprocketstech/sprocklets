#include <Arduino.h>

#include <SprockletSwitch.h>

#include "board.h"
#include "actions.h"
#include "light_ws2812.h"

#define DATA_PIN PB3
#define SW_PIN PB4
#define DEFAULT_NUM_LEDS 8

#define ON 1
#define OFF 0

cRGB *leds; // this will point to the start of the LED registers
cRGB black;

actionNone _switchActionNone;
actionToggle _switchActionToggle;
actionOn _switchActionOn;
actionOff _switchActionOff;

switchAction *_switchActions[] = { 
  &_switchActionNone,
  &_switchActionToggle,
  &_switchActionOff,
  &_switchActionOn
};


#define switchState() !(PINB & (1 << PB4))

DLEDWS::DLEDWS()
{
}

DLEDWS::~DLEDWS()
{
}

void DLEDWS::onBoot()
{
  // clear the registers (to clear the RGB)
  memset(&black, '\0', sizeof(cRGB));
  init();
}

void DLEDWS::onSetup()
{
  volatile uint8_t *ledStart = &(getRegisters()[DLEDWS_RGB_START_REGISTER]);

  // Set the SW pin as input.
  DDRB &= ~(1 << SW_PIN);
  // activate the internal pullup on the switch pin
  PORTB |= (1 << SW_PIN);

  _switch.setup(&(getRegisters()[DLEDWS_SWITCH_TYPE_REGISTER]));

  DDRB |= _BV(ws2812_pin);
  leds = (cRGB *)ledStart;

  showPixels();
}

void DLEDWS::onLoop()
{
  if (_globalDirty)
  {
    setGlobals();
  }
  if (_pixelsDirty)
  {
    showPixels();
  }

  bool state = switchState();
  _switch.tick(state);
  processSwitch(_switch.state());
}

void DLEDWS::processSwitch(bool state)
{
  if (_lastSwitchState != state) {
    ledState(_switchActions[switchAction()]->invoke(ledState()));
    _pixelsDirty = true;
  }
  _lastSwitchState = state;
}

void DLEDWS::onRegisterUpdate(uint8_t registerNumber)
{
  if (registerNumber >= DLEDWS_RGB_START_REGISTER || registerNumber == DLEDWS_NUM_LEDS_REGISTER || registerNumber == DLEDWS_LED_STATE_REGISTER)
  {
    _pixelsDirty = true;
  }
  else if (registerNumber >= DLEDWS_GLOBAL_BRIGHTNESS_REGISTER && registerNumber <= DLEDWS_GLOBAL_BLUE_REGISTER)
  {
    _globalDirty = true;
  }
}

void DLEDWS::showPixels()
{
  volatile bool enable = ledState() == ON;
  if (enable)
  {
    ws2812_setleds(leds, numLeds());
  }
  else
  {
    ws2812_setleds_constant(&black, numLeds());
  }
  _pixelsDirty = false;
}

void DLEDWS::setGlobals()
{
  if (_globalDirty) 
  {
    volatile uint8_t br = globalBrightness();
    volatile uint8_t r = globalRed();
    volatile uint8_t g = globalGreen();
    volatile uint8_t b = globalBlue();

    float brightnessAdjust = (float)br/(float)255;
    r = r * brightnessAdjust;
    g = g * brightnessAdjust;
    b = b * brightnessAdjust;

    for (int i=0; i < numLeds(); ++i) {
      leds[i].r = r;
      leds[i].g = g;
      leds[i].b = b;
    }
    _pixelsDirty = true;
  }
  _globalDirty = false;
}