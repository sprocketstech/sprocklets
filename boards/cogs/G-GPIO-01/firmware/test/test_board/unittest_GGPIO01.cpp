// G-GPIO-01 register behaviour. Spec: hardware/drivers.md.
#include "gtest/gtest.h"
#include "board.h"
#include <SprockletCore.h>
#include <SprockletWire.h>

static const int IO1 = 1 << PB4;
static const int IO2 = 1 << PB3;
static const int OC1B_ON = 3 << COM1B0;

class GGPIO01_Test : public ::testing::Test
{
protected:
    void SetUp()
    {
        clearMocks();
        OCR1A = 77; // the board must not rely on the reset value
        ticks = 0;
        board = new GGPIO01();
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
        }
    }
    GGPIO01 *board;
    uint32_t ticks;
};

TEST_F(GGPIO01_Test, registerLayoutMatchesSpec)
{
    ASSERT_EQ(read16(0), 0xde04);
    ASSERT_EQ(read16(2), 1);
    ASSERT_EQ(GGPIO01_IO1_OUTPUT_REGISTER, 5);
    ASSERT_EQ(GGPIO01_IO2_OUTPUT_REGISTER, 6);
    ASSERT_EQ(GGPIO01_IO1_MODE_REGISTER, 7);
    ASSERT_EQ(GGPIO01_IO2_MODE_REGISTER, 8);
    ASSERT_EQ(GGPIO01_IO1_STATE_REGISTER, 9);
    ASSERT_EQ(GGPIO01_IO2_STATE_REGISTER, 10);
    ASSERT_EQ(GGPIO01_IO1_COUNT_REGISTER, 11);
    ASSERT_EQ(GGPIO01_IO2_COUNT_REGISTER, 12);
    ASSERT_EQ(GGPIO01_IO1_ANALOG_REGISTER, 13);
    ASSERT_EQ(GGPIO01_IO2_ANALOG_REGISTER, 15);
    ASSERT_EQ(GGPIO01_REGISTER_SIZE, 17);
}

TEST_F(GGPIO01_Test, pinsFloatUntilConfigured)
{
    run(100);
    ASSERT_EQ(DDRB & (IO1 | IO2), 0);
    ASSERT_EQ(PORTB & (IO1 | IO2), 0);
    ASSERT_EQ(GTCCR & OC1B_ON, 0);
}

// PB1 is CPGM_OUT: OC1A must hold it steadily high, or the cogs downstream reset.
TEST_F(GGPIO01_Test, cpgmOutStaysHighInEveryMode)
{
    for (uint8_t mode = 0; mode < 8; ++mode)
    {
        write({GGPIO01_IO1_OUTPUT_REGISTER, 100, 100, mode, mode});
        ASSERT_EQ(OCR1A, 0);
        ASSERT_TRUE(DDRB & (1 << PB1));
        ASSERT_TRUE(PORTB & (1 << PB1));
    }
}

TEST_F(GGPIO01_Test, pwmOnIo1)
{
    write({GGPIO01_IO1_OUTPUT_REGISTER, 80, 0, GGPIO01_MODE_PWM});
    ASSERT_TRUE(DDRB & IO1);
    ASSERT_EQ(GTCCR, 1 << PWM1B | OC1B_ON);
    ASSERT_EQ(TCCR1, 1 << CTC1 | 1 << PWM1A | 3 << COM1A0 | 4 << CS10);
    ASSERT_EQ(OCR1C, 255);
    ASSERT_EQ(OCR1B, 255 - 80);
    write({GGPIO01_IO1_OUTPUT_REGISTER, 0});
    ASSERT_EQ(OCR1B, 255);
    write({GGPIO01_IO1_OUTPUT_REGISTER, 255});
    ASSERT_EQ(OCR1B, 0);
}

TEST_F(GGPIO01_Test, leavingPwmReleasesThePin)
{
    write({GGPIO01_IO1_OUTPUT_REGISTER, 80, 0, GGPIO01_MODE_PWM});
    write({GGPIO01_IO1_MODE_REGISTER, GGPIO01_MODE_OUTPUT});
    ASSERT_EQ(GTCCR & OC1B_ON, 0);
    ASSERT_TRUE(DDRB & IO1);
    ASSERT_TRUE(PORTB & IO1);
    write({GGPIO01_IO1_MODE_REGISTER, GGPIO01_MODE_OFF});
    ASSERT_FALSE(DDRB & IO1);
    ASSERT_FALSE(PORTB & IO1);
    ASSERT_EQ(OCR1B, 255);
}

TEST_F(GGPIO01_Test, pwmOnIo2AndUnknownModesAreOff)
{
    for (uint8_t mode : {(uint8_t)GGPIO01_MODE_PWM, (uint8_t)6, (uint8_t)255})
    {
        write({GGPIO01_IO2_OUTPUT_REGISTER, 1});
        write({GGPIO01_IO2_MODE_REGISTER, GGPIO01_MODE_OUTPUT});
        write({GGPIO01_IO2_MODE_REGISTER, mode});
        ASSERT_FALSE(DDRB & IO2);
        ASSERT_FALSE(PORTB & IO2);
        ASSERT_EQ(GTCCR & OC1B_ON, 0);
    }
    write({GGPIO01_IO1_MODE_REGISTER, 200});
    ASSERT_FALSE(DDRB & IO1);
}

