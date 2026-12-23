#include "gtest/gtest.h"
#include "power_limit.h"
#include <string.h>

static void fill(uint8_t *bytes, uint16_t leds, uint8_t g, uint8_t r, uint8_t b)
{
    for (uint16_t i = 0; i < leds; ++i)
    {
        bytes[i * 3] = g;
        bytes[i * 3 + 1] = r;
        bytes[i * 3 + 2] = b;
    }
}

TEST(PowerLimit, estimateFullWhite)
{
    // 1 mA idle + 3 x 20 mA channels
    ASSERT_EQ(wsEstimate_mA(1, 3 * 255), 61);
    ASSERT_EQ(wsEstimate_mA(80, 80 * 3 * 255), 80 * 61);
}

TEST(PowerLimit, estimateDark)
{
    ASSERT_EQ(wsEstimate_mA(80, 0), 80);
}

TEST(PowerLimit, frameUnderLimitIsUntouched)
{
    uint8_t bytes[3 * 20];
    fill(bytes, 20, 255, 255, 255); // 20 x 61 = 1220 mA
    uint8_t before[sizeof(bytes)];
    memcpy(before, bytes, sizeof(bytes));
    ASSERT_EQ(wsLimitPower(bytes, 3 * 20, 20, 1500), 1220);
    ASSERT_EQ(memcmp(before, bytes, sizeof(bytes)), 0);
}

TEST(PowerLimit, fullWhiteStripIsScaledUnderLimit)
{
    uint8_t bytes[3 * 70];
    fill(bytes, 70, 255, 255, 255); // ~4270 mA unlimited
    uint16_t est = wsLimitPower(bytes, 3 * 70, 70, 1500);
    ASSERT_LE(est, 1500);
    ASSERT_GT(est, 1400); // uses most of the budget, not a coarse step
    // uniform scaling keeps every channel equal
    for (int i = 1; i < 3 * 70; ++i)
    {
        ASSERT_EQ(bytes[i], bytes[0]);
    }
}

TEST(PowerLimit, hueIsKept)
{
    uint8_t bytes[3 * 70];
    fill(bytes, 70, 200, 100, 0);
    wsLimitPower(bytes, 3 * 70, 70, 500);
    ASSERT_EQ(bytes[2], 0);
    // ratio g:r stays ~2:1 (allow 1 count of rounding)
    ASSERT_NEAR(bytes[0], 2 * bytes[1], 2);
}

TEST(PowerLimit, limitIsCappedAtMax)
{
    uint8_t bytes[3 * 70];
    fill(bytes, 70, 255, 255, 255);
    ASSERT_LE(wsLimitPower(bytes, 3 * 70, 70, 60000), WS_POWER_LIMIT_MAX);
}

TEST(PowerLimit, limitBelowIdleBlanksStrip)
{
    uint8_t bytes[3 * 10];
    fill(bytes, 10, 255, 255, 255);
    ASSERT_EQ(wsLimitPower(bytes, 3 * 10, 10, 5), 10);
    for (int i = 0; i < 3 * 10; ++i)
    {
        ASSERT_EQ(bytes[i], 0);
    }
}

TEST(PowerLimit, limitingIsIdempotent)
{
    uint8_t bytes[3 * 70];
    fill(bytes, 70, 255, 255, 255);
    wsLimitPower(bytes, 3 * 70, 70, 1500);
    uint8_t once[sizeof(bytes)];
    memcpy(once, bytes, sizeof(bytes));
    wsLimitPower(bytes, 3 * 70, 70, 1500);
    ASSERT_EQ(memcmp(once, bytes, sizeof(bytes)), 0);
}

TEST(PowerLimit, everyLimitIsRespected)
{
    for (uint16_t limit = 0; limit <= 2000; limit += 7)
    {
        uint8_t bytes[3 * 70];
        fill(bytes, 70, 255, 128, 31);
        uint16_t est = wsLimitPower(bytes, 3 * 70, 70, limit);
        uint16_t floor = limit > WS_POWER_LIMIT_MAX ? WS_POWER_LIMIT_MAX : limit;
        if (floor < 70)
            floor = 70; // idle draw can't be removed
        ASSERT_LE(est, floor) << "limit " << limit;
    }
}

TEST(PowerLimit, limitOffLeavesFrameAlone)
{
    uint8_t bytes[3 * 70];
    fill(bytes, 70, 255, 255, 255);
    ASSERT_EQ(wsLimitPower(bytes, 3 * 70, 70, WS_POWER_LIMIT_OFF), 70 * 61);
    ASSERT_EQ(bytes[0], 255);
}

TEST(PowerLimit, fourChannelStripIsScaledUnderLimit)
{
    uint8_t bytes[4 * 50];
    memset(bytes, 255, sizeof(bytes)); // 50 x 81 = 4050 mA unlimited
    uint16_t est = wsLimitPower(bytes, 4 * 50, 50, 1500);
    ASSERT_LE(est, 1500);
    ASSERT_GT(est, 1400);
    ASSERT_EQ(bytes[4 * 50 - 1], bytes[0]);
}

int main(int argc, char **argv)
{
    ::testing::InitGoogleTest(&argc, argv);
    return RUN_ALL_TESTS();
}
