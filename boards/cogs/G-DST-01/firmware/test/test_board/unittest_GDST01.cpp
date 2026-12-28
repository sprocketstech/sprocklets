// G-DST-01 register behaviour, with the probes replaced. Spec: hardware/sensors.md.
#include "gtest/gtest.h"
#include <vector>
#include "board.h"
#include "probe_line.h"
#include "probe_store.h"
#include <SprockletCore.h>
#include <SprockletWire.h>

struct FakeProbe
{
    uint8_t family, serial;
    int16_t value;
    ProbeResult result;
};
static std::vector<FakeProbe> line;
static uint32_t ticks, convertedAt;
static int converts, reads;
static bool readTooEarly;

static uint8_t eeprom[8][8];
static int eepromWrites;

static OneWireId idOf(const FakeProbe &p)
{
    OneWireId id = {{p.family, p.serial, 2, 3, 4, 5, 6, 0}};
    id.bytes[7] = oneWireCrc(id.bytes, 7);
    return id;
}

OneWireId probeLoad(uint8_t slot)
{
    OneWireId id;
    memcpy(id.bytes, eeprom[slot], 8);
    return id;
}
void probeSave(uint8_t slot, const OneWireId &id)
{
    ++eepromWrites;
    memcpy(eeprom[slot], id.bytes, 8);
}
void probeErase(uint8_t slot) { eeprom[slot][0] = 0xFF; }

void probeInit() {}
bool probeSearch(OneWireId &id, uint8_t &fork)
{
    if (fork >= line.size())
    {
        fork = 0;
        return false;
    }
    id = idOf(line[fork]);
    fork = (fork + 1u) % line.size();
    return true;
}
bool probeConvertAll()
{
    ++converts;
    convertedAt = ticks;
    return !line.empty();
}
ProbeResult probeRead(const OneWireId &id, int16_t &temperature)
{
    ++reads;
    readTooEarly |= ticks - convertedAt < 825; // 750 ms with a clock that is 10 % fast
    for (auto &p : line)
    {
        OneWireId other = idOf(p);
        if (!memcmp(other.bytes, id.bytes, 8))
        {
            if (p.result == PROBE_OK)
                temperature = p.value;
            return p.result;
        }
    }
    return PROBE_NO_RESPONSE;
}

