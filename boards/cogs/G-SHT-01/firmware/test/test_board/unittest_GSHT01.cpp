// G-SHT-01 register behaviour, with the sensor replaced. Spec: hardware/sensors.md.
#include "gtest/gtest.h"
#include "board.h"
#include "sht_sensor.h"
#include <SprockletCore.h>
#include <SprockletWire.h>

static uint32_t ticks, startedAt, waited;
static int starts;
static bool present;
static uint8_t frame[6];

void shtInit() {}
bool shtMeasure()
{
    ++starts;
    startedAt = ticks;
    return present;
}
ShtResult shtRead(uint8_t (&data)[6])
{
    waited = ticks - startedAt;
    memcpy(data, frame, 6);
    return present ? SHT_OK : SHT_NO_RESPONSE;
}

class GSHT01_Test : public ::testing::Test
{
protected:
    void SetUp()
    {
        clearMocks();
        ticks = 0;
        starts = 0;
        present = true;
        const uint8_t f[6] = {0xBE, 0xEF, 0x92, 0xBE, 0xEF, 0x92}; // 85.52 C, 87.23 %
        memcpy(frame, f, 6);
        board = new GSHT01();
        board->setup();
        write({0xff, 0x10});
    }
    void TearDown() { delete board; }
    void write(std::initializer_list<uint8_t> bytes)
    {
        for (uint8_t b : bytes)
            SprockletWire.mockWrite(b);
        SprockletWire.mockSend();
        board->loop();
    }
    uint8_t read(uint8_t reg)
    {
        SprockletWire.mockWrite(reg);
        SprockletWire.mockSend();
        return SprockletWire.mockRequest();
    }
    uint16_t read16(uint8_t reg) { return read(reg) << 8 | read(reg + 1); }
    void run(uint32_t ms)
    {
        while (ms--)
        {
            mockSetCurrentTicks(++ticks);
            board->loop();
        }
    }
    GSHT01 *board;
};

TEST_F(GSHT01_Test, registerLayoutMatchesSpec)
{
    ASSERT_EQ(read16(0), 0xde06);
    ASSERT_EQ(read16(2), 1);
    ASSERT_EQ(GSHT01_INTERVAL_REGISTER, 5);
    ASSERT_EQ(GSHT01_STATUS_REGISTER, 6);
    ASSERT_EQ(GSHT01_READ_COUNT_REGISTER, 7);
    ASSERT_EQ(GSHT01_TEMPERATURE_REGISTER, 8);
    ASSERT_EQ(GSHT01_HUMIDITY_REGISTER, 10);
    ASSERT_EQ(GSHT01_REGISTER_SIZE, 12);
    ASSERT_EQ(read(GSHT01_INTERVAL_REGISTER), 10);
    ASSERT_EQ(read(GSHT01_STATUS_REGISTER), GSHT01_STATUS_WAITING);
}

TEST_F(GSHT01_Test, firstReadingComesAtOnceAndWaitsForTheSensor)
{
    run(50);
    ASSERT_EQ(starts, 1);
    ASSERT_GE(waited, 11u); // less 2 ms of millis() error is still more than 8.3
    ASSERT_EQ(read(GSHT01_STATUS_REGISTER), GSHT01_STATUS_OK);
    ASSERT_EQ(read(GSHT01_READ_COUNT_REGISTER), 1);
    ASSERT_EQ((int16_t)read16(GSHT01_TEMPERATURE_REGISTER), 8552);
    ASSERT_EQ(read16(GSHT01_HUMIDITY_REGISTER), 8723);
}

TEST_F(GSHT01_Test, intervalIsKeptAndNeverBelowOneSecond)
{
    run(50);
    run(9900);
    ASSERT_EQ(starts, 1);
    run(150);
    ASSERT_EQ(starts, 2);
    write({GSHT01_INTERVAL_REGISTER, 0});
    run(10000); // the wait in progress keeps its length
    ASSERT_EQ(starts, 3);
    run(900);
    ASSERT_EQ(starts, 3);
    run(150);
    ASSERT_EQ(starts, 4);
}

TEST_F(GSHT01_Test, errorShowsAfterThreeFailuresAndKeepsTheValues)
{
    run(50);
    present = false;
    write({GSHT01_INTERVAL_REGISTER, 1});
    run(10050); // failure 1
    ASSERT_EQ(starts, 2);
    run(1010); // failure 2
    ASSERT_EQ(read(GSHT01_STATUS_REGISTER), GSHT01_STATUS_OK);
    run(1010); // failure 3
    ASSERT_EQ(read(GSHT01_STATUS_REGISTER), GSHT01_STATUS_NO_RESPONSE);
    ASSERT_EQ(read(GSHT01_READ_COUNT_REGISTER), 1);
    ASSERT_EQ(read16(GSHT01_HUMIDITY_REGISTER), 8723);
    present = true;
    frame[2] ^= 1;
    run(1030);
    ASSERT_EQ(read(GSHT01_STATUS_REGISTER), GSHT01_STATUS_BAD_DATA);
    frame[2] ^= 1;
    run(1030);
    ASSERT_EQ(read(GSHT01_STATUS_REGISTER), GSHT01_STATUS_OK);
    ASSERT_EQ(read(GSHT01_READ_COUNT_REGISTER), 2);
}

TEST_F(GSHT01_Test, missingSensorIsRetriedAtTheIntervalOnly)
{
    present = false;
    run(2100); // 3 failures
    ASSERT_EQ(starts, 3);
    run(9500);
    ASSERT_EQ(starts, 3);
    run(600);
    ASSERT_EQ(starts, 4);
}

int main(int argc, char **argv)
{
    ::testing::InitGoogleTest(&argc, argv);
    return RUN_ALL_TESTS();
}
