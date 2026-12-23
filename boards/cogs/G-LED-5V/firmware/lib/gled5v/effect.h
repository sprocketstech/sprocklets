#pragma once

#define SET_LED_OFF()  OCR1B = 255
#define SET_LED_BRIGHTNESS(brightness) OCR1B = 255 - brightness

class effect
{
public:
    effect() : brightness(255) {}
    virtual void loop() = 0;
    void setBrightness(uint8_t b)
    {
        brightness = b;
    }

protected:
    uint8_t brightness;
};