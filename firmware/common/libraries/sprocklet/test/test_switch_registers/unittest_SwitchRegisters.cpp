// Switch register block layout and byte order (big-endian). Spec: sprocklets_spec/protocol/i2c.md.
#include "gtest/gtest.h"
#include <SprockletCore.h>
#include <SprockletSwitch.h>

TEST(SwitchRegisters_Test, ageRoundTrips)
{
    volatile uint8_t regs[9] = {0};
    SwitchRegisters r;
    r.setRegisterStart(regs);
    r.switchAge(1000); // 0x03e8
    ASSERT_EQ(regs[1], 0x03);
    ASSERT_EQ(regs[2], 0xe8);
    ASSERT_EQ(r.switchAge(), 1000);
}

TEST(SwitchRegisters_Test, pressDurationRoundTrips)
{
    volatile uint8_t regs[9] = {0};
    SwitchRegisters r;
    r.setRegisterStart(regs);
    r.switchMomentaryPressDuration(0x01020304);
    ASSERT_EQ(regs[5], 1);
    ASSERT_EQ(regs[8], 4);
    ASSERT_EQ(r.switchMomentaryPressDuration(), 0x01020304u);
}

int main(int argc, char **argv)
{
    ::testing::InitGoogleTest(&argc, argv);
    return RUN_ALL_TESTS();
}
