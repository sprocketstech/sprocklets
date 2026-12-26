#include "sht_bus.h"

// CRC-8, polynomial 0x31, start value 0xFF, over one 16-bit word.
static uint8_t crc(const uint8_t *word)
{
    uint8_t value = 0xFF;
    for (uint8_t i = 0; i < 2; ++i)
    {
        value ^= word[i];
        for (uint8_t bit = 0; bit < 8; ++bit)
        {
            value = value & 0x80 ? value << 1 ^ 0x31 : value << 1;
        }
    }
    return value;
}

// ticks / 65535 * range, rounded
static uint16_t scale(const uint8_t *word, uint16_t range)
{
    uint16_t ticks = (uint16_t)word[0] << 8 | word[1];
    return ((uint32_t)ticks * range + 32767) / 65535;
}

ShtResult shtDecode(const uint8_t (&data)[6], ShtReading &reading)
{
    if (crc(data) != data[2] || crc(data + 3) != data[5])
    {
        return SHT_BAD_DATA;
    }
    reading.temperature = (int16_t)scale(data, 17500) - 4500; // -45 + 175 * ticks / 65535
    int16_t humidity = (int16_t)scale(data + 3, 12500) - 600; // -6 + 125 * ticks / 65535
    reading.humidity = humidity < 0 ? 0 : humidity > 10000 ? 10000 : humidity;
    return SHT_OK;
}
