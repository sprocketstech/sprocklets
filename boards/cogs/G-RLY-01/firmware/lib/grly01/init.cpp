#include "board.h"
void GRLY01::init()
{
    deviceId(GRLY01_DEVICE_ID);
    deviceVersion(GRLY01_DEVICE_VERSION);
    interlock(0);
    hostTimeout(0);
    relay1(0);
    relay2(0);
    pulse1(0);
    pulse2(0);
    state1(0);
    state2(0);
}

