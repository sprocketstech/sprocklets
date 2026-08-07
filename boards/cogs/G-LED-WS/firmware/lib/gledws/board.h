#pragma once
#include <Sprocklet.h>
#include <SprockletSwitch.h>
#include "registers.h"

#define MAX_LEDS 70

class DLEDWS : public Sprocklet<DLEDWS_RGB_START_REGISTER + (3 * MAX_LEDS)>
{
public:
    DLEDWS();
    virtual ~DLEDWS();

protected:
    virtual void onBoot();
    virtual void onSetup();
    virtual void onLoop();
    virtual void onRegisterUpdate(uint8_t registerNumber);
    
    DLEDWS_REGISTER_ACCESSORS

    void init();
private:
    void showPixels();
    void setGlobals();
    SprockletSwitch _switch;
    bool _lastSwitchState;
    void processSwitch(bool currentState);

    bool _pixelsDirty;
    bool _globalDirty;
};