// G-LED-WS register behaviour, with the strip replaced by a buffer. Spec: hardware/drivers.md.
#include "gtest/gtest.h"
#include <vector>
#include "board.h"
#include <SprockletCore.h>
#include <SprockletWire.h>

static std::vector<uint8_t> frame;
static int frames;

extern "C" void wsSendFrame(const uint8_t *data, uint8_t count, uint8_t zeros)
{
    frame.assign(data, data + count);
    frame.insert(frame.end(), zeros, 0);
    ++frames;
}

class DLEDWS_Test : public ::testing::Test
{
protected:
    void SetUp()
    {
        clearMocks();
        PINB = 1 << PB4; // switch open (pull-up)
        frames = 0;
        ticks = 0;
        board = new DLEDWS();
        board->setup();
        write({0xff, 0x10});
        board->loop();
    }
    void TearDown() { delete board; }

    // A write followed by enough quiet for the frame to go out.
    void write(std::initializer_list<uint8_t> bytes)
    {
        send(bytes);
        wait(5);
    }
    void wait(uint32_t ms) { mockSetCurrentTicks(ticks += ms); }
    void send(std::initializer_list<uint8_t> bytes)
    {
        for (uint8_t b : bytes)
            SprockletWire.mockWrite(b);
        SprockletWire.mockSend();
    }
    uint16_t read16(uint8_t reg)
    {
        write({reg});
        uint16_t hi = SprockletWire.mockRequest();
        return hi << 8 | SprockletWire.mockRequest();
    }
    DLEDWS *board;
    uint32_t ticks;
};

TEST_F(DLEDWS_Test, frameWaitsForTheLastWriteOfABurst)
{
    int before = frames;
    for (uint8_t i = 0; i < 10; ++i)
    {
        send({(uint8_t)(DLEDWS_PIXEL_START_REGISTER + i), 7});
        wait(3);
        board->loop();
    }
    ASSERT_EQ(frames, before);
    wait(2);
    board->loop();
    ASSERT_EQ(frames, before + 1);
    ASSERT_EQ(frame[9], 7);
}

TEST_F(DLEDWS_Test, registerLayoutMatchesSpec)
{
    ASSERT_EQ(DLEDWS_NUM_LEDS_REGISTER, 15);
    ASSERT_EQ(DLEDWS_LED_TYPE_REGISTER, 16);
    ASSERT_EQ(DLEDWS_GLOBAL_CHANNEL1_REGISTER, 19);
    ASSERT_EQ(DLEDWS_GLOBAL_CHANNEL4_REGISTER, 22);
    ASSERT_EQ(DLEDWS_POWER_LIMIT_REGISTER, 23);
    ASSERT_EQ(DLEDWS_PIXEL_START_REGISTER, 40);
}

TEST_F(DLEDWS_Test, startupBlanksTheLongestStrip)
{
    ASSERT_EQ(frame, std::vector<uint8_t>(210, 0));
}

TEST_F(DLEDWS_Test, globalChannelsFillThreeChannelStrip)
{
    write({DLEDWS_NUM_LEDS_REGISTER, 2});
    write({DLEDWS_GLOBAL_CHANNEL1_REGISTER, 10, 20, 30, 40});
    board->loop();
    ASSERT_EQ(frame.size() >= 6, true);
    ASSERT_EQ(std::vector<uint8_t>(frame.begin(), frame.begin() + 6), (std::vector<uint8_t>{10, 20, 30, 10, 20, 30}));
}

TEST_F(DLEDWS_Test, globalChannelsFillFourChannelStripWithBrightness)
{
    write({DLEDWS_NUM_LEDS_REGISTER, 2, DLEDWS_LED_4_CHANNEL});
    write({DLEDWS_GLOBAL_BRIGHTNESS_REGISTER, 127, 100, 200, 0, 50});
    board->loop();
    ASSERT_EQ(std::vector<uint8_t>(frame.begin(), frame.begin() + 8), (std::vector<uint8_t>{50, 100, 0, 25, 50, 100, 0, 25}));
}

TEST_F(DLEDWS_Test, ledCountIsCappedPerType)
{
    write({DLEDWS_NUM_LEDS_REGISTER, 255, DLEDWS_LED_3_CHANNEL});
    board->loop();
    board->loop();
    ASSERT_EQ(frame.size(), 210u);
    write({DLEDWS_LED_TYPE_REGISTER, DLEDWS_LED_4_CHANNEL});
    board->loop(); // blanks the tail of the longer frame
    write({DLEDWS_NUM_LEDS_REGISTER, 255});
    board->loop();
    ASSERT_EQ(frame.size(), 200u);
}

TEST_F(DLEDWS_Test, loweringNumLedsBlanksTheRemovedOnes)
{
    write({DLEDWS_NUM_LEDS_REGISTER, 4});
    write({DLEDWS_GLOBAL_CHANNEL1_REGISTER, 9, 9, 9});
    board->loop();
    board->loop();
    write({DLEDWS_NUM_LEDS_REGISTER, 1});
    board->loop();
    ASSERT_EQ(frame, (std::vector<uint8_t>{9, 9, 9, 0, 0, 0, 0, 0, 0, 0, 0, 0}));
}

TEST_F(DLEDWS_Test, pixelWriteIsSentAsIs)
{
    write({DLEDWS_PIXEL_START_REGISTER, 1, 2, 3, 4});
    board->loop();
    ASSERT_EQ(std::vector<uint8_t>(frame.begin(), frame.begin() + 4), (std::vector<uint8_t>{1, 2, 3, 4}));
}

TEST_F(DLEDWS_Test, powerLimitAndLimitOff)
{
    write({DLEDWS_NUM_LEDS_REGISTER, 50, DLEDWS_LED_4_CHANNEL});
    write({DLEDWS_GLOBAL_CHANNEL1_REGISTER, 255, 255, 255, 255});
    board->loop();
    ASSERT_LE(read16(DLEDWS_POWER_ESTIMATE_REGISTER), 1500);
    ASSERT_LT(frame[0], 255);
    write({DLEDWS_POWER_LIMIT_REGISTER, 0xff, 0xff});
    write({DLEDWS_GLOBAL_CHANNEL1_REGISTER, 255});
    board->loop();
    ASSERT_EQ(frame[0], 255);
    ASSERT_EQ(read16(DLEDWS_POWER_ESTIMATE_REGISTER), 50 * 81);
}

TEST_F(DLEDWS_Test, reservedRegistersDontChangeTheStrip)
{
    write({DLEDWS_GLOBAL_CHANNEL1_REGISTER, 7, 7, 7});
    board->loop();
    std::vector<uint8_t> before = frame;
    write({27, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13});
    board->loop();
    ASSERT_EQ(std::vector<uint8_t>(frame.begin(), frame.begin() + 24), std::vector<uint8_t>(before.begin(), before.begin() + 24));
}

TEST_F(DLEDWS_Test, switchActionTogglesStrip)
{
    write({DLEDWS_GLOBAL_CHANNEL1_REGISTER, 7, 7, 7});
    write({DLEDWS_SWITCH_ACTION_REGISTER, DLEDWS_ACTION_TOGGLE_LED, DSPROCKLET_SWITCH_TOGGLE});
    board->loop();
    ASSERT_EQ(frame[0], 7);
    PINB = 0; // switch closed
    board->loop();
    board->loop();
    ASSERT_EQ(frame[0], 0);
}

int main(int argc, char **argv)
{
    ::testing::InitGoogleTest(&argc, argv);
    return RUN_ALL_TESTS();
}
