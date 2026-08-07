#include "gtest/gtest.h"
#include <Arduino.h>
#include <SprockletButton.h>

class ToggleButton_Test : public ::testing::Test
{
protected:
    virtual void SetUp()
    {
        clearMocks();
        button = new SprockletToggleButton();
    }

    virtual void TearDown()
    {
        delete button;
    }
    SprockletToggleButton *button{nullptr};
};

TEST_F(ToggleButton_Test, defaultsToOff)
{
    ASSERT_EQ(button->state(), SPROCKLET_BUTTON_STATE_OFF);
}

TEST_F(ToggleButton_Test, setsOnWhenToggledOn)
{
    // switch toggle on
    button->tick(true);
    ASSERT_EQ(button->state(), SPROCKLET_BUTTON_STATE_ON);
}

TEST_F(ToggleButton_Test, setsOffWhenToggledOff)
{
    // switch toggle on
    button->tick(true);
    ASSERT_EQ(button->state(), SPROCKLET_BUTTON_STATE_ON);
    // switch it off
    button->tick(false);
    ASSERT_EQ(button->state(), SPROCKLET_BUTTON_STATE_OFF);
}
