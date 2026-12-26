// The bit-banged bus against a simulated SHT40, and the decoding of its data.
#include "gtest/gtest.h"
#include <vector>
#include "sht_bus.h"

// An I2C target at 0x44 on two open-drain lines. It moves on the edges it sees, like the real one.
struct Sim
{
    static bool masterSda, masterScl, targetSda; // true = let go
    static bool present, busy, sclStuck;
    static int holdSda; // clocks for which the sensor holds SDA low, left over from an earlier transfer
    static int bit, starts, stops, pauses;
    static bool active, reading;
    static uint8_t shift;
    static size_t next;
    static std::vector<uint8_t> commands, answer;

    static bool sda() { return masterSda && targetSda && holdSda == 0; }
    static bool scl() { return masterScl && !sclStuck; }
    static void pause() { ++pauses; }

    static void sda(bool high)
    {
        bool before = sda();
        masterSda = high;
        if (scl() && before != sda())
        {
            if (sda())
            {
                ++stops;
                active = false;
            }
            else
            {
                ++starts;
                active = true;
                reading = false;
                bit = -1;
                shift = 0;
                next = 0;
                addressed = false;
            }
            targetSda = true;
        }
    }

    static void scl(bool high)
    {
        bool before = scl();
        masterScl = high;
        if (before == scl())
            return;
        scl() ? rise() : fall();
    }

    static bool addressed;
    static void rise()
    {
        if (!active)
            return;
        if (bit < 8)
        {
            if (!reading)
                shift = shift << 1 | sda();
        }
        else if (reading && addressed)
            lastAck = !sda();
    }
    static bool lastAck;
    static void fall()
    {
        if (holdSda > 0)
            --holdSda;
        if (!active)
            return;
        ++bit;
        if (bit == 8)
        {
            if (reading && addressed)
                targetSda = true; // the master acknowledges
            else
                targetSda = !acknowledge();
        }
        else
        {
            if (bit == 9)
            {
                bit = 0;
                targetSda = true;
                if (pendingRead)
                {
                    pendingRead = false;
                    reading = true;
                    lastAck = true;
                }
                else if (reading)
                    ++next;
                shift = 0;
            }
            if (reading && lastAck)
                targetSda = next < answer.size() ? answer[next] >> (7 - bit) & 1 : true;
        }
    }
    static bool pendingRead;
    static bool acknowledge()
    {
        if (addressed)
        {
            commands.push_back(shift);
            return true;
        }
        if (!present || shift >> 1 != SHT_ADDRESS || ((shift & 1) && busy))
        {
            active = false;
            return false;
        }
        addressed = true;
        pendingRead = shift & 1;
        return true;
    }

    static void reset()
    {
        masterSda = masterScl = targetSda = present = true;
        busy = sclStuck = active = reading = addressed = pendingRead = lastAck = false;
        holdSda = bit = starts = stops = pauses = 0;
        next = 0;
        shift = 0;
        commands.clear();
        answer = {0xBE, 0xEF, 0x92, 0x66, 0x66, 0x93};
    }
};
bool Sim::masterSda, Sim::masterScl, Sim::targetSda, Sim::present, Sim::busy, Sim::sclStuck, Sim::active,
    Sim::reading, Sim::addressed, Sim::pendingRead, Sim::lastAck;
int Sim::holdSda, Sim::bit, Sim::starts, Sim::stops, Sim::pauses;
uint8_t Sim::shift;
size_t Sim::next;
std::vector<uint8_t> Sim::commands, Sim::answer;

typedef ShtBus<Sim> Bus;

struct BusTest : ::testing::Test
{
    void SetUp() { Sim::reset(); }
    void expectIdle()
    {
        ASSERT_TRUE(Sim::sda());
        ASSERT_TRUE(Sim::scl());
        ASSERT_FALSE(Sim::active);
    }
};

TEST_F(BusTest, measureSendsTheCommand)
{
    ASSERT_TRUE(Bus::measure());
    ASSERT_EQ(Sim::commands, std::vector<uint8_t>{0xFD});
    ASSERT_EQ(Sim::starts, 1);
    ASSERT_EQ(Sim::stops, 1);
    expectIdle();
}

