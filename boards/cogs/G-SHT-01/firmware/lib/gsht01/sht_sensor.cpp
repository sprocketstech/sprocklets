// The hardware side of sht_sensor.h. Desktop tests supply their own.
#ifdef __AVR__
#include <SprockletCore.h>
#include <util/delay.h>

#include "sht_sensor.h"

// Open drain: a line is driven low or left to its pull-up. Each change is one instruction (sbi or cbi), so
// the chain's I2C interrupt, which also writes DDRB, can't come in between.
struct SensorPins
{
    static void sda(bool high) { drive(PB3, high); }
    static void scl(bool high) { drive(PB4, high); }
    static bool sda() { return PINB & (1 << PB3); }
    static bool scl() { return PINB & (1 << PB4); }
    static void pause() { _delay_us(5); } // under 100 kHz

private:
    static inline __attribute__((always_inline)) void drive(uint8_t pin, bool high)
    {
        if (high)
        {
            DDRB &= ~(1 << pin);
        }
        else
        {
            DDRB |= 1 << pin;
        }
    }
};

void shtInit()
{
    // One bit at a time (cbi), for the same reason.
    SensorPins::sda(true);
    SensorPins::scl(true);
    PORTB &= ~(1 << PB3); // no internal pull-ups, and low as soon as a pin is an output
    PORTB &= ~(1 << PB4);
}

bool shtMeasure()
{
    return ShtBus<SensorPins>::measure();
}

ShtResult shtRead(uint8_t (&data)[6])
{
    return ShtBus<SensorPins>::read(data);
}
#endif
