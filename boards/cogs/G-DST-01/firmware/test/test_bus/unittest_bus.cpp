// The 1-Wire master against simulated probes that measure its pulses, and the decoding of their data.
#include "gtest/gtest.h"
#include <algorithm>
#include <vector>
#include "ds_probe.h"

static double now; // us
static double scale; // how slow the cog's clock is: 1.1 = every pause is 10 % longer

struct Device
{
    std::vector<uint8_t> rom, pad;
    double holdFrom = 0, holdTo = 0; // when it pulls the line low
    int phase = 0;                   // 0 command, 1 match, 2 search, 3 function, 4 send scratchpad, 9 deaf
    int bit = 0, step = 0;
    uint8_t shift = 0;
    int converts = 0;

    bool low() const { return now >= holdFrom && now < holdTo; }
    bool romBit(int i) const { return rom[i / 8] >> (i % 8) & 1; }
    void reset(double wait, double length)
    {
        phase = bit = step = shift = 0;
        holdFrom = now + wait;
        holdTo = holdFrom + length;
    }
    // Falling edge: a device that sends a 0 holds the line.
    void slotStart()
    {
        bool out = true;
        if (phase == 2 && step < 2)
            out = romBit(bit) != (step == 1);
        else if (phase == 4)
            out = bit < 72 ? pad[bit / 8] >> (bit % 8) & 1 : true;
        if (!out)
        {
            holdFrom = now;
            holdTo = now + 15; // the shortest the data sheet allows
        }
    }
    void slotEnd(bool in)
    {
        switch (phase)
        {
        case 0:
        case 3:
            shift = shift >> 1 | (in ? 0x80 : 0);
            if (++bit < 8)
                return;
            bit = 0;
            if (phase == 0)
                phase = shift == 0x55 ? 1 : shift == 0xF0 ? 2 : shift == 0xCC ? 3 : 9;
            else
            {
                converts += shift == 0x44;
                phase = shift == 0xBE ? 4 : 9;
            }
            break;
        case 1:
            if (in != romBit(bit))
                phase = 9;
            else if (++bit == 64)
                phase = 3, bit = 0;
            break;
        case 2:
            if (++step < 3)
                return;
            step = 0;
            if (in != romBit(bit) || ++bit == 64)
                phase = 9;
            break;
        case 4:
            ++bit;
            break;
        }
    }
};

struct Sim
{
    static std::vector<Device> devices;
    static bool master, locked, stuck; // master: true = let go
    static double fellAt, roseAt, lockedAt, longestLock, presenceWait, presenceLength;
    static int idles, resets, errors;

    static bool high()
    {
        for (auto &d : devices)
            if (d.low())
                return false;
        return master && !stuck;
    }
    static void low()
    {
        if (roseAt && now - roseAt < 1)
            ++errors;
        master = false;
        fellAt = now;
        for (auto &d : devices)
            d.slotStart();
    }
    static void release()
    {
        if (master)
            return;
        master = true;
        roseAt = now;
        double t = now - fellAt;
        if (t >= 480)
        {
            errors += t > 960;
            ++resets;
            for (auto &d : devices)
                d.reset(presenceWait, presenceLength);
        }
        else if ((t >= 60 && t <= 120) || (t >= 1 && t < 15))
        {
            errors += !locked; // an interrupt could have made it longer
            for (auto &d : devices)
                d.slotEnd(t < 15);
        }
        else
            ++errors;
    }
    static void lock() { locked = true, lockedAt = now; }
    static void unlock()
    {
        locked = false;
        longestLock = std::max(longestLock, now - lockedAt);
    }
    static void idle()
    {
        ++idles;
        errors += !master || locked;
        now += idleTime;
    }
    static double idleTime;
    template <uint16_t us>
    static void pause() { now += us * scale; }
};
std::vector<Device> Sim::devices;
bool Sim::master, Sim::locked, Sim::stuck;
double Sim::fellAt, Sim::roseAt, Sim::lockedAt, Sim::longestLock, Sim::presenceWait, Sim::presenceLength, Sim::idleTime;
int Sim::idles, Sim::resets, Sim::errors;

typedef OneWire<Sim> Bus;

