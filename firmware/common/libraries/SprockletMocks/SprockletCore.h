#pragma once

#include <stddef.h>
#include <stdint.h>
#include <string.h> // the real one provides memset etc.

#define PI 3.1415926535897932384626433832795
#define HALF_PI 1.5707963267948966192313216916398
#define TWO_PI 6.283185307179586476925286766559
#define DEG_TO_RAD 0.017453292519943295769236907684886
#define RAD_TO_DEG 57.295779513082320876798154814105
#define EULER 2.718281828459045235360287471352

typedef bool boolean;
typedef uint8_t byte;

#define HIGH 0x1
#define LOW 0x0

#define INPUT 0x0
#define OUTPUT 0x1
#define INPUT_PULLUP 0x2

const uint8_t SET_DEVICE_ADDR_REGISTER = 0xff; // must match Sprocklet.h (spec: protocol/i2c.md)

extern int PORTB;
extern int CLKPR;
extern int DDRB;
extern int OCR1A;
extern int OCR1B;
extern int PINB;
extern int GTCCR;
extern int TCCR1;
extern int OCR1C;

const int PB1 = 1;
const int PB2 = 2;
const int PB3 = 3;
const int PB4 = 4;

const uint8_t A2 = 0x80 | 2; // ADC2 = PB4
const uint8_t A3 = 0x80 | 3; // ADC3 = PB3

// DDRB bit names (ATtiny85: DDBn == PBn)
const int DDB0 = 0;
const int DDB1 = 1;
const int DDB2 = 2;
const int DDB3 = 3;
const int DDB4 = 4;
const int DDB5 = 5;

const int PWM1B = 6;
const int CLKPCE = 1;
const int COM1B0 = 4;
const int COM1A0 = 4;
const int CS10 = 0;
const int CTC1 = 7;  // TCCR1 bit positions per the ATtiny85 datasheet
const int PWM1A = 6;

uint32_t millis();
void delay(unsigned long ms); // moves millis() on
int analogRead(uint8_t pin);
int digitalRead(uint8_t pin);
void pinMode(uint8_t pin, uint8_t mode);

void randomSeed(int seed);
int random(int max);
int random(int min, int max);
int exp(int val);
int sin(int val);
int max(int x, int y);

void mockSetCurrentTicks(uint32_t ticks);
void mockSetAnalog(uint8_t pin, int value);
void clearMocks();

void cli();
void sei();