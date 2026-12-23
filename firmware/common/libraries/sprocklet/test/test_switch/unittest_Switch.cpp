// SprockletSwitch behaviour: debounce, clicks, long press, age-off, toggle.
#include "gtest/gtest.h"
#include <SprockletCore.h>
#include <SprockletSwitch.h>

class Switch_Test : public ::testing::Test
{
protected:
    void SetUp()
    {
        clearMocks();
        now = 5000;
        regs.setRegisterStart(bytes);
        regs.switchAge(1000);
        sw.setup(bytes);
    }

    // Hold the input at level for ms, ticking every millisecond.
    void hold(bool level, uint32_t ms)
    {
        while (ms--)
        {
            mockSetCurrentTicks(++now);
            sw.tick(level);
        }
    }
    void click()
    {
        hold(true, 100);
        hold(false, 100);
    }

    uint32_t now;
    volatile uint8_t bytes[9] = {0};
    SwitchRegisters regs;
    SprockletSwitch sw;
};

TEST_F(Switch_Test, noneIgnoresInput)
{
    hold(true, 2000);
    hold(false, 600);
    ASSERT_FALSE(sw.state());
    ASSERT_EQ(regs.switchMomentaryPressDuration(), 0u);
}

TEST_F(Switch_Test, toggleFollowsInput)
{
    regs.switchType(2);
    hold(true, 1);
    ASSERT_TRUE(sw.state());
    hold(false, 1);
    ASSERT_FALSE(sw.state());
}

TEST_F(Switch_Test, singleClickFlipsStateAndCounts)
{
    regs.switchType(1);
    click();
    ASSERT_FALSE(sw.state()); // still waiting for a second click
    hold(false, 400);
    ASSERT_TRUE(sw.state());
    ASSERT_EQ(regs.switchMomentaryClickCount(), 1);
    click();
    hold(false, 400);
    ASSERT_FALSE(sw.state());
}

TEST_F(Switch_Test, multipleClicksAreCountedWithoutFlipping)
{
    regs.switchType(1);
    click();
    click();
    click();
    hold(false, 400);
    ASSERT_FALSE(sw.state());
    ASSERT_EQ(regs.switchMomentaryClickCount(), 3);
}

TEST_F(Switch_Test, bouncesAreNotClicks)
{
    regs.switchType(1);
    for (int i = 0; i < 4; ++i) // contact bounce on press
    {
        hold(true, 3);
        hold(false, 3);
    }
    hold(true, 100);
    for (int i = 0; i < 4; ++i) // and on release
    {
        hold(false, 3);
        hold(true, 3);
    }
    hold(false, 500);
    ASSERT_EQ(regs.switchMomentaryClickCount(), 1);
    ASSERT_TRUE(sw.state());
}

TEST_F(Switch_Test, glitchIsIgnored)
{
    regs.switchType(1);
    hold(true, 10);
    hold(false, 600);
    ASSERT_FALSE(sw.state());
    ASSERT_EQ(regs.switchMomentaryClickCount(), 0);
}

TEST_F(Switch_Test, longPressReportsDurationWithoutFlipping)
{
    regs.switchType(1);
    hold(true, 2000);
    hold(false, 100);
    ASSERT_NEAR(regs.switchMomentaryPressDuration(), 2050, 5); // includes the release debounce
    ASSERT_EQ(regs.switchMomentaryClickCount(), 0);
    ASSERT_FALSE(sw.state());
}

TEST_F(Switch_Test, eventsAgeOffButStateStays)
{
    regs.switchType(1);
    click();
    hold(false, 400);
    ASSERT_EQ(regs.switchMomentaryClickCount(), 1);
    hold(false, 1100);
    ASSERT_EQ(regs.switchMomentaryClickCount(), 0);
    ASSERT_TRUE(sw.state());
}

int main(int argc, char **argv)
{
    ::testing::InitGoogleTest(&argc, argv);
    return RUN_ALL_TESTS();
}
