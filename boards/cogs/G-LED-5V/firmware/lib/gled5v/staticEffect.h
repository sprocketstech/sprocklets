#pragma once
#include <SprockletCore.h>
#include "effect.h"

class staticEffect : public effect
{
public:
    staticEffect() {}

    virtual void loop()
    {
        SET_LED_BRIGHTNESS(brightness);
    }
};