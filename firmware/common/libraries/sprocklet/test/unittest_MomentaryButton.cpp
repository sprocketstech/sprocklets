#include "gtest/gtest.h"
#include <Arduino.h>
#include <SprockletButton.h>

class MomentaryButton_Test : public ::testing::Test
{
protected:
    virtual void SetUp()
    {
        clearMocks();
        button = new SprockletMomentaryButton();
    }

    virtual void TearDown()
    {
        delete button;
    }
    SprockletMomentaryButton *button{nullptr};
};

TEST_F(MomentaryButton_Test, defaultsToOff)
{
    ASSERT_EQ(button->state(), SPROCKLET_BUTTON_STATE_OFF);
}

TEST_F(MomentaryButton_Test, detectsPress)
{
    button->button().fireClick();
    ASSERT_EQ(button->state(), SPROCKLET_BUTTON_STATE_PRESS);
}

TEST_F(MomentaryButton_Test, detectsLongPress)
{
    button->detectLongPress(true);
    button->button().fireLongPressStart();
    mockSetCurrentTicks(501);
    button->button().fireLongPressStop();
    ASSERT_EQ(button->state(), SPROCKLET_BUTTON_STATE_LONG_PRESS);
}

TEST_F(MomentaryButton_Test, doesNotDetectLongPressIfDisabled)
{
    button->detectLongPress(false);
    button->button().fireLongPressStart();
    mockSetCurrentTicks(501);
    button->button().fireLongPressStop();
    ASSERT_EQ(button->state(), SPROCKLET_BUTTON_STATE_PRESS);
}

TEST_F(MomentaryButton_Test, detectsVeryLongPress)
{
    button->detectVeryLongPress(true);
    button->button().fireLongPressStart();
    mockSetCurrentTicks(1001);
    button->button().fireLongPressStop();
    ASSERT_EQ(button->state(), SPROCKLET_BUTTON_STATE_VERY_LONG_PRESS);
}

TEST_F(MomentaryButton_Test, doesNotDetectVeryLongPressIfDisabled)
{
    button->button().fireLongPressStart();
    mockSetCurrentTicks(1001);
    button->button().fireLongPressStop();
    ASSERT_EQ(button->state(), SPROCKLET_BUTTON_STATE_PRESS);
}

TEST_F(MomentaryButton_Test, detectsDoublePress)
{
    button->detectDoublePress(true);
    button->button().fireMultiClick(2);
    ASSERT_EQ(button->state(), SPROCKLET_BUTTON_STATE_DOUBLE_PRESS);
}

TEST_F(MomentaryButton_Test, doesNotDetectDoublePressIfDisabled)
{
    button->detectDoublePress(false);
    button->button().fireMultiClick(2);
    ASSERT_EQ(button->state(), SPROCKLET_BUTTON_STATE_PRESS);
}

TEST_F(MomentaryButton_Test, detectsTriplePress)
{
    button->detectDoublePress(true);
    button->detectTriplePress(true);
    button->button().fireMultiClick(3);
    ASSERT_EQ(button->state(), SPROCKLET_BUTTON_STATE_TRIPLE_PRESS);
}

TEST_F(MomentaryButton_Test, detectsTripleAsDoubleIfTripleDisabled)
{
    button->detectDoublePress(true);
    button->detectTriplePress(false);
    button->button().fireMultiClick(3);
    ASSERT_EQ(button->state(), SPROCKLET_BUTTON_STATE_DOUBLE_PRESS);
}

TEST_F(MomentaryButton_Test, detectsTripleAsSingIfMultiDisabled)
{
    button->detectDoublePress(false);
    button->detectTriplePress(false);
    button->button().fireMultiClick(3);
    ASSERT_EQ(button->state(), SPROCKLET_BUTTON_STATE_PRESS);
}