#pragma once
#include <SprockletCore.h>
#include "effect.h"

// Based on https://learn.adafruit.com/led-candles-simple-easy-cheap/arduino-code
// Original was copyrighted: 2017 Mikey Sklar for Adafruit Industries
//
// Original license MIT, and modifications to the original also fall under this
// license

enum CandleState
{
    BRIGHT = 0,
    UP,
    DOWN,
    DIM,
    BRIGHT_HOLD,
    DIM_HOLD
};

// Percent chance the LED will suddenly fall to minimum brightness
#define INDEX_BOTTOM_PERCENT 10
// Absolute minimum red value (green value is a function of red's value)
#define INDEX_BOTTOM 182
// Minimum red value during "normal" flickering (not a dramatic change)
#define INDEX_MIN 192
// Maximum red value
#define INDEX_MAX 255

// Decreasing brightness will take place over a number of milliseconds in this range
#define DOWN_MIN_MSECS 100
#define DOWN_MAX_MSECS 250
// Increasing brightness will take place over a number of milliseconds in this range
#define UP_MIN_MSECS 100
#define UP_MAX_MSECS 250
// Percent chance the color will hold unchanged after brightening
#define BRIGHT_HOLD_PERCENT 20
// When holding after brightening, hold for a number of milliseconds in this range
#define BRIGHT_HOLD_MIN_MSECS 0
#define BRIGHT_HOLD_MAX_MSECS 100
// Percent chance the color will hold unchanged after dimming
#define DIM_HOLD_PERCENT 5
// When holding after dimming, hold for a number of milliseconds in this range
#define DIM_HOLD_MIN_MSECS 0
#define DIM_HOLD_MAX_MSECS 50

#define MINVAL(A, B) (((A) < (B)) ? (A) : (B))
#define MAXVAL(A, B) (((A) > (B)) ? (A) : (B))

class candleEffect : public effect
{
public:
    candleEffect() : _state(BRIGHT) {}

    virtual void loop()
    {
        _doCandle();
    }

private:
    CandleState _state;
    unsigned long _flickerMsecs;
    unsigned long _flickerStart;
    byte _indexStart;
    byte _indexEnd;

    void _setBright(byte index)
    {
        index = MAXVAL(MINVAL(index, INDEX_MAX), INDEX_BOTTOM);
        SET_LED_BRIGHTNESS(index);
    }

    void _doCandle()
    {
        unsigned long current;
        current = millis();

        switch (_state)
        {
        case BRIGHT:
            _flickerMsecs = random(DOWN_MAX_MSECS - DOWN_MIN_MSECS) + DOWN_MIN_MSECS;
            _flickerStart = current;
            _indexStart = _indexEnd;
            if ((_indexStart > INDEX_BOTTOM) && (random(100) < INDEX_BOTTOM_PERCENT))
            {
                _indexEnd = random(_indexStart - INDEX_BOTTOM) + INDEX_BOTTOM;
            }
            else
            {
                _indexEnd = random(_indexStart - INDEX_MIN) + INDEX_MIN;
            }
            _state = DOWN;
            break;
        case DIM:
            _flickerMsecs = random(UP_MAX_MSECS - UP_MIN_MSECS) + UP_MIN_MSECS;
            _flickerStart = current;
            _indexStart = _indexEnd;
            _indexEnd = random(INDEX_MAX - _indexStart) + INDEX_MIN;
            _state = UP;
            break;
        case BRIGHT_HOLD:
        case DIM_HOLD:
            if (current >= (_flickerStart + _flickerMsecs))
            {
                _state = (_state == BRIGHT_HOLD) ? BRIGHT : DIM;
            }
            break;
        case UP:
        case DOWN:
            if (current < (_flickerStart + _flickerMsecs))
            {
                _setBright(_indexStart + ((_indexEnd - _indexStart) * (((current - _flickerStart) * 1.0) / _flickerMsecs)));
            }
            else
            {
                _setBright(_indexEnd);

                if (_state == DOWN)
                {
                    if (random(100) < DIM_HOLD_PERCENT)
                    {
                        _flickerStart = current;
                        _flickerMsecs = random(DIM_HOLD_MAX_MSECS - DIM_HOLD_MIN_MSECS) + DIM_HOLD_MIN_MSECS;
                        _state = DIM_HOLD;
                    }
                    else
                    {
                        _state = DIM;
                    }
                }
                else
                {
                    if (random(100) < BRIGHT_HOLD_PERCENT)
                    {
                        _flickerStart = current;
                        _flickerMsecs = random(BRIGHT_HOLD_MAX_MSECS - BRIGHT_HOLD_MIN_MSECS) + BRIGHT_HOLD_MIN_MSECS;
                        _state = BRIGHT_HOLD;
                    }
                    else
                    {
                        _state = BRIGHT;
                    }
                }
            }
            break;
        }
    }
};