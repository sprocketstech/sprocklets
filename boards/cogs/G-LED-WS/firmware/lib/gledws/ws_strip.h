/* ws_strip: output for WS2812-type LEDs on PB3 of an ATtiny85 at 8 MHz.
 *
 * Copyright (c) 2026 Sprockets Technology
 * SPDX-License-Identifier: MIT
 */
#ifndef WS_STRIP_H
#define WS_STRIP_H

#include <stdint.h>

#ifdef __cplusplus
extern "C" {
#endif

/* Sends count bytes from data and then zeros bytes of 0x00 as one frame, MSB first, and waits
 * 300 us so that the LEDs take it over. Interrupts are off for 11 us per byte. */
void wsSendFrame(const uint8_t *data, uint8_t count, uint8_t zeros);

#ifdef __cplusplus
}
#endif

#endif
