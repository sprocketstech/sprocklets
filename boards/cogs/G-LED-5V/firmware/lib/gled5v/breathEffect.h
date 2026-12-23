#pragma once
#include <SprockletCore.h>
#include "effect.h"

class breathEffect : public effect
{
public:
    breathEffect() {}

    virtual void loop()
    {
        float val = (exp(sin(millis() / 2000.0 * PI)) - 0.36787944) * 108.0;
        SET_LED_BRIGHTNESS(val);
    }

private:
};