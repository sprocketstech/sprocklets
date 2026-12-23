// SprockletCore: startup, clock, ADC and random numbers for cog firmware on an ATtiny85 at 8 MHz.
// A cog provides setup() and loop(). Desktop tests use the SprockletCore.h in SprockletMocks instead.
//
// Copyright (c) 2026 Sprockets Technology
// SPDX-License-Identifier: MIT

#ifndef SPROCKLET_CORE_H
#define SPROCKLET_CORE_H

#include <avr/interrupt.h>
#include <avr/io.h>
#include <math.h>
#include <stdint.h>
#include <stdlib.h>
#include <string.h>

#define PI M_PI

typedef uint8_t byte;

// Analog inputs, for analogRead()
const uint8_t A2 = 2; // ADC2 = PB4
const uint8_t A3 = 3; // ADC3 = PB3

// Runs once at the start, with interrupts already on.
void setup();
// Runs over and over after that.
void loop();

// Milliseconds since the start, in steps of 2. Uses Timer0, which nothing else may touch.
uint32_t millis();

// Waits at least this long. Board code uses sprocket_delay(), which also feeds the watchdog.
void delay(unsigned long ms);

// One conversion, 0-1023 of VCC. Takes about 0.1 ms.
int analogRead(uint8_t input);

void randomSeed(unsigned int seed);
// From 0, or min, to one below max.
long random(long max);
long random(long min, long max);

#endif
