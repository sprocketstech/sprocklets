#pragma once
#include <Sprocklet.h>
#include <SprockletSwitch.h>
#include "registers.h"

#define MAX_LEDS_3CH 70
#define MAX_LEDS_4CH 50
#define PIXEL_BYTES (3 * MAX_LEDS_3CH) // also holds 50 x 4

class DLEDWS : public Sprocklet<DLEDWS_PIXEL_START_REGISTER + PIXEL_BYTES>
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
    uint8_t channels();
    uint8_t ledCount();
    uint16_t readPowerLimit();
    SprockletSwitch _switch;
    bool _lastSwitchState;
    void processSwitch(bool currentState);

    bool _pixelsDirty;
    bool _globalDirty;
    uint8_t _lastWrite; // low byte of millis() at the last register write
    uint8_t _bytesSent; // length of the last frame
};
