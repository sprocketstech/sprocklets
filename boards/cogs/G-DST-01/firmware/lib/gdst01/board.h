#pragma once
#include <Sprocklet.h>
#include "registers.h"
#include "ds_probe.h"

class GDST01 : public Sprocklet<GDST01_REGISTER_SIZE>
{
public:
    static const uint8_t PROBES = 8;

    GDST01();
    virtual ~GDST01();

protected:
    virtual void onBoot();
    virtual void onSetup();
    virtual void onLoop();
    virtual void onRegisterUpdate(uint8_t registerNumber);

    GDST01_REGISTER_ACCESSORS

    void init();

private:
    enum Step : uint8_t
    {
        WAIT,
        SEARCH,  // one probe per loop
        MEASURE, // the probes are working
        READ     // one probe per loop
    };

    void begin(Step step);
    void search();
    void add(const OneWireId &id);
    void assign(uint8_t slot, const OneWireId &id);
    void clear(uint8_t slot);
    void runForget();
    void read();
    void finish(uint8_t slot, ProbeResult result, int16_t value);

    bool used(uint8_t slot);
    OneWireId id(uint8_t slot);

    Step _step;
    uint8_t _slot;             // next one to read
    uint8_t _fork;             // state of the search
    uint8_t _found;            // search passes in this round
    OneWireId _last;           // last probe found
    uint8_t _failures[PROBES]; // in a row
    uint32_t _start;           // when the cog got its address (ms)
    uint32_t _since;           // start of the current step (ms)
    uint32_t _wait;            // time until the next round (ms)
};
