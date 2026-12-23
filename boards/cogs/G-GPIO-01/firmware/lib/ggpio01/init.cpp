#include "board.h"
void GGPIO01::init()
{
    deviceId(GGPIO01_DEVICE_ID);
    deviceVersion(GGPIO01_DEVICE_VERSION);
    io1Output(0);
    io2Output(0);
    io1Mode(GGPIO01_MODE_OFF);
    io2Mode(GGPIO01_MODE_OFF);
    io1State(0);
    io2State(0);
    io1Count(0);
    io2Count(0);
    io1Analog(0);
    io2Analog(0);
}

