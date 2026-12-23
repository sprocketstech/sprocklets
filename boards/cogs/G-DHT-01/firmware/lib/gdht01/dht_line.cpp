// The hardware side of dht_line.h. Desktop tests supply their own.
#ifdef __AVR__
#include <SprockletCore.h>

#include "dht_line.h"

#define DHT_MASK (1 << PB3)

struct Pb3
{
    static bool high() { return PINB & DHT_MASK; }
    static uint8_t us() { return TCNT1; }
};

void dhtLineInit()
{
    DDRB &= ~DHT_MASK;
    PORTB &= ~DHT_MASK; // no internal pull-up, and low as soon as it is an output

    // Timer1 counts microseconds (8 MHz / 8) and drives no pin.
    GTCCR = 0;
    OCR1C = 255;
    TCCR1 = 0b0100 << CS10;
}

void dhtLineLow()
{
    DDRB |= DHT_MASK; // one instruction (sbi), so the I2C interrupt can't come in between
}

DhtResult dhtLineRead(uint8_t (&data)[5])
{
    // A bit is decided by 20 us, and an I2C interrupt takes longer. The bus waits meanwhile: the USI holds
    // SCL after a start condition.
    cli();
    DDRB &= ~DHT_MASK;
    DhtResult result = dhtCapture<Pb3>(data);
    sei();
    return result;
}
#endif
