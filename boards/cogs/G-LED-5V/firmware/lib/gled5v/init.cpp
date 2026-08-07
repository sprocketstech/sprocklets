#include "board.h"
void DLED5V::init()
{
    deviceId(DLED5V_DEVICE_ID);
    deviceVersion(DLED5V_DEVICE_VERSION);
    ledState(1); 
    ledEffect(DLED5V_EFFECT_STATIC); 
    ledBrightness(255); 
    switchAction(DLED5V_ACTION_NONE); 
    switchType(DSPROCKLET_SWITCH_NONE); 
    switchAge(1000); 
    switchToggleState(0); 
    switchMomentaryClickCount(0); 
    switchMomentaryPressDuration(0); 
}

