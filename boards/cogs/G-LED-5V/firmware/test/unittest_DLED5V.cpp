#include "gtest/gtest.h"
#include "board.h"
#include <Arduino.h>
#include <TinyWireS.h>
#include <sprocklets/D_LED_5V_defs.h>

class DLED5V_Test : public ::testing::Test
{
protected:
    virtual void SetUp()
    {
        clearMocks();
        board = new DLED5V();
        // The board will start out in address programming mode,
        // so we program it via the mocked tinywire.
        // All tests then will have one pass of loop()
        board->setup();
        TinyWireS.mockWrite(SET_DEVICE_ADDR_REGISTER);
        TinyWireS.mockWrite(0x11);
        TinyWireS.mockSend();
        board->loop();
    }

    virtual void TearDown()
    {
        delete board;
    }
    DLED5V *board{nullptr};
};

TEST_F(DLED5V_Test, setPB4AsOutput)
{
    ASSERT_TRUE((DDRB >> PB4) & 1U);
}

TEST_F(DLED5V_Test, setPB3AsInput)
{
    ASSERT_FALSE((DDRB >> PB3) & 1U);
}

TEST_F(DLED5V_Test, enablePB3Pullup)
{
    ASSERT_TRUE((PORTB >> PB3) & 1U);
}

TEST_F(DLED5V_Test, enableFastPWMOnPB4)
{
    ASSERT_EQ(GTCCR, 1 << PWM1B | 3 << COM1B0);
    ASSERT_EQ(TCCR1, 3 << COM1A0 | 7 << CS10);
}

TEST_F(DLED5V_Test, turnOffIfDisabled)
{
    TinyWireS.mockWrite(::sprockets::DLED5V_LED_STATE_REGISTER);
    TinyWireS.mockWrite(0);
    TinyWireS.mockSend();
    board->loop();
    ASSERT_EQ(OCR1B, 255);
}

TEST_F(DLED5V_Test, turnOnIfEnabledStatic)
{
    TinyWireS.mockWrite(::sprockets::DLED5V_LED_EFFECT_REGISTER);
    TinyWireS.mockWrite(::sprockets::DLED5V_EFFECT_STATIC);

    TinyWireS.mockSend();

    TinyWireS.mockWrite(::sprockets::DLED5V_LED_BRIGHTNESS_REGISTER);
    TinyWireS.mockWrite(80);
    TinyWireS.mockSend();

    TinyWireS.mockWrite(::sprockets::DLED5V_LED_STATE_REGISTER);
    TinyWireS.mockWrite(1);
    TinyWireS.mockSend();
    board->loop();

    // OCR1B is inverted, so will be set to 255 - 80
    ASSERT_EQ(OCR1B, 255 - 80);
}