class GDST01_Test : public ::testing::Test
{
protected:
    void SetUp()
    {
        clearMocks();
        line.clear();
        ticks = converts = reads = 0;
        readTooEarly = false;
        eepromWrites = 0;
        memset(eeprom, 0xFF, sizeof(eeprom));
        board = nullptr;
        restart();
    }
    void restart()
    {
        delete board;
        board = new GDST01();
        board->setup();
        write({0xff, 0x10});
    }
    uint8_t serial(int slot) { return id(slot) >> 8; }
    void TearDown()
    {
        ASSERT_FALSE(readTooEarly);
        delete board;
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
    uint8_t status(int slot) { return read(GDST01_STATUS1_REGISTER + slot); }
    int16_t temperature(int slot)
    {
        uint8_t reg = GDST01_TEMPERATURE1_REGISTER + 2 * slot;
        return read(reg) << 8 | read(reg + 1);
    }
    uint64_t id(int slot)
    {
        uint64_t v = 0;
        for (int i = 0; i < 8; ++i)
            v = v << 8 | read(GDST01_ID_HIGH1_REGISTER + 8 * slot + i);
        return v;
    }
    void run(uint32_t ms)
    {
        while (ms--)
        {
            mockSetCurrentTicks(++ticks);
            board->loop();
        }
    }
    void add(uint8_t serial, int16_t value) { line.push_back({0x28, serial, value, PROBE_OK}); }
    GDST01 *board;
};

TEST_F(GDST01_Test, registerLayoutMatchesSpec)
{
    ASSERT_EQ(read(0) << 8 | read(1), 0xde07);
    ASSERT_EQ(read(2) << 8 | read(3), 1);
    ASSERT_EQ(GDST01_INTERVAL_REGISTER, 5);
    ASSERT_EQ(GDST01_FORGET_REGISTER, 6);
    ASSERT_EQ(GDST01_READ_COUNT_REGISTER, 7);
    ASSERT_EQ(GDST01_STATUS1_REGISTER, 8);
    ASSERT_EQ(GDST01_STATUS8_REGISTER, 15);
    ASSERT_EQ(GDST01_TEMPERATURE1_REGISTER, 16);
    ASSERT_EQ(GDST01_TEMPERATURE8_REGISTER, 30);
    ASSERT_EQ(GDST01_ID_HIGH1_REGISTER, 32);
    ASSERT_EQ(GDST01_ID_LOW1_REGISTER, 36);
    ASSERT_EQ(GDST01_ID_LOW8_REGISTER, 92);
    ASSERT_EQ(GDST01_REGISTER_SIZE, 96);
    ASSERT_EQ(read(GDST01_INTERVAL_REGISTER), 10);
}

TEST_F(GDST01_Test, firstReadingComesWithinASecond)
{
    add(1, 2150);
    add(2, -550);
    run(900);
    ASSERT_EQ(converts, 1);
    ASSERT_EQ(status(0), GDST01_STATUS_OK);
    ASSERT_EQ(temperature(0), 2150);
    ASSERT_EQ(temperature(1), -550);
    ASSERT_EQ(status(2), GDST01_STATUS_EMPTY);
    ASSERT_EQ(id(0) & 0xFFFFFFFFFFFFFFull, 0x06050403020128ull);
    ASSERT_EQ(id(0) >> 56, idOf(line[0]).bytes[7]);
    ASSERT_EQ(id(2), 0u);
    ASSERT_EQ(read(GDST01_READ_COUNT_REGISTER), 2);
}

TEST_F(GDST01_Test, intervalIsKeptAndNeverBelowTwoSeconds)
{
    add(1, 2150);
    run(9900);
    ASSERT_EQ(converts, 1);
    run(200);
    ASSERT_EQ(converts, 2);
    write({GDST01_INTERVAL_REGISTER, 0});
    run(1900);
    ASSERT_EQ(converts, 2);
    run(200);
    ASSERT_EQ(converts, 3);
}

TEST_F(GDST01_Test, noProbesIsNoProblem)
{
    run(30000);
    ASSERT_EQ(converts, 3);
    ASSERT_EQ(reads, 0);
    for (int i = 0; i < 8; ++i)
        ASSERT_EQ(status(i), GDST01_STATUS_EMPTY);
}

TEST_F(GDST01_Test, errorShowsAfterThreeFailuresAndKeepsTheValue)
{
    add(1, 2150);
    add(2, 1000);
    run(900);
    line[0].result = PROBE_NO_RESPONSE;
    run(10000); // failure 1
    ASSERT_EQ(converts, 2);
    run(2050); // failure 2, soon after
    ASSERT_EQ(converts, 3);
    ASSERT_EQ(status(0), GDST01_STATUS_OK);
    run(2050); // failure 3
    ASSERT_EQ(status(0), GDST01_STATUS_NO_RESPONSE);
    ASSERT_EQ(temperature(0), 2150);
    ASSERT_EQ(status(1), GDST01_STATUS_OK);
    run(9000); // and then at the interval only
    ASSERT_EQ(converts, 4);
    line[0].result = PROBE_BAD_DATA;
    run(1100);
    ASSERT_EQ(status(0), GDST01_STATUS_BAD_DATA);
    line[0].result = PROBE_OK;
    run(10000);
    ASSERT_EQ(status(0), GDST01_STATUS_OK);
}

TEST_F(GDST01_Test, probesKeepTheirSlots)
{
    add(5, 500);
    run(900);
    line.insert(line.begin(), {0x28, 1, 100, PROBE_OK}); // comes first in the search
    run(10000);
    ASSERT_EQ(temperature(0), 500);
    ASSERT_EQ(temperature(1), 100);
    ASSERT_EQ(status(1), GDST01_STATUS_OK);
}

TEST_F(GDST01_Test, orderSurvivesARestart)
{
    add(5, 500);
    run(900);
    line.insert(line.begin(), {0x28, 1, 100, PROBE_OK});
    run(10000);
    restart();
    ASSERT_EQ(serial(0), 5); // known at once
    ASSERT_EQ(status(0), GDST01_STATUS_EMPTY);
    run(900);
    ASSERT_EQ(temperature(0), 500);
    ASSERT_EQ(temperature(1), 100);
    ASSERT_EQ(eepromWrites, 2); // once per probe
}

TEST_F(GDST01_Test, missingProbeKeepsItsNumberOverARestart)
{
    add(1, 100);
    add(2, 200);
    run(900);
    line.erase(line.begin());
    line.push_back({0x28, 3, 300, PROBE_OK});
    restart();
    run(6000);
    ASSERT_EQ(status(0), GDST01_STATUS_NO_RESPONSE);
    ASSERT_EQ(temperature(1), 200);
    ASSERT_EQ(temperature(2), 300);
}

TEST_F(GDST01_Test, damagedMemoryIsAnEmptySlot)
{
    add(1, 100);
    run(900);
    eeprom[0][3] ^= 1;
    memset(eeprom[1], 0, 8); // passes the checksum
    restart();
    ASSERT_EQ(id(0), 0u);
    ASSERT_EQ(id(1), 0u);
    run(900);
    ASSERT_EQ(serial(0), 1);
}

TEST_F(GDST01_Test, forgetOneLetsTheNextProbeTakeItsNumber)
{
    for (int i = 0; i < 8; ++i)
        add(i, i * 100);
    run(900);
    line.erase(line.begin() + 3);
    add(20, 2000);
    run(40000);
    ASSERT_EQ(status(3), GDST01_STATUS_NO_RESPONSE); // full, and nothing is replaced unasked
    ASSERT_EQ(serial(3), 3);

    write({GDST01_FORGET_REGISTER, 4});
    ASSERT_EQ(read(GDST01_FORGET_REGISTER), 0);
    ASSERT_EQ(id(3), 0u);
    ASSERT_EQ(status(3), GDST01_STATUS_EMPTY);
    ASSERT_EQ(temperature(3), 0);
    run(11000);
    ASSERT_EQ(serial(3), 20);
    ASSERT_EQ(temperature(3), 2000);
    for (int i = 0; i < 8; ++i)
        if (i != 3)
            ASSERT_EQ(serial(i), i);
}

TEST_F(GDST01_Test, forgetAllStartsOver)
{
    add(5, 500);
    run(900);
    line.insert(line.begin(), {0x28, 1, 100, PROBE_OK});
    run(10000);
    line.clear();
    write({GDST01_FORGET_REGISTER, 255});
    ASSERT_EQ(read(GDST01_FORGET_REGISTER), 0);
    restart(); // it is gone from the memory too
    for (int i = 0; i < 8; ++i)
        ASSERT_EQ(id(i), 0u);
    add(1, 100);
    run(900);
    add(5, 500);
    run(10000);
    ASSERT_EQ(serial(0), 1);
    ASSERT_EQ(serial(1), 5);
}

TEST_F(GDST01_Test, forgetIsIgnoredRightAfterARestartAndForOtherValues)
{
    add(1, 100);
    run(900);
    restart();
    write({GDST01_FORGET_REGISTER, 255}); // a host that restores everything
    ASSERT_EQ(read(GDST01_FORGET_REGISTER), 0);
    ASSERT_EQ(serial(0), 1);
    run(5000);
    ASSERT_EQ(serial(0), 1);
    for (uint8_t v : {2, 9, 254})
        write({GDST01_FORGET_REGISTER, v});
    ASSERT_EQ(serial(0), 1);
    ASSERT_EQ(eeprom[0][0], 0x28);
    write({GDST01_FORGET_REGISTER, 1});
    ASSERT_EQ(serial(0), 0);
}

TEST_F(GDST01_Test, otherDevicesAreIgnored)
{
    line.push_back({0x01, 1, 100, PROBE_OK}); // iButton
    line.push_back({0x3B, 2, 100, PROBE_OK}); // DS1825 or MAX31850
    add(3, 300);
    line.push_back({0x10, 4, 400, PROBE_OK});
    line.push_back({0x22, 5, 500, PROBE_OK});
    run(900);
    ASSERT_EQ(temperature(0), 300);
    ASSERT_EQ(temperature(1), 400);
    ASSERT_EQ(temperature(2), 500);
    ASSERT_EQ(id(3), 0u);
}

TEST_F(GDST01_Test, powerUpValueIsNotATemperature)
{
    add(1, 8500);
    run(6000);
    ASSERT_EQ(status(0), GDST01_STATUS_BAD_DATA);
    line[0].value = 8494;
    run(10000);
    ASSERT_EQ(status(0), GDST01_STATUS_OK);
    line[0].value = 8500; // but it is one when the probe is that hot
    run(10000);
    ASSERT_EQ(status(0), GDST01_STATUS_OK);
    ASSERT_EQ(temperature(0), 8500);
}

int main(int argc, char **argv)
{
    ::testing::InitGoogleTest(&argc, argv);
    return RUN_ALL_TESTS();
}
