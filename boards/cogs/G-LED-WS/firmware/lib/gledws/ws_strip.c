/* ws_strip: output for WS2812-type LEDs on PB3 of an ATtiny85 at 8 MHz.
 *
 * Copyright (c) 2026 Sprockets Technology
 * SPDX-License-Identifier: MIT
 */
#include "ws_strip.h"

#ifdef __AVR__

#if F_CPU != 8000000
#error "ws_strip counts CPU cycles for F_CPU = 8 MHz"
#endif

#include <avr/interrupt.h>
#include <avr/io.h>
#include <util/delay.h>

#define WS_PIN PB3

/* One cycle is 125 ns. Every bit takes 11 cycles (1375 ns), byte boundaries included:
 *   cycle 0   pin high
 *   cycle 2   pin low if the bit is 0 (250 ns high)
 *   cycle 6   pin low in any case     (750 ns high, 625 ns low)
 * The other cycles do the bookkeeping. The number in each comment is the cycle in which the
 * instruction starts; cycle counts are from the instruction set summary (datasheet chapter 24). */
void wsSendFrame(const uint8_t *data, uint8_t count, uint8_t zeros) {
    uint16_t zeroBits = (uint16_t)zeros << 3;
    uint8_t byte, bits, high, low, sreg;

    PORTB &= ~_BV(WS_PIN);
    DDRB |= _BV(WS_PIN);

    sreg = SREG;
    cli();
    /* With interrupts off nothing else writes PORTB, so whole-port values are safe. */
    low = PORTB;
    high = low | _BV(WS_PIN);

    asm volatile(
        "    tst  %[count]           \n"
        "    breq 4f                 \n"
        "    ld   %[byte], %a[data]+ \n"
        "    ldi  %[bits], 7         \n"
        "    rjmp 2f                 \n"
        /* first seven bits of a byte */
        "1:  rjmp .+0                \n" /*  9 */
        "2:  out  %[port], %[high]   \n" /*  0 */
        "    sbrs %[byte], 7         \n" /*  1, two cycles if it skips */
        "    out  %[port], %[low]    \n" /*  2 */
        "    lsl  %[byte]            \n" /*  3 */
        "    dec  %[bits]            \n" /*  4 */
        "    nop                     \n" /*  5 */
        "    out  %[port], %[low]    \n" /*  6 */
        "    brne 1b                 \n" /*  7 */
        "    nop                     \n" /*  8 */
        "    rjmp .+0                \n" /*  9 */
        /* last bit: nothing left to shift, so there is time to fetch the next byte */
        "    out  %[port], %[high]   \n" /*  0 */
        "    sbrs %[byte], 7         \n" /*  1 */
        "    out  %[port], %[low]    \n" /*  2 */
        "    dec  %[count]           \n" /*  3 */
        "    breq 3f                 \n" /*  4 */
        "    ldi  %[bits], 7         \n" /*  5 */
        "    out  %[port], %[low]    \n" /*  6 */
        "    ld   %[byte], %a[data]+ \n" /*  7 */
        "    rjmp 2b                 \n" /*  9 */
        "3:  out  %[port], %[low]    \n" /*  6 */
        /* the zero bytes, as a plain number of 0 bits */
        "4:  sbiw %[zeroBits], 0     \n" /*  7 */
        "    breq 6f                 \n" /*  9 */
        "    nop                     \n" /* 10 */
        "5:  out  %[port], %[high]   \n" /*  0 */
        "    nop                     \n" /*  1 */
        "    out  %[port], %[low]    \n" /*  2 */
        "    sbiw %[zeroBits], 1     \n" /*  3 */
        "    rjmp .+0                \n" /*  5, keeps the flags */
        "    rjmp .+0                \n" /*  7 */
        "    brne 5b                 \n" /*  9 */
        "6:                          \n"
        : [data] "+e"(data), [count] "+r"(count), [zeroBits] "+w"(zeroBits),
          [byte] "=&r"(byte), [bits] "=&d"(bits)
        : [port] "I"(_SFR_IO_ADDR(PORTB)), [high] "r"(high), [low] "r"(low)
        : "memory");

    SREG = sreg;
    _delay_us(300);
}

#endif /* __AVR__ */
