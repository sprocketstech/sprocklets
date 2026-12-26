#pragma once
#include <Sprocklet.h>
#include "registers.h"
#include "sht_bus.h"

class GSHT01 : public Sprocklet<GSHT01_REGISTER_SIZE>
{
public:
    GSHT01();
    virtual ~GSHT01();

protected:
    virtual void onBoot();
    virtual void onSetup();
    virtual void onLoop();
    virtual void onRegisterUpdate(uint8_t registerNumber);

    GSHT01_REGISTER_ACCESSORS

    void init();

private:
    void finish(ShtResult result, const ShtReading &reading);

    bool _measuring;
    uint8_t _failures; // in a row
    uint32_t _since;   // start of the current phase (ms)
    uint32_t _wait;    // time until the next measurement (ms)
};