static std::vector<uint8_t> withCrc(std::vector<uint8_t> v)
{
    v.push_back(oneWireCrc(v.data(), v.size()));
    return v;
}
static Device probe(uint8_t family, uint32_t serial)
{
    Device d;
    d.rom = withCrc({family, (uint8_t)serial, (uint8_t)(serial >> 8), (uint8_t)(serial >> 16),
                     (uint8_t)(serial >> 24), 0, 0});
    d.pad = withCrc({0x91, 0x01, 0x4B, 0x46, 0x7F, 0xFF, 0x0C, 0x10});
    return d;
}
static OneWireId idOf(const Device &d)
{
    OneWireId id;
    std::copy(d.rom.begin(), d.rom.end(), id.bytes);
    return id;
}

struct BusTest : ::testing::Test
{
    void SetUp()
    {
        now = 1000;
        scale = 1;
        Sim::devices.clear();
        Sim::master = true;
        Sim::locked = Sim::stuck = false;
        Sim::fellAt = Sim::roseAt = Sim::longestLock = Sim::idleTime = 0;
        Sim::presenceWait = 30;
        Sim::presenceLength = 120;
        Sim::idles = Sim::resets = Sim::errors = 0;
    }
    void TearDown()
    {
        ASSERT_EQ(Sim::errors, 0);
        ASSERT_FALSE(Sim::locked);
        ASSERT_TRUE(Sim::master);
    }
    std::vector<std::vector<uint8_t>> searchAll()
    {
        std::vector<std::vector<uint8_t>> found;
        OneWireId id = {};
        uint8_t fork = 0;
        do
        {
            if (!Bus::search(id, fork))
                break;
            found.push_back(std::vector<uint8_t>(id.bytes, id.bytes + 8));
        } while (fork && found.size() < 50);
        return found;
    }
};

TEST_F(BusTest, presenceIsSeenOverTheWholeDataSheetRange)
{
    ASSERT_FALSE(Bus::reset());
    Sim::devices.push_back(probe(0x28, 1));
    for (double s : {0.9, 1.0, 1.1})
        for (double wait : {15, 30, 60})
            for (double length : {60, 120, 240})
            {
                scale = s;
                Sim::presenceWait = wait;
                Sim::presenceLength = length;
                ASSERT_TRUE(Bus::reset()) << s << " " << wait << " " << length;
            }
}

TEST_F(BusTest, shortedLineIsNoPresence)
{
    Sim::devices.push_back(probe(0x28, 1));
    Sim::stuck = true;
    ASSERT_FALSE(Bus::reset());
    ASSERT_TRUE(searchAll().empty());
    Sim::stuck = false;
    ASSERT_TRUE(Bus::reset());
}

TEST_F(BusTest, readsTheSelectedProbeWithAnyClock)
{
    for (int i = 0; i < 8; ++i)
        Sim::devices.push_back(probe(0x28, 0x1000 + i));
    Sim::devices[5].pad = withCrc({0x5E, 0xFF, 0x4B, 0x46, 0x7F, 0xFF, 0x0C, 0x10});
    for (double s : {0.9, 1.0, 1.1})
    {
        scale = s;
        ASSERT_TRUE(Bus::select(idOf(Sim::devices[5])));
        Bus::write(0xBE);
        for (int i = 0; i < 9; ++i)
            ASSERT_EQ(Bus::read(), Sim::devices[5].pad[i]);
        ASSERT_EQ(Bus::read(), 0xFF);
    }
}

TEST_F(BusTest, skipReachesAllProbes)
{
    for (int i = 0; i < 3; ++i)
        Sim::devices.push_back(probe(0x28, i));
    ASSERT_TRUE(Bus::reset());
    Bus::write(0xCC);
    Bus::write(0x44);
    for (auto &d : Sim::devices)
        ASSERT_EQ(d.converts, 1);
}

TEST_F(BusTest, interruptsAreOffForOneBitAtMost)
{
    Sim::devices.push_back(probe(0x28, 0x5555));
    scale = 1.1;
    ASSERT_EQ(searchAll().size(), 1u);
    ASSERT_LE(Sim::longestLock, 77);
    ASSERT_EQ(Sim::idles, 1 + 8 + 3 * 64); // the reset and every bit wait for I2C first
}

TEST_F(BusTest, longWaitsForI2cDoNoHarm)
{
    Sim::devices.push_back(probe(0x28, 0x5555));
    Sim::devices.push_back(probe(0x28, 0x5556));
    Sim::idleTime = 1000;
    ASSERT_EQ(searchAll().size(), 2u);
}

