#include "dht_frame.h"

DhtResult dhtDecode(const uint8_t (&data)[5], bool dht11, DhtReading &reading)
{
    if ((uint8_t)(data[0] + data[1] + data[2] + data[3]) != data[4])
    {
        return DHT_BAD_DATA;
    }

    uint16_t humidity, magnitude;
    if (dht11)
    {
        // Whole number, then tenths. The top bit of the temperature's tenths is the sign.
        uint8_t tenths = data[3] & 0x7f;
        if (data[1] > 9 || tenths > 9)
        {
            return DHT_BAD_DATA;
        }
        humidity = data[0] * 10 + data[1];
        magnitude = data[2] * 10 + tenths;
    }
    else
    {
        // Tenths as 16 bits. The top bit of the temperature is the sign.
        humidity = (uint16_t)data[0] << 8 | data[1];
        magnitude = (uint16_t)(data[2] & 0x7f) << 8 | data[3];
    }
    bool negative = (dht11 ? data[3] : data[2]) & 0x80;

    // Outside what either sensor can measure (DHT22: -40 to 80 C): the other type, or not a DHT at all.
    if (humidity > 1000 || magnitude > (negative ? 400 : 800))
    {
        return DHT_BAD_DATA;
    }
    reading.humidity = humidity;
    reading.temperature = negative ? -(int16_t)magnitude : (int16_t)magnitude;
    return DHT_OK;
}
