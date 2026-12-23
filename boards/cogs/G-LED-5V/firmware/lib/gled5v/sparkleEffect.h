#pragma once
#include <SprockletCore.h>
#include "effect.h"
enum SparkleState {
    NORMAL = 0,
    SPARKLE = 1
};

class sparkleEffect: public effect {
public:
    sparkleEffect() {
        _state = NORMAL;
        _previousMillis = 0;
        _sparkleLength = 100; 
        _interval = 500;
    }
    
    virtual void loop() {
        switch (_state) {
        case NORMAL:
            _doNormal();
        break;
        case SPARKLE:
            _doSparkle();
            break;
        }
    }
private:
    SparkleState _state;
    unsigned long _interval;
    unsigned long _sparkleLength;
    unsigned long _previousMillis;

    void _doNormal() {
        SET_LED_BRIGHTNESS(100);
        unsigned long currentMillis = millis();
        if (currentMillis - _previousMillis >= _interval) {
            // save the last time you sparkled the LED
            _previousMillis = currentMillis;
            _state = SPARKLE;
            _interval = random(0, 1000) + 500;

        }
    }
    void _doSparkle() {
        SET_LED_BRIGHTNESS(random(50, 100));
        unsigned long currentMillis = millis();
        if (currentMillis - _previousMillis >= _sparkleLength) {
            _previousMillis = currentMillis;
            _sparkleLength = random(0, 200) + 50;
            _state = NORMAL;
        }
    }
};