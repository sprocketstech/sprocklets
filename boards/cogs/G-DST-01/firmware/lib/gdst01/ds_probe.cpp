#include "ds_probe.h"

uint8_t oneWireCrc(const uint8_t *data, uint8_t count)
{
    // x^8 + x^5 + x^4 + 1, lowest bit first
    uint8_t crc = 0;
    while (count--)
    {
        crc ^= *data++;
        for (uint8_t i = 0; i < 8; ++i)
        {
            crc = crc & 1 ? crc >> 1 ^ 0x8C : crc >> 1;
        }
    }
    return crc;
}

bool probeSupported(const OneWireId &id)
{
    return id.bytes[0] == PROBE_DS18B20 || id.bytes[0] == PROBE_DS1822 || id.bytes[0] == PROBE_DS18S20;
}

ProbeResult probeDecode(uint8_t family, const uint8_t (&data)[9], int16_t &temperature)
{
    uint8_t all = 0xFF, any = 0;
    for (uint8_t i = 0; i < 9; ++i)
    {
        all &= data[i];
        any |= data[i];
    }
    if (all == 0xFF)
    {
        return PROBE_NO_RESPONSE; // nobody pulled the line low
    }
    // All zeros would pass the checksum.
    if (!any || oneWireCrc(data, 9))
    {
        return PROBE_BAD_DATA;
    }

    int16_t sixteenths = (int16_t)((uint16_t)data[1] << 8 | data[0]);
    if (family == PROBE_DS18S20)
    {
        // Half degrees. The rest is in the counters: whole degrees - 0.25 + (16 - remaining) / 16.
        if (data[7] != 16 || data[6] > 16)
        {
            return PROBE_BAD_DATA;
        }
        sixteenths = (sixteenths & ~1) * 8 + 12 - data[6];
    }
    if (sixteenths < -55 * 16 || sixteenths > 125 * 16)
    {
        return PROBE_BAD_DATA;
    }
    int32_t hundredths = (int32_t)sixteenths * 25;
    temperature = (hundredths + (hundredths < 0 ? -2 : 2)) / 4;
    return PROBE_OK;
}