TEST_F(BusTest, searchFindsEveryDeviceOnce)
{
    ASSERT_TRUE(searchAll().empty());
    srand(1);
    for (int count = 1; count <= 20; ++count)
    {
        Sim::devices.clear();
        std::vector<std::vector<uint8_t>> expected;
        for (int i = 0; i < count; ++i)
        {
            Sim::devices.push_back(probe(i % 3 ? 0x28 : 0x10, count % 2 ? i : rand()));
            expected.push_back(Sim::devices.back().rom);
        }
        auto found = searchAll();
        std::sort(found.begin(), found.end());
        std::sort(expected.begin(), expected.end());
        ASSERT_EQ(found, expected) << count;
    }
}

TEST_F(BusTest, searchRejectsABadChecksum)
{
    Sim::devices.push_back(probe(0x28, 7));
    Sim::devices[0].rom[7] ^= 1;
    ASSERT_TRUE(searchAll().empty());
}

static ProbeResult decode(uint8_t family, std::vector<uint8_t> v, int16_t &t)
{
    v = withCrc(v);
    uint8_t d[9];
    std::copy(v.begin(), v.end(), d);
    return probeDecode(family, d, t);
}

TEST(Decode, matchesTheDataSheetTable)
{
    struct { uint16_t raw; int16_t t; } table[] = {
        {0x07D0, 12500}, {0x0550, 8500}, {0x0191, 2506}, {0x00A2, 1013}, {0x0008, 50},
        {0x0000, 0}, {0xFFF8, -50}, {0xFF5E, -1013}, {0xFE6F, -2506}, {0xFC90, -5500}};
    for (auto &e : table)
        for (uint8_t family : {0x28, 0x22})
        {
            int16_t t = 1;
            ASSERT_EQ(decode(family, {(uint8_t)e.raw, (uint8_t)(e.raw >> 8), 0, 0, 0x7F, 0xFF, 0, 0x10}, t), PROBE_OK);
            ASSERT_EQ(t, e.t);
        }
}

TEST(Decode, ds18s20UsesItsCounters)
{
    int16_t t;
    // Linux w1_therm: whole degrees - 0.25 + (per degree - remaining) / per degree
    ASSERT_EQ(decode(0x10, {0x32, 0x00, 0, 0, 0xFF, 0xFF, 0x0C, 0x10}, t), PROBE_OK);
    ASSERT_EQ(t, 2500);
    ASSERT_EQ(decode(0x10, {0x33, 0x00, 0, 0, 0xFF, 0xFF, 0x04, 0x10}, t), PROBE_OK);
    ASSERT_EQ(t, 2550);
    ASSERT_EQ(decode(0x10, {0xCE, 0xFF, 0, 0, 0xFF, 0xFF, 0x0C, 0x10}, t), PROBE_OK);
    ASSERT_EQ(t, -2500);
    ASSERT_EQ(decode(0x10, {0x32, 0x00, 0, 0, 0xFF, 0xFF, 0x0C, 0x00}, t), PROBE_BAD_DATA);
}

TEST(Decode, rejectsBadData)
{
    int16_t t = 77;
    uint8_t high[9], low[9] = {};
    std::fill(high, high + 9, 0xFF);
    ASSERT_EQ(probeDecode(0x28, high, t), PROBE_NO_RESPONSE);
    ASSERT_EQ(probeDecode(0x28, low, t), PROBE_BAD_DATA);
    uint8_t one[9] = {0x91, 0x01, 0x4B, 0x46, 0x7F, 0xFF, 0x0C, 0x10, 0};
    one[8] = oneWireCrc(one, 8) ^ 1;
    ASSERT_EQ(probeDecode(0x28, one, t), PROBE_BAD_DATA);
    ASSERT_EQ(decode(0x28, {0xD1, 0x07, 0, 0, 0x7F, 0xFF, 0, 0x10}, t), PROBE_BAD_DATA); // over 125 C
    ASSERT_EQ(t, 77);
}

TEST(Decode, checksumMatchesAKnownId)
{
    // Maxim application note 27
    const uint8_t id[8] = {0x02, 0x1C, 0xB8, 0x01, 0x00, 0x00, 0x00, 0xA2};
    ASSERT_EQ(oneWireCrc(id, 7), 0xA2);
    ASSERT_EQ(oneWireCrc(id, 8), 0);
}

int main(int argc, char **argv)
{
    ::testing::InitGoogleTest(&argc, argv);
    return RUN_ALL_TESTS();
}
