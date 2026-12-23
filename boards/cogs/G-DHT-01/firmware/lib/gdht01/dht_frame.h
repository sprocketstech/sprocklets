#pragma once
#include <stdint.h>

// The one-wire answer of a DHT11 or DHT22, and what its bytes mean.
// Timing from the Aosong datasheets (DHT11 V1.3 table 10, DHT22): the sensor answers 10-40 us after the
// line is released with about 80 us low and 80 us high, then sends 40 bits, high byte first. Each bit is
// 50-58 us low, then high for 23-28 us (0) or 68-74 us (1).

enum DhtResult : uint8_t
{
    DHT_OK,
    DHT_NO_RESPONSE,
    DHT_BAD_DATA
};

struct DhtReading
{
    int16_t temperature; // 0.1 degrees C
    uint16_t humidity;   // 0.1 %
};

// Longest wait for any level: far more than the datasheets need (92 us, and the clock may be 10 % off), as
// other makes may answer later. Must leave room below 256 for one pass of the wait loop.
static const uint8_t DHT_TIMEOUT_US = 230;
// Between a 0 (28 us) and a 1 (68 us)
static const uint8_t DHT_ONE_US = 48;

// Line provides `static bool high()` and `static uint8_t us()`, a free-running microsecond counter.
template <class Line>
inline bool dhtWait(bool level, uint8_t &elapsed)
{
    uint8_t start = Line::us();
    do
    {
        elapsed = (uint8_t)(Line::us() - start);
        if (Line::high() == level)
        {
            return true;
        }
    } while (elapsed < DHT_TIMEOUT_US);
    return false;
}

// Reads the 5 bytes. Call it right after releasing the line, with interrupts off: about 5 ms.
template <class Line>
inline DhtResult dhtCapture(uint8_t (&data)[5])
{
    uint8_t t;
    if (!dhtWait<Line>(true, t) || !dhtWait<Line>(false, t) ||
        !dhtWait<Line>(true, t) || !dhtWait<Line>(false, t))
    {
        return DHT_NO_RESPONSE;
    }
    for (uint8_t i = 0; i < 5; ++i)
    {
        uint8_t value = 0;
        for (uint8_t bit = 0; bit < 8; ++bit)
        {
            if (!dhtWait<Line>(true, t) || !dhtWait<Line>(false, t))
            {
                return DHT_BAD_DATA;
            }
            value = value << 1 | (t > DHT_ONE_US ? 1 : 0);
        }
        data[i] = value;
    }
    return DHT_OK;
}

DhtResult dhtDecode(const uint8_t (&data)[5], bool dht11, DhtReading &reading);
