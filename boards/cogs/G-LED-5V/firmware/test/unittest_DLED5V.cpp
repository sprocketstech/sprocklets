#include "gtest/gtest.h"
#include "board.h"
#include <SprockletCore.h>
#include <SprockletWire.h>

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
        SprockletWire.mockWrite(SET_DEVICE_ADDR_REGISTER);
        SprockletWire.mockWrite(0x11);
        SprockletWire.mockSend();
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
    // CK/8 with TOP 255: 8 MHz / 8 / 256 = 3.9 kHz
    ASSERT_EQ(TCCR1, 1 << CTC1 | 1 << PWM1A | 3 << COM1A0 | 4 << CS10);
    ASSERT_EQ(OCR1C, 255);
}

TEST_F(DLED5V_Test, turnOffIfDisabled)
{
    SprockletWire.mockWrite(DLED5V_LED_STATE_REGISTER);
    SprockletWire.mockWrite(0);
    SprockletWire.mockSend();
    board->loop();
    ASSERT_EQ(OCR1B, 255);
}

TEST_F(DLED5V_Test, turnOnIfEnabledStatic)
{
    SprockletWire.mockWrite(DLED5V_LED_EFFECT_REGISTER);
    SprockletWire.mockWrite(DLED5V_EFFECT_STATIC);

    SprockletWire.mockSend();

    SprockletWire.mockWrite(DLED5V_LED_BRIGHTNESS_REGISTER);
    SprockletWire.mockWrite(80);
    SprockletWire.mockSend();

    SprockletWire.mockWrite(DLED5V_LED_STATE_REGISTER);
    SprockletWire.mockWrite(1);
    SprockletWire.mockSend();
    board->loop();

    // OCR1B is inverted, so will be set to 255 - 80
    ASSERT_EQ(OCR1B, 255 - 80);
}

// A host can write any byte to the effect register; out of range must fall back, not index past the table.
TEST_F(DLED5V_Test, outOfRangeEffectFallsBackToStatic)
{
    SprockletWire.mockWrite(DLED5V_LED_EFFECT_REGISTER);
    SprockletWire.mockWrite(200);
    SprockletWire.mockWrite(80); // brightness follows by auto-increment
    SprockletWire.mockSend();
    board->loop();
    ASSERT_EQ(OCR1B, 255 - 80);
}

int main(int argc, char **argv)
{
    ::testing::InitGoogleTest(&argc, argv);
    return RUN_ALL_TESTS();
}
