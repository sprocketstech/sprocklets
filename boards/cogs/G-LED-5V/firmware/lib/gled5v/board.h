#pragma once
#include <Sprocklet.h>
#include <SprockletSwitch.h>
#include "registers.h"

class DLED5V : public Sprocklet<DLED5V_REGISTER_SIZE>
{
public:
    DLED5V();
    virtual ~DLED5V();

protected:
    virtual void onBoot();
    virtual void onSetup();
    virtual void onLoop();
    virtual void onRegisterUpdate(uint8_t registerNumber);
    
    DLED5V_REGISTER_ACCESSORS

    void init();
private:
    SprockletSwitch _switch;
    bool _lastSwitchState;
    void configureLed();
    void processSwitch(bool currentState);
};