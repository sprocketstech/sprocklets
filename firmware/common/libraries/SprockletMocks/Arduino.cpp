#include "Arduino.h"

int PORTB = 0;
int CLKPR = 0;
int DDRB = 0;
int OCR1B = 0;
int PINB = 0;
int GTCCR = 0;
int TCCR1 = 0;
int currentTicks = 0;

void clearMocks()
{
    PORTB = 0;
    DDRB = 0;
    OCR1B = 0;
    PINB = 0;
    GTCCR = 0;
    TCCR1 = 0;
    currentTicks = 0;
}

void mockSetCurrentTicks(uint32_t ticks)
{
    currentTicks = ticks;
}

int analogRead(uint8_t pin)
{
    return 0;
}

void pinMode(uint8_t pin, uint8_t mode)
{
}

int digitalRead(uint8_t pin)
{
    return 0;
}

uint32_t millis()
{
    return currentTicks;
}

int max(int x, int y)
{
    return x < y ? y : x;
}

void randomSeed(int seed)
{
}

int random(int max)
{
    return max;
}

int random(int min, int max)
{
    return min;
}

int exp(int val)
{
    return val;
}

int sin(int val)
{
    return val;
}

void cli()
{
}

void sei()
{
}