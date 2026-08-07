#include <Arduino.h>

#include <SprockletSwitch.h>

#include "board.h"
#include "staticEffect.h"
#include "blinkEffect.h"
#include "breathEffect.h"
#include "candleEffect.h"
#include "sparkleEffect.h"

#include "actions.h"


#define LED_PIN DDB4
#define SW_PIN DDB3

#define switchState() !(PINB & (1 << PB3))

#define ON 1
#define OFF 0

#define SLOW_INTERVAL 1000
#define FAST_INTERVAL 250

staticEffect _ledStatic;
blinkEffect _ledSlowBlink(SLOW_INTERVAL);
blinkEffect _ledFastBlink(FAST_INTERVAL);
breathEffect _ledBreathe;
candleEffect _ledCandle;
sparkleEffect _ledSparkle;

effect *_ledEffects[] = {
    &_ledStatic,
    &_ledSlowBlink,
    &_ledFastBlink,
    &_ledBreathe,
    &_ledCandle,
    &_ledSparkle
};

const int _numEffects = 6;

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


DLED5V::DLED5V()
{
}

DLED5V::~DLED5V()
{
}

void DLED5V::onBoot()
{
  init();
}

void DLED5V::onSetup()
{
  randomSeed(analogRead(SW_PIN)); // Randomise

  _switch.setup(&(getRegisters()[DLED5V_SWITCH_TYPE_REGISTER]));

  // Set the SW pin as input.
  DDRB &= ~(1 << SW_PIN);
  // activate the internal pullup on the switch pin
  PORTB |= (1 << SW_PIN);
  
  // Set the LED pin as output.
  DDRB |= (1 << LED_PIN);
  // set pwm mode for pin 4 so the duty cycle is controller by OCR1B
  // set the prescaler to 1 which will run at 250khz 
  TCCR1 |= 1 << CS10;
  // Bug fix?
  TCCR1 |= 3 << COM1A0;

  // Enable PWM on OCR1B value (section 12.3.2 in data sheet)
  GTCCR |= 1 << PWM1B;
  // set the pins that will be driven on the PWM timer
  // we want only PB4 (OC1B) and want to disable PB3 (~OC1B)
  // these values come from Table 12.1 in the data sheet
  
  // Use PB4/OC1B -- set on compare match
  // and disconnect PB3/~OC1B
  GTCCR |= 3 << COM1B0;

  configureLed();
}

void DLED5V::onLoop()
{
  // if the led is enabled and the brightess is above 0, run the effect
  // otherwise, turn off the led
  if (ledState() == ON && ledBrightness() > 0)
  {
    _ledEffects[ledEffect()]->loop();
  }
  else
  {
    SET_LED_OFF();
  }
  bool state = switchState();
  _switch.tick(state);
  processSwitch(_switch.state());
}

void DLED5V::onRegisterUpdate(uint8_t registerNumber)
{
  configureLed();
}

void DLED5V::configureLed()
{
  _ledEffects[ledEffect()]->setBrightness(ledBrightness());
}

void DLED5V::processSwitch(bool state)
{
  if (_lastSwitchState != state) {
    ledState(_switchActions[switchAction()]->invoke(ledState()));
  }
  _lastSwitchState = state;
}
