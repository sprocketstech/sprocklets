#include "gtest/gtest.h"
#include <Arduino.h>
#include <SprockletButton.h>

class NoopButton_Test : public ::testing::Test
{
protected:
    virtual void SetUp()
    {
        clearMocks();
        button = new SprockletNoopButton();
    }

    virtual void TearDown()
    {
        delete button;
    }
    SprockletNoopButton *button{nullptr};
};

TEST_F(NoopButton_Test, defaultsToOff)
{
    ASSERT_EQ(button->state(), SPROCKLET_BUTTON_STATE_OFF);
}

TEST_F(NoopButton_Test, staysOffOnButtonPress)
{
    // simulate a button press
    button->tick(true);
    mockSetCurrentTicks(100);
    button->tick(false);

    ASSERT_EQ(button->state(), SPROCKLET_BUTTON_STATE_OFF);
}
