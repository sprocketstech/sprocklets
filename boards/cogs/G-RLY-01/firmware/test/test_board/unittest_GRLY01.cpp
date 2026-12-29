// G-RLY-01 register behaviour. Spec: hardware/drivers.md.
#include "gtest/gtest.h"
#include "board.h"
#include <SprockletCore.h>
#include <SprockletWire.h>

static const int RELAY1 = 1 << PB4;
static const int RELAY2 = 1 << PB3;
static const int BOTH = RELAY1 | RELAY2;

class GRLY01_Test : public ::testing::Test
{
protected:
    void SetUp()
    {
        clearMocks();
        ticks = 0;
        board = new GRLY01();
        board->setup();
        write({0xff, 0x10});
    }
    void TearDown() { delete board; }

    void send(std::initializer_list<uint8_t> bytes)
    {
        for (uint8_t b : bytes)
            SprockletWire.mockWrite(b);
        SprockletWire.mockSend();
    }
    void write(std::initializer_list<uint8_t> bytes)
    {
        send(bytes);
        board->loop();
    }
    uint8_t read(uint8_t reg)
    {
        send({reg});
        return SprockletWire.mockRequest();
    }
    uint16_t read16(uint8_t reg)
    {
        send({reg});
        uint16_t hi = SprockletWire.mockRequest();
        return hi << 8 | SprockletWire.mockRequest();
    }
    void run(int ms)
    {
        while (ms--)
        {
            mockSetCurrentTicks(++ticks);
            board->loop();
            ASSERT_FALSE(neverBoth && on() == BOTH);
        }
    }
    int on() { return PORTB & BOTH; }
    GRLY01 *board;
    uint32_t ticks;
    bool neverBoth = false;
};

TEST_F(GRLY01_Test, registerLayoutMatchesSpec)
{
    ASSERT_EQ(read16(0), 0xde08);
    ASSERT_EQ(read16(2), 1);
    ASSERT_EQ(GRLY01_INTERLOCK_REGISTER, 5);
    ASSERT_EQ(GRLY01_HOST_TIMEOUT_REGISTER, 6);
    ASSERT_EQ(GRLY01_RELAY1_REGISTER, 7);
    ASSERT_EQ(GRLY01_RELAY2_REGISTER, 8);
    ASSERT_EQ(GRLY01_PULSE1_REGISTER, 9);
    ASSERT_EQ(GRLY01_PULSE2_REGISTER, 10);
    ASSERT_EQ(GRLY01_STATE1_REGISTER, 11);
    ASSERT_EQ(GRLY01_STATE2_REGISTER, 12);
    ASSERT_EQ(GRLY01_REGISTER_SIZE, 13);
}

TEST_F(GRLY01_Test, offUntilTold)
{
    run(1000);
    ASSERT_EQ(DDRB & BOTH, BOTH);
    ASSERT_EQ(on(), 0);
}

TEST_F(GRLY01_Test, pinsFloatWithoutAnAddress)
{
    delete board;
    clearMocks();
    board = new GRLY01();
    board->setup();
    board->loop();
    ASSERT_EQ(DDRB & BOTH, 0);
    ASSERT_EQ(on(), 0);
}

TEST_F(GRLY01_Test, relaysAreIndependent)
{
    write({GRLY01_RELAY1_REGISTER, 1});
    ASSERT_EQ(on(), RELAY1);
    write({GRLY01_RELAY2_REGISTER, 255});
    ASSERT_EQ(on(), BOTH);
    ASSERT_EQ(read(GRLY01_STATE1_REGISTER), 1);
    ASSERT_EQ(read(GRLY01_STATE2_REGISTER), 1);
    write({GRLY01_RELAY1_REGISTER, 0});
    ASSERT_EQ(on(), RELAY2);
    ASSERT_EQ(read(GRLY01_STATE1_REGISTER), 0);
}

// A write that comes before the first loop() with an address must not be lost.
TEST_F(GRLY01_Test, writeRightAfterAddressing)
{
    delete board;
    clearMocks();
    board = new GRLY01();
    board->setup();
    send({0xff, 0x10});
    send({GRLY01_RELAY1_REGISTER, 1});
    board->loop();
    ASSERT_EQ(on(), RELAY1);
}

TEST_F(GRLY01_Test, pulseEndsByItself)
{
    write({GRLY01_PULSE1_REGISTER, 5});
    ASSERT_EQ(read(GRLY01_PULSE1_REGISTER), 0);
    run(499);
    ASSERT_EQ(on(), RELAY1);
    // Not a setting: a host that restores relay1 after a reset must not find it on.
    ASSERT_EQ(read(GRLY01_RELAY1_REGISTER), 0);
    ASSERT_EQ(read(GRLY01_STATE1_REGISTER), 1);
    run(1);
    ASSERT_EQ(on(), 0);
    ASSERT_EQ(read(GRLY01_STATE1_REGISTER), 0);
}

