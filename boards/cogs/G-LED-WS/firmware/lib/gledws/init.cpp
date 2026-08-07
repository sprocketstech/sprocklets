#include "board.h"
void DLEDWS::init()
{
    deviceId(DLEDWS_DEVICE_ID);
    deviceVersion(DLEDWS_DEVICE_VERSION);
    switchAction(DLEDWS_ACTION_NONE);
    switchType(DSPROCKLET_SWITCH_NONE);
    switchAge(1000);
    switchToggleState(0);
    switchMomentaryClickCount(0);
    switchMomentaryPressDuration(0);
    numLeds(8);
    ledState(1);
    globalBrightness(255);
    globalRed(0);
    globalGreen(0);
    globalBlue(0);
    RGBStart(0);
}

