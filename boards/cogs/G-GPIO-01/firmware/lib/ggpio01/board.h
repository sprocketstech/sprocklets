#pragma once
#include <Sprocklet.h>
#include "registers.h"

class GGPIO01 : public Sprocklet<GGPIO01_REGISTER_SIZE>
{
public:
    GGPIO01();
    virtual ~GGPIO01();

protected:
    virtual void onBoot();
    virtual void onSetup();
    virtual void onLoop();
    virtual void onRegisterUpdate(uint8_t registerNumber);

    GGPIO01_REGISTER_ACCESSORS

    void init();

private:
    struct Channel
    {
        uint8_t mode;        // mode the pin is set up for
        bool settled;        // the first debounced level has been taken
        bool level;          // last raw level
        uint16_t levelSince; // when the raw level last changed (ms)
        uint16_t sum;        // analog samples since the last result
        uint8_t samples;
    };
    Channel _channels[2];
    uint16_t _lastAnalog;

    void update(uint8_t i);
    void enterMode(uint8_t i, uint8_t mode);
    void readDigital(uint8_t i);
    void sampleAnalog(uint8_t i);
    void publishAnalog(uint8_t i);
};
