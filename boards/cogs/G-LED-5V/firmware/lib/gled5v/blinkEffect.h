#pragma once
#include <SprockletCore.h>
#include "effect.h"

class blinkEffect : public effect
{
public:
    blinkEffect(unsigned long interval) : _interval(interval)
    {
        _previousMillis = 0;
        _state = true;
    }

    virtual void loop()
    {
        unsigned long currentMillis = millis();
        if (currentMillis - _previousMillis >= _interval)
        {
            // save the last time you blinked the LED
            _previousMillis = currentMillis;
            // if the LED is off turn it on and vice-versa:
            if (_state)
            {
                SET_LED_BRIGHTNESS(brightness);
                _state = false;
            }
            else
            {
                SET_LED_OFF();
                _state = true;
            }
        }
    }

private:
    unsigned long _interval;
    unsigned long _previousMillis;
    bool _state;
};