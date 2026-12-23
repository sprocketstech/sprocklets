// Copyright (c) 2026 Sprockets Technology
// SPDX-License-Identifier: MIT
//
// Section numbers refer to the ATtiny25/45/85 datasheet (Atmel 2586Q).

#include "SprockletCore.h"

#ifdef __AVR__

#include <util/delay.h>

#if F_CPU != 8000000
#error "The Timer0 and ADC settings are for F_CPU = 8 MHz"
#endif

#define TICK_MS 2

static volatile uint32_t _millis;

ISR(TIMER0_COMPA_vect) { _millis += TICK_MS; }

int main()
{
    // Timer0 counts to OCR0A and starts over (CTC, 11.7.2): 8 MHz / 64 / 250 = one interrupt every 2 ms.
    // An interrupt every 1 ms would lose more time while G-LED-WS has interrupts off for a frame.
    TCCR0A = 1 << WGM01;
    OCR0A = 250 - 1;
    TCCR0B = (1 << CS01) | (1 << CS00);
    TIMSK = 1 << OCIE0A;

    // ADC on, clocked at 8 MHz / 64 = 125 kHz: full resolution needs 50-200 kHz (17.5).
    ADCSRA = (1 << ADEN) | (1 << ADPS2) | (1 << ADPS1);

    sei();
    setup();
    for (;;)
        loop();
}

uint32_t millis()
{
    uint8_t sreg = SREG;
    cli();
    uint32_t now = _millis;
    SREG = sreg;
    return now;
}

void delay(unsigned long ms)
{
    while (ms--)
        _delay_ms(1);
}

int analogRead(uint8_t input)
{
    ADMUX = input; // reference bits 0: VCC (17.13.1)
    ADCSRA |= 1 << ADSC;
    while (ADCSRA & (1 << ADSC))
        ;
    return ADC;
}

void randomSeed(unsigned int seed) { srandom(seed); }

long random(long max) { return max > 0 ? random() % max : 0; }

long random(long min, long max) { return min + random(max - min); }

// The compiler's code for virtual destructors refers to this. Cogs have no heap, so it is never called.
void operator delete(void *) {}

#endif // __AVR__