TEST_F(GGPIO01_Test, digitalOutputsAreIndependent)
{
    write({GGPIO01_IO1_OUTPUT_REGISTER, 1, 0, GGPIO01_MODE_OUTPUT, GGPIO01_MODE_OUTPUT});
    ASSERT_EQ(DDRB & (IO1 | IO2), IO1 | IO2);
    ASSERT_EQ(PORTB & (IO1 | IO2), IO1);
    write({GGPIO01_IO1_OUTPUT_REGISTER, 0, 255});
    ASSERT_EQ(PORTB & (IO1 | IO2), IO2);
}

TEST_F(GGPIO01_Test, pullupOnlyInPullupMode)
{
    write({GGPIO01_IO1_MODE_REGISTER, GGPIO01_MODE_INPUT_PULLUP, GGPIO01_MODE_INPUT});
    ASSERT_EQ(DDRB & (IO1 | IO2), 0);
    ASSERT_EQ(PORTB & (IO1 | IO2), IO1);
}

TEST_F(GGPIO01_Test, inputIsDebouncedAndChangesCounted)
{
    PINB = IO1 | IO2;
    write({GGPIO01_IO1_MODE_REGISTER, GGPIO01_MODE_INPUT_PULLUP, GGPIO01_MODE_INPUT_PULLUP});
    run(25);
    ASSERT_EQ(read(GGPIO01_IO1_STATE_REGISTER), 1);
    ASSERT_EQ(read(GGPIO01_IO1_COUNT_REGISTER), 0); // the starting level is not a change

    PINB = IO2; // 10 ms glitch
    run(10);
    PINB = IO1 | IO2;
    run(25);
    ASSERT_EQ(read(GGPIO01_IO1_COUNT_REGISTER), 0);

    PINB = IO2; // press and release between two polls
    run(25);
    ASSERT_EQ(read(GGPIO01_IO1_STATE_REGISTER), 0);
    PINB = IO1 | IO2;
    run(25);
    ASSERT_EQ(read(GGPIO01_IO1_STATE_REGISTER), 1);
    ASSERT_EQ(read(GGPIO01_IO1_COUNT_REGISTER), 2);
    ASSERT_EQ(read(GGPIO01_IO2_COUNT_REGISTER), 0);

    write({GGPIO01_IO1_MODE_REGISTER, GGPIO01_MODE_OFF});
    ASSERT_EQ(read(GGPIO01_IO1_STATE_REGISTER), 0);
    ASSERT_EQ(read(GGPIO01_IO1_COUNT_REGISTER), 0);
}

TEST_F(GGPIO01_Test, countWraps)
{
    write({GGPIO01_IO2_MODE_REGISTER, GGPIO01_MODE_INPUT});
    run(25);
    for (int i = 0; i < 257; ++i)
    {
        PINB ^= IO2;
        run(25);
    }
    ASSERT_EQ(read(GGPIO01_IO2_COUNT_REGISTER), 1);
}

TEST_F(GGPIO01_Test, analogIsAveragedAndHeldFor50ms)
{
    mockSetAnalog(A2, 1023);
    mockSetAnalog(A3, 300);
    write({GGPIO01_IO1_MODE_REGISTER, GGPIO01_MODE_ANALOG, GGPIO01_MODE_ANALOG});
    run(50);
    ASSERT_EQ(read16(GGPIO01_IO1_ANALOG_REGISTER), 1023);
    ASSERT_EQ(read16(GGPIO01_IO2_ANALOG_REGISTER), 300);

    mockSetAnalog(A3, 100);
    run(25);
    ASSERT_EQ(read16(GGPIO01_IO2_ANALOG_REGISTER), 300);
    mockSetAnalog(A3, 200);
    run(25);
    ASSERT_NEAR(read16(GGPIO01_IO2_ANALOG_REGISTER), 150, 3);

    write({GGPIO01_IO2_MODE_REGISTER, GGPIO01_MODE_OFF});
    ASSERT_EQ(read16(GGPIO01_IO2_ANALOG_REGISTER), 0);
}

// More samples than fit the 16-bit sum must not overflow it.
TEST_F(GGPIO01_Test, manyFullScaleSamplesDontOverflow)
{
    mockSetAnalog(A2, 1023);
    write({GGPIO01_IO1_MODE_REGISTER, GGPIO01_MODE_ANALOG});
    for (int i = 0; i < 500; ++i)
        board->loop();
    run(50);
    ASSERT_EQ(read16(GGPIO01_IO1_ANALOG_REGISTER), 1023);
}

int main(int argc, char **argv)
{
    ::testing::InitGoogleTest(&argc, argv);
    return RUN_ALL_TESTS();
}
