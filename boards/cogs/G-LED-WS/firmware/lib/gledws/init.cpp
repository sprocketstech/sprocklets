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
    ledType(DLEDWS_LED_3_CHANNEL);
    ledState(1);
    globalBrightness(255);
    globalChannel1(0);
    globalChannel2(0);
    globalChannel3(0);
    globalChannel4(0);
    powerLimit(1500);
    powerEstimate(0);
    pixelStart(0);
}