TEST_F(GRLY01_Test, longestPulseAndRestart)
{
    write({GRLY01_PULSE2_REGISTER, 255});
    run(25499);
    ASSERT_EQ(on(), RELAY2);
    write({GRLY01_PULSE2_REGISTER, 1}); // starts again
    run(99);
    ASSERT_EQ(on(), RELAY2);
    run(1);
    ASSERT_EQ(on(), 0);
}

TEST_F(GRLY01_Test, pulseOnARelayThatIsOnSwitchesItOff)
{
    write({GRLY01_RELAY1_REGISTER, 1});
    run(300);
    write({GRLY01_PULSE1_REGISTER, 2});
    run(199);
    ASSERT_EQ(on(), RELAY1);
    run(1);
    ASSERT_EQ(on(), 0);
    ASSERT_EQ(read(GRLY01_RELAY1_REGISTER), 0);
}

TEST_F(GRLY01_Test, relayWriteEndsThePulse)
{
    write({GRLY01_PULSE1_REGISTER, 5});
    write({GRLY01_RELAY1_REGISTER, 0});
    ASSERT_EQ(on(), 0);
    write({GRLY01_PULSE1_REGISTER, 5});
    write({GRLY01_RELAY1_REGISTER, 1});
    run(1000);
    ASSERT_EQ(on(), RELAY1);
}

TEST_F(GRLY01_Test, interlockLastRequestWinsAfterTheDeadTime)
{
    write({GRLY01_INTERLOCK_REGISTER, 5});
    run(500);
    neverBoth = true;
    write({GRLY01_RELAY1_REGISTER, 1});
    ASSERT_EQ(on(), RELAY1);
    run(1000);
    write({GRLY01_RELAY2_REGISTER, 1});
    ASSERT_EQ(on(), 0);
    ASSERT_EQ(read(GRLY01_RELAY1_REGISTER), 0);
    run(499);
    ASSERT_EQ(on(), 0);
    run(1);
    ASSERT_EQ(on(), RELAY2);
}

TEST_F(GRLY01_Test, interlockWaitsAfterAReset)
{
    write({GRLY01_INTERLOCK_REGISTER, 10, 0, 1});
    run(999);
    ASSERT_EQ(on(), 0);
    run(1);
    ASSERT_EQ(on(), RELAY1);
}

TEST_F(GRLY01_Test, interlockRefusesBothAtOnce)
{
    neverBoth = true;
    write({GRLY01_INTERLOCK_REGISTER, 1, 0, 1, 1});
    run(1000);
    ASSERT_EQ(on(), 0);
    ASSERT_EQ(read(GRLY01_RELAY1_REGISTER), 0);
    ASSERT_EQ(read(GRLY01_RELAY2_REGISTER), 0);
}

TEST_F(GRLY01_Test, turningInterlockOnWithBothOnSwitchesBothOff)
{
    write({GRLY01_RELAY1_REGISTER, 1, 1});
    ASSERT_EQ(on(), BOTH);
    write({GRLY01_INTERLOCK_REGISTER, 1});
    ASSERT_EQ(on(), 0);
}

// The dead time must not shorten the pulse.
TEST_F(GRLY01_Test, pulseWaitsForTheInterlock)
{
    write({GRLY01_INTERLOCK_REGISTER, 5});
    run(500);
    neverBoth = true;
    write({GRLY01_RELAY1_REGISTER, 1});
    write({GRLY01_PULSE2_REGISTER, 3});
    run(499);
    ASSERT_EQ(on(), 0);
    run(1);
    ASSERT_EQ(on(), RELAY2);
    run(299);
    ASSERT_EQ(on(), RELAY2);
    run(1);
    ASSERT_EQ(on(), 0);
}

TEST_F(GRLY01_Test, hostTimeoutSwitchesOff)
{
    write({GRLY01_HOST_TIMEOUT_REGISTER, 2, 1, 1});
    run(1999);
    ASSERT_EQ(on(), BOTH);
    write({GRLY01_HOST_TIMEOUT_REGISTER, 2}); // any write counts
    run(1999);
    ASSERT_EQ(on(), BOTH);
    read(GRLY01_STATE1_REGISTER); // a read doesn't
    run(1);
    ASSERT_EQ(on(), 0);
    ASSERT_EQ(read(GRLY01_RELAY1_REGISTER), 0);
    write({GRLY01_HOST_TIMEOUT_REGISTER, 2}); // stays off until told
    run(10);
    ASSERT_EQ(on(), 0);
    write({GRLY01_RELAY2_REGISTER, 1});
    ASSERT_EQ(on(), RELAY2);
}

TEST_F(GRLY01_Test, noHostTimeoutByDefault)
{
    write({GRLY01_RELAY1_REGISTER, 1});
    run(300000);
    ASSERT_EQ(on(), RELAY1);
}

int main(int argc, char **argv)
{
    ::testing::InitGoogleTest(&argc, argv);
    return RUN_ALL_TESTS();
}
