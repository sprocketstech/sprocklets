// G-DHT-01 register behaviour, with the data line replaced. Spec: hardware/sensors.md.
#include "gtest/gtest.h"
#include "board.h"
#include "dht_line.h"
#include <SprockletCore.h>
#include <SprockletWire.h>

static uint32_t ticks, lowAt, lowFor;
static int starts;
static DhtResult answer;
static uint8_t frame[5];

void dhtLineInit() {}
void dhtLineLow()
{
    ++starts;
    lowAt = ticks;
}
DhtResult dhtLineRead(uint8_t (&data)[5])
{
    lowFor = ticks - lowAt;
    memcpy(data, frame, 5);
    return answer;
}

class GDHT01_Test : public ::testing::Test
{
protected:
    void SetUp()
    {
        clearMocks();
        ticks = 0;
        starts = 0;
        answer = DHT_OK;
        sensor(0x02, 0x8C, 0x80, 0x65); // 65.2 %, -10.1 C
        board = new GDHT01();
        board->setup();
        write({0xff, 0x10});
    }
    void TearDown() { delete board; }
    void sensor(uint8_t a, uint8_t b, uint8_t c, uint8_t d)
    {
        uint8_t f[5] = {a, b, c, d, (uint8_t)(a + b + c + d)};
        memcpy(frame, f, 5);
    }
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
    GDHT01 *board;
};

TEST_F(GDHT01_Test, registerLayoutMatchesSpec)
{
    ASSERT_EQ(read16(0), 0xde05);
    ASSERT_EQ(read16(2), 1);
    ASSERT_EQ(GDHT01_SENSOR_TYPE_REGISTER, 5);
    ASSERT_EQ(GDHT01_INTERVAL_REGISTER, 6);
    ASSERT_EQ(GDHT01_STATUS_REGISTER, 7);
    ASSERT_EQ(GDHT01_READ_COUNT_REGISTER, 8);
    ASSERT_EQ(GDHT01_TEMPERATURE_REGISTER, 9);
    ASSERT_EQ(GDHT01_HUMIDITY_REGISTER, 11);
    ASSERT_EQ(GDHT01_REGISTER_SIZE, 13);
}

TEST_F(GDHT01_Test, firstReadingComesAfterPowerUp)
{
    run(1000);
    ASSERT_EQ(starts, 0);
    ASSERT_EQ(read(GDHT01_STATUS_REGISTER), GDHT01_STATUS_WAITING);
    run(300);
    ASSERT_EQ(starts, 1);
    ASSERT_EQ(read(GDHT01_STATUS_REGISTER), GDHT01_STATUS_OK);
    ASSERT_EQ(read(GDHT01_READ_COUNT_REGISTER), 1);
    ASSERT_EQ((int16_t)read16(GDHT01_TEMPERATURE_REGISTER), -101);
    ASSERT_EQ(read16(GDHT01_HUMIDITY_REGISTER), 652);
}

TEST_F(GDHT01_Test, startSignalSuitsTheSensor)
{
    run(1300);
    ASSERT_GE(lowFor, 3u);
    ASSERT_LE(lowFor, 10u);
    sensor(53, 0, 24, 4);
    write({GDHT01_SENSOR_TYPE_REGISTER, GDHT01_TYPE_DHT11});
    ASSERT_EQ(read(GDHT01_STATUS_REGISTER), GDHT01_STATUS_WAITING);
    run(1300);
    ASSERT_GE(lowFor, 20u); // less 2 ms of millis() error is still 18
    ASSERT_LE(lowFor, 28u);
    ASSERT_EQ(read16(GDHT01_TEMPERATURE_REGISTER), 244);
    ASSERT_EQ(read16(GDHT01_HUMIDITY_REGISTER), 530);
}

TEST_F(GDHT01_Test, intervalIsKeptAndNeverBelowTwoSeconds)
{
    run(1300);
    run(9800);
    ASSERT_EQ(starts, 1);
    run(300);
    ASSERT_EQ(starts, 2);
    write({GDHT01_INTERVAL_REGISTER, 0});
    run(10100); // the wait in progress keeps its length
    ASSERT_EQ(starts, 3);
    run(1600); // about 1.9 s after the third reading
    ASSERT_EQ(starts, 3);
    run(300);
    ASSERT_EQ(starts, 4);
}

TEST_F(GDHT01_Test, errorShowsAfterThreeFailuresAndKeepsTheValues)
{
    run(1300);
    answer = DHT_NO_RESPONSE;
    write({GDHT01_INTERVAL_REGISTER, 2});
    run(10100); // failure 1
    ASSERT_EQ(starts, 2);
    run(2100); // failure 2
    ASSERT_EQ(read(GDHT01_STATUS_REGISTER), GDHT01_STATUS_OK);
    run(2100); // failure 3
    ASSERT_EQ(read(GDHT01_STATUS_REGISTER), GDHT01_STATUS_NO_RESPONSE);
    ASSERT_EQ(read(GDHT01_READ_COUNT_REGISTER), 1);
    ASSERT_EQ(read16(GDHT01_HUMIDITY_REGISTER), 652);
    answer = DHT_OK;
    frame[4] ^= 1;
    run(2100);
    ASSERT_EQ(read(GDHT01_STATUS_REGISTER), GDHT01_STATUS_BAD_DATA);
    frame[4] ^= 1;
    run(2100);
    ASSERT_EQ(read(GDHT01_STATUS_REGISTER), GDHT01_STATUS_OK);
    ASSERT_EQ(read(GDHT01_READ_COUNT_REGISTER), 2);
}

TEST_F(GDHT01_Test, unpluggedSensorIsRetriedAtTheIntervalOnly)
{
    answer = DHT_NO_RESPONSE;
    run(1300 + 2 * 2100); // 3 failures
    ASSERT_EQ(starts, 3);
    run(9000);
    ASSERT_EQ(starts, 3);
    run(1200);
    ASSERT_EQ(starts, 4);
}

int main(int argc, char **argv)
{
    ::testing::InitGoogleTest(&argc, argv);
    return RUN_ALL_TESTS();
}