TEST_F(BusTest, readReturnsAllBytesAndEndsWithoutAcknowledge)
{
    uint8_t data[6];
    ASSERT_EQ(Bus::read(data), SHT_OK);
    ASSERT_EQ(std::vector<uint8_t>(data, data + 6), Sim::answer);
    ASSERT_FALSE(Sim::lastAck);
    ASSERT_EQ(Sim::starts, 1);
    ASSERT_EQ(Sim::stops, 1);
    expectIdle();
    ASSERT_TRUE(Bus::measure()); // and the bus is usable afterwards
}

TEST_F(BusTest, missingOrBusySensorIsNoResponse)
{
    uint8_t data[6];
    Sim::busy = true;
    ASSERT_EQ(Bus::read(data), SHT_NO_RESPONSE);
    expectIdle();
    Sim::busy = false;
    Sim::present = false;
    ASSERT_FALSE(Bus::measure());
    ASSERT_TRUE(Sim::commands.empty());
    expectIdle();
}

TEST_F(BusTest, sensorLeftInTheMiddleOfAByteIsClockedFree)
{
    for (int clocks = 1; clocks <= 9; ++clocks)
    {
        Sim::reset();
        Sim::holdSda = clocks;
        ASSERT_TRUE(Bus::measure()) << clocks;
        ASSERT_EQ(Sim::commands, std::vector<uint8_t>{0xFD});
    }
}

TEST_F(BusTest, shortedLineEndsQuickly)
{
    uint8_t data[6];
    Sim::holdSda = 1000;
    ASSERT_FALSE(Bus::measure());
    ASSERT_EQ(Bus::read(data), SHT_NO_RESPONSE);
    Sim::reset();
    Sim::sclStuck = true;
    ASSERT_FALSE(Bus::measure());
    ASSERT_EQ(Bus::read(data), SHT_NO_RESPONSE);
    ASSERT_LT(Sim::pauses, 200);
}

static uint8_t crcOf(uint16_t v)
{
    uint8_t c = 0xFF;
    for (int i = 15; i >= 0; --i)
        c = (c << 1) ^ ((c >> 7 ^ (v >> i & 1)) ? 0x31 : 0);
    return c;
}
static ShtResult decode(uint16_t t, uint16_t h, ShtReading &r)
{
    uint8_t d[6] = {(uint8_t)(t >> 8), (uint8_t)t, crcOf(t), (uint8_t)(h >> 8), (uint8_t)h, crcOf(h)};
    return shtDecode(d, r);
}

TEST(Decode, checksumMatchesTheDataSheetExample)
{
    ShtReading r;
    uint8_t d[6] = {0xBE, 0xEF, 0x92, 0xBE, 0xEF, 0x92};
    ASSERT_EQ(shtDecode(d, r), SHT_OK);
    d[2] ^= 1;
    ASSERT_EQ(shtDecode(d, r), SHT_BAD_DATA);
    d[2] ^= 1;
    d[4] ^= 0x10;
    ASSERT_EQ(shtDecode(d, r), SHT_BAD_DATA);
    uint8_t low[6] = {}, high[6] = {0xff, 0xff, 0xff, 0xff, 0xff, 0xff}; // SDA stuck
    ASSERT_EQ(shtDecode(low, r), SHT_BAD_DATA);
    ASSERT_EQ(shtDecode(high, r), SHT_BAD_DATA);
}

TEST(Decode, matchesTheFormulasOverTheWholeRange)
{
    ShtReading r;
    for (uint32_t s = 0; s <= 65535; s += 5)
    {
        ASSERT_EQ(decode(s, s, r), SHT_OK);
        ASSERT_NEAR(r.temperature, 100 * (-45 + 175.0 * s / 65535), 0.501);
        double h = 100 * (-6 + 125.0 * s / 65535);
        ASSERT_NEAR(r.humidity, h < 0 ? 0 : h > 10000 ? 10000 : h, 0.501);
    }
    ASSERT_EQ(r.temperature, 13000);
    ASSERT_EQ(r.humidity, 10000);
}

int main(int argc, char **argv)
{
    ::testing::InitGoogleTest(&argc, argv);
    return RUN_ALL_TESTS();
}
