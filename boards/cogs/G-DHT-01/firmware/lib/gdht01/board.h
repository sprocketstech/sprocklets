#pragma once
#include <Sprocklet.h>
#include "registers.h"
#include "dht_frame.h"

class GDHT01 : public Sprocklet<GDHT01_REGISTER_SIZE>
{
public:
    GDHT01();
    virtual ~GDHT01();

protected:
    virtual void onBoot();
    virtual void onSetup();
    virtual void onLoop();
    virtual void onRegisterUpdate(uint8_t registerNumber);

    GDHT01_REGISTER_ACCESSORS

    void init();

private:
    void restart();
    void finish(DhtResult result, const DhtReading &reading);

    uint8_t _type;    // sensorType in use
    bool _starting;   // the line is low: the start signal
    uint8_t _failures; // in a row
    uint32_t _since;  // start of the current phase (ms)
    uint32_t _wait;   // time until the next start signal (ms)
};
