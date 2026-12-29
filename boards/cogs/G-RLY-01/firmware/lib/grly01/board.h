#pragma once
#include <Sprocklet.h>
#include "registers.h"

class GRLY01 : public Sprocklet<GRLY01_REGISTER_SIZE>
{
public:
    GRLY01();
    virtual ~GRLY01();

protected:
    virtual void onBoot();
    virtual void onSetup();
    virtual void onLoop();
    virtual void onRegisterUpdate(uint8_t registerNumber);

    GRLY01_REGISTER_ACCESSORS

    void init();

private:
    struct Relay
    {
        bool wanted;         // on, or waiting for the interlock
        bool on;             // the output conducts
        uint16_t pulse;      // ms until it goes off again; 0 = stays on
        uint32_t pulseStart;
        uint32_t offSince;
    };
    Relay _relays[2];
    uint32_t _lastWrite;
    volatile uint8_t _written; // set in the I2C interrupt: bit 0/1 = relay1/relay2, ANY_WRITE = any register

    void drop(uint8_t i);
    void drive(uint8_t i, bool on);
};
