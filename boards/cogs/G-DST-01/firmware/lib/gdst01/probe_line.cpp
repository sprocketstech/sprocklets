// The hardware side of probe_line.h. Desktop tests supply their own.
#ifdef __AVR__
#include <SprockletCore.h>
#include <SprockletWire.h>
#include <util/delay.h>

#include "probe_line.h"

// Each change of the line is one instruction (sbi or cbi), so the I2C interrupt, which also writes DDRB, can't
// come in between.
struct Pb3
{
    static inline __attribute__((always_inline)) void low() { DDRB |= 1 << PB3; }
    static inline __attribute__((always_inline)) void release() { DDRB &= ~(1 << PB3); }
    static inline __attribute__((always_inline)) bool high() { return PINB & (1 << PB3); }
    static inline __attribute__((always_inline)) void lock() { cli(); }
    static inline __attribute__((always_inline)) void unlock() { sei(); }

    template <uint16_t us>
    static inline __attribute__((always_inline)) void pause() { _delay_us(us); }

    // Waits for the end of an I2C transfer with this cog, so that it is only held up at its START, if at all.
    // After about 1 ms the bit is sent anyway: a controller that stopped halfway must not stop the probes.
    static void idle()
    {
        for (uint8_t i = 0; i < 200 && SprockletWire.busy(); ++i)
        {
            _delay_us(5);
        }
    }
};

typedef OneWire<Pb3> Bus;

void probeInit()
{
    Pb3::release();
    PORTB &= ~(1 << PB3); // no internal pull-up, and low as soon as it is an output
}

bool probeSearch(OneWireId &id, uint8_t &fork)
{
    return Bus::search(id, fork);
}

bool probeConvertAll()
{
    if (!Bus::reset())
    {
        return false;
    }
    Bus::write(ONE_WIRE_SKIP);
    Bus::write(PROBE_CONVERT);
    return true;
}

ProbeResult probeRead(const OneWireId &id, int16_t &temperature)
{
    if (!Bus::select(id))
    {
        return PROBE_NO_RESPONSE;
    }
    Bus::write(PROBE_READ);
    uint8_t data[9];
    for (uint8_t i = 0; i < 9; ++i)
    {
        data[i] = Bus::read();
    }
    return probeDecode(id.bytes[0], data, temperature);
}
#endif
