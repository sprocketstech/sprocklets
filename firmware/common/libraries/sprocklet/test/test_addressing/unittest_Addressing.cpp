// Address register (0xff) and register-file bounds. Spec: sprocklets_spec/protocol/i2c.md.
#include "gtest/gtest.h"
#include <SprockletCore.h>
#include <SprockletWire.h>
#include <Sprocklet.h>
#include <avr/wdt.h>

// A register file longer than 127 bytes, so register 0x7f is ordinary data.
static const uint8_t REG_SIZE = 200;

class BigSprocklet : public Sprocklet<REG_SIZE>
{
public:
    int updates = 0;
    uint8_t reg(uint8_t r) { return getRegister<uint8_t>(r); }

protected:
    void onBoot() {}
    void onSetup() {}
    void onLoop() {}
    void onRegisterUpdate(uint8_t) { ++updates; }
};

class Addressing_Test : public ::testing::Test
{
protected:
    void SetUp()
    {
        clearMocks();
        while (SprockletWire.mockPending())
            SprockletWire.receive();
        cog = new BigSprocklet();
        cog->setup();
    }
    void TearDown() { delete cog; }

    void write(std::initializer_list<uint8_t> bytes)
    {
        for (uint8_t b : bytes)
            SprockletWire.mockWrite(b);
        SprockletWire.mockSend();
    }
    void program(uint8_t addr) { write({SET_DEVICE_ADDR_REGISTER, addr}); }

    BigSprocklet *cog{nullptr};
};

TEST_F(Addressing_Test, watchdogRunsAndIsFedBeforeAndAfterAddressing)
{
    ASSERT_EQ(mockWdtTimeout, WDTO_1S);
    mockWdtResets = 0;
    cog->loop();
    ASSERT_EQ(mockWdtResets, 1);
    program(0x10);
    cog->loop();
    ASSERT_EQ(mockWdtResets, 2);
}

TEST_F(Addressing_Test, longDelayFeedsTheWatchdog)
{
    mockWdtResets = 0;
    sprocket_delay(3000);
    ASSERT_EQ(mockWdtResets, 3000);
}

TEST_F(Addressing_Test, addressRegisterIs0xff)
{
    ASSERT_EQ(SET_DEVICE_ADDR_REGISTER, 0xff);
}

TEST_F(Addressing_Test, unaddressedCogListensAt0x0a)
{
    ASSERT_EQ(SprockletWire.mockAddress(), 0x0a);
    write({SET_DEVICE_ADDR_REGISTER});
    ASSERT_EQ(SprockletWire.mockRequest(), 0x0a);
}

TEST_F(Addressing_Test, programmingAtOxffAdoptsAddressAndRaisesCpgmOut)
{
    program(0x10);
    ASSERT_EQ(SprockletWire.mockAddress(), 0x10);
    ASSERT_TRUE((PORTB >> PB1) & 1U);
}

TEST_F(Addressing_Test, oldRegister0x7fDoesNotProgram)
{
    write({0x7f, 0x10});
    ASSERT_EQ(SprockletWire.mockAddress(), 0x0a);
    ASSERT_EQ(SprockletWire.mockPending(), 0); // data byte discarded
}

TEST_F(Addressing_Test, readingOxffReturnsAddressRepeatedly)
{
    program(0x12);
    write({SET_DEVICE_ADDR_REGISTER});
    ASSERT_EQ(SprockletWire.mockRequest(), 0x12);
    ASSERT_EQ(SprockletWire.mockRequest(), 0x12);
}

TEST_F(Addressing_Test, register0x7fIsOrdinaryDataWhenFileIsLarge)
{
    program(0x10);
    write({0x7e, 0xaa, 0xbb, 0xcc});
    ASSERT_EQ(cog->reg(0x7e), 0xaa);
    ASSERT_EQ(cog->reg(0x7f), 0xbb);
    ASSERT_EQ(cog->reg(0x80), 0xcc);
    write({0x7f});
    ASSERT_EQ(SprockletWire.mockRequest(), 0xbb);
    ASSERT_EQ(SprockletWire.mockRequest(), 0xcc);
}

TEST_F(Addressing_Test, writeTo0xffWhenAddressedIsIgnored)
{
    program(0x10);
    cog->updates = 0;
    write({SET_DEVICE_ADDR_REGISTER, 0x20});
    ASSERT_EQ(SprockletWire.mockAddress(), 0x10);
    ASSERT_EQ(cog->updates, 0);
    ASSERT_EQ(SprockletWire.mockPending(), 0);
}

TEST_F(Addressing_Test, writePastRegisterFileIsIgnoredAndDrained)
{
    program(0x10);
    cog->updates = 0;
    write({REG_SIZE + 5, 1, 2, 3});
    ASSERT_EQ(cog->updates, 0);
    ASSERT_EQ(SprockletWire.mockPending(), 0);
    // the next transaction still parses its register byte correctly
    write({0x05, 0x42});
    ASSERT_EQ(cog->reg(0x05), 0x42);
}

TEST_F(Addressing_Test, readPastRegisterFileReturnsZero)
{
    program(0x10);
    write({REG_SIZE + 5});
    ASSERT_EQ(SprockletWire.mockRequest(), 0x00);
    ASSERT_EQ(SprockletWire.mockRequest(), 0x00);
}

TEST_F(Addressing_Test, unaddressedCogIgnoresOrdinaryWrites)
{
    write({0x05, 0x42, 0x43});
    ASSERT_EQ(cog->reg(0x05), 0x00);
    ASSERT_EQ(SprockletWire.mockPending(), 0);
}

TEST_F(Addressing_Test, writeWrapsAtEndOfRegisterFile)
{
    program(0x10);
    write({REG_SIZE - 1, 0x11, 0x22});
    ASSERT_EQ(cog->reg(REG_SIZE - 1), 0x11);
    ASSERT_EQ(cog->reg(0), 0x22);
}

int main(int argc, char **argv)
{
    ::testing::InitGoogleTest(&argc, argv);
    return RUN_ALL_TESTS();
}
