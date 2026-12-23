#include "power_limit.h"

uint16_t wsEstimate_mA(uint16_t numLeds, uint32_t channelSum)
{
    return (uint16_t)(numLeds * WS_MA_IDLE + (channelSum * WS_MA_PER_CHANNEL + 254) / 255);
}

static uint32_t channelSum(const uint8_t *bytes, uint8_t count)
{
    uint32_t sum = 0;
    for (uint8_t i = 0; i < count; ++i)
    {
        sum += bytes[i];
    }
    return sum;
}

uint16_t wsLimitPower(uint8_t *bytes, uint8_t count, uint8_t numLeds, uint16_t limit_mA)
{
    const bool limited = limit_mA != WS_POWER_LIMIT_OFF;
    if (limit_mA > WS_POWER_LIMIT_MAX)
    {
        limit_mA = WS_POWER_LIMIT_MAX;
    }

    uint32_t sum = channelSum(bytes, count);
    uint16_t estimate = wsEstimate_mA(numLeds, sum);
    if (!limited || estimate <= limit_mA)
    {
        return estimate;
    }

    const uint16_t idle = numLeds * WS_MA_IDLE;
    if (limit_mA <= idle)
    {
        for (uint8_t i = 0; i < count; ++i)
        {
            bytes[i] = 0;
        }
        return idle;
    }

    // Largest channel sum whose (rounded-up) estimate still fits the channel budget.
    const uint32_t sumMax = (uint32_t)(limit_mA - idle) * 255 / WS_MA_PER_CHANNEL;
    // sum > sumMax here, so scale < 256. Flooring both the factor and each product keeps the
    // new sum <= sum * scale / 256 <= sumMax.
    const uint16_t scale = (uint16_t)(sumMax * 256 / sum);
    for (uint8_t i = 0; i < count; ++i)
    {
        bytes[i] = (uint8_t)(((uint16_t)bytes[i] * scale) >> 8);
    }
    return wsEstimate_mA(numLeds, channelSum(bytes, count));
}
