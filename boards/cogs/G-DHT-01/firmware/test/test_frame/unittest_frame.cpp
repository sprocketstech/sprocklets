// Capture and decoding of a DHT answer, against a simulated line.
#include "gtest/gtest.h"
#include <vector>
#include "dht_frame.h"

// Plays a waveform: how long each level lasts, starting high (the pull-up after the release).
struct SimLine
{
    static std::vector<double> phases;
    static double now, clock, step;
    static bool stuckLow;
    static bool high()
    {
        now += step;
        double t = now;
        bool level = !stuckLow;
        for (double p : phases)
        {
            if (t < p)
                return level;
            t -= p;
            level = !level;
        }
        return !stuckLow;
    }
    static uint8_t us() { return (uint8_t)(uint32_t)(now * clock); }
};
std::vector<double> SimLine::phases;
double SimLine::now, SimLine::clock, SimLine::step;
bool SimLine::stuckLow;

static void play(std::vector<uint8_t> bytes, double low, double zero, double one, double go = 30)
{
    SimLine::phases = {go, 80, 80};
    for (uint8_t b : bytes)
        for (int i = 7; i >= 0; --i)
        {
            SimLine::phases.push_back(low);
            SimLine::phases.push_back(b >> i & 1 ? one : zero);
        }
    SimLine::phases.push_back(low);
    SimLine::now = 0;
    SimLine::clock = 1;
    SimLine::step = 2; // one pass of the wait loop
    SimLine::stuckLow = false;
}

TEST(Capture, readsEveryBitOverTheDatasheetAndClockRange)
{
    std::vector<uint8_t> bytes = {0x02, 0x8C, 0x01, 0x5F, 0xEE};
    double timings[][4] = {{50, 23, 68, 10}, {54, 24, 71, 13}, {58, 28, 74, 40}, {54, 24, 71, 200}};
    for (auto &t : timings)
        for (double clock : {0.9, 1.0, 1.1})
            for (double step : {1.5, 2.0, 3.0, 4.0})
            {
                play(bytes, t[0], t[1], t[2], t[3]);
                SimLine::clock = clock;
                SimLine::step = step;
                uint8_t data[5] = {};
                ASSERT_EQ(dhtCapture<SimLine>(data), DHT_OK);
                ASSERT_EQ(std::vector<uint8_t>(data, data + 5), bytes) << clock << " " << step;
                ASSERT_LT(SimLine::now, 5500); // the bus waits this long
            }
}

TEST(Capture, noSensorAndShortedLineEndQuickly)
{
    uint8_t data[5];
    play({}, 50, 25, 70);
    SimLine::phases.clear();
    ASSERT_EQ(dhtCapture<SimLine>(data), DHT_NO_RESPONSE);
    ASSERT_LT(SimLine::now, 500);
    SimLine::now = 0;
    SimLine::stuckLow = true;
    ASSERT_EQ(dhtCapture<SimLine>(data), DHT_NO_RESPONSE);
    ASSERT_LT(SimLine::now, 500);
}

TEST(Capture, answerThatStopsMidwayIsBadData)
{
    uint8_t data[5];
    play({0x02, 0x8C}, 50, 25, 70);
    ASSERT_EQ(dhtCapture<SimLine>(data), DHT_BAD_DATA);
}

static DhtResult decode(uint8_t a, uint8_t b, uint8_t c, uint8_t d, bool dht11, DhtReading &r)
{
    uint8_t data[5] = {a, b, c, d, (uint8_t)(a + b + c + d)};
    return dhtDecode(data, dht11, r);
}

TEST(Decode, dht22)
{
    DhtReading r;
    ASSERT_EQ(decode(0x02, 0x8C, 0x01, 0x5F, false, r), DHT_OK);
    ASSERT_EQ(r.humidity, 652);
    ASSERT_EQ(r.temperature, 351);
    ASSERT_EQ(decode(0x02, 0x8C, 0x80, 0x65, false, r), DHT_OK);
    ASSERT_EQ(r.temperature, -101);
}

TEST(Decode, dht11)
{
    DhtReading r;
    ASSERT_EQ(decode(53, 0, 24, 4, true, r), DHT_OK);
    ASSERT_EQ(r.humidity, 530);
    ASSERT_EQ(r.temperature, 244);
    ASSERT_EQ(decode(53, 0, 10, 0x81, true, r), DHT_OK);
    ASSERT_EQ(r.temperature, -101);
}

TEST(Decode, checksumAndWrongTypeAreRejected)
{
    DhtReading r;
    uint8_t bad[5] = {0x02, 0x8C, 0x01, 0x5F, 0xEF};
    ASSERT_EQ(dhtDecode(bad, false, r), DHT_BAD_DATA);
    ASSERT_EQ(decode(0x02, 0x8C, 0x01, 0x5F, true, r), DHT_BAD_DATA); // DHT22 data read as DHT11
    ASSERT_EQ(decode(53, 0, 24, 4, false, r), DHT_BAD_DATA);          // and the reverse
}

int main(int argc, char **argv)
{
    ::testing::InitGoogleTest(&argc, argv);
    return RUN_ALL_TESTS();
}
