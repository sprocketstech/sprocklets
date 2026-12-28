#pragma once
#include <stdint.h>

// 1-Wire master for several devices on one line. Timing from the DS18B20 data sheet (figures 11 and 12), with
// room for the ATtiny's clock being 10 % off.
//
// Interrupts are off only inside a bit: about 70 us for a written 0, 12 us for any other. The line may stay high
// between bits for as long as we like, so before each one idle() lets a running I2C transfer finish.
//
// Line provides `static`
//   low(), release()    pull the line low, or leave it to its pull-up
//   bool high()         the level
//   lock(), unlock()    interrupts off and on
//   idle()              wait until this is a good moment to turn interrupts off
//   pause<us>()         wait at least this long

struct OneWireId
{
    uint8_t bytes[8]; // as sent: family code, 6 bytes of serial number, checksum
};

// CRC-8 of the 1-Wire devices. 0 when the last byte is the right checksum of the others.
uint8_t oneWireCrc(const uint8_t *data, uint8_t count);

static const uint8_t ONE_WIRE_SEARCH = 0xF0;
static const uint8_t ONE_WIRE_MATCH = 0x55;
static const uint8_t ONE_WIRE_SKIP = 0xCC;

template <class Line>
class OneWire
{
public:
    // Resets all devices. False: nobody answers, or the line is stuck low.
    static bool reset()
    {
        Line::release();
        Line::template pause<10>();
        if (!Line::high())
        {
            return false;
        }
        Line::idle();
        Line::low();
        Line::template pause<540>(); // at least 480
        Line::release();
        // The line goes high for 15-60 us, then the devices pull it low for 60-240 us. An interrupt is shorter
        // than that, so they can stay on. The devices need 480 us in all.
        bool seenHigh = false, present = false;
        for (uint8_t i = 0; i < 110; ++i)
        {
            if (Line::high())
            {
                seenHigh = true;
            }
            else if (seenHigh)
            {
                present = true;
            }
            Line::template pause<5>();
        }
        return present && Line::high();
    }

    static void write(uint8_t value)
    {
        for (uint8_t i = 0; i < 8; ++i)
        {
            bit(value & 1);
            value >>= 1;
        }
    }

    static uint8_t read()
    {
        uint8_t value = 0;
        for (uint8_t i = 0; i < 8; ++i)
        {
            value >>= 1;
            if (bit(true))
            {
                value |= 0x80;
            }
        }
        return value;
    }

    // Resets, then addresses one device.
    static bool select(const OneWireId &id)
    {
        if (!reset())
        {
            return false;
        }
        write(ONE_WIRE_MATCH);
        for (uint8_t i = 0; i < 8; ++i)
        {
            write(id.bytes[i]);
        }
        return true;
    }

    // Finds the next device. Start with fork = 0 and any id, and pass both on unchanged. Returns false on an
    // error; otherwise id is a device, and it was the last one if fork is 0 again.
    static bool search(OneWireId &id, uint8_t &fork)
    {
        uint8_t last = fork; // position (from 1) where the previous pass took the 0 for the last time
        fork = 0;
        if (!reset())
        {
            return false;
        }
        write(ONE_WIRE_SEARCH);
        for (uint8_t position = 1; position <= 64; ++position)
        {
            uint8_t &byte = id.bytes[(position - 1) >> 3];
            uint8_t mask = 1 << ((position - 1) & 7);
            bool one = bit(true);
            bool zero = bit(true); // the complement
            if (one && zero)
            {
                fork = 0;
                return false; // nobody is left
            }
            if (!one && !zero)
            {
                // Devices with a 0 and with a 1: the same way as before up to the last fork, then the 1.
                one = position == last || (position < last && (byte & mask));
                if (!one)
                {
                    fork = position;
                }
            }
            if (one)
            {
                byte |= mask;
            }
            else
            {
                byte &= ~mask;
            }
            bit(one);
        }
        if (oneWireCrc(id.bytes, 8) || !id.bytes[0])
        {
            fork = 0;
            return false;
        }
        return true;
    }

private:
    // One time slot. Writing a 1 and reading are the same thing: a short pulse, then look at the line.
    static bool bit(bool value)
    {
        bool level = false;
        Line::idle();
        Line::lock();
        Line::low();
        if (value)
        {
            Line::template pause<2>();
            Line::release();
            Line::template pause<9>(); // data is valid until 15 us after the falling edge
            level = Line::high();
            Line::unlock();
            Line::template pause<60>();
        }
        else
        {
            Line::template pause<68>(); // 60-120
            Line::release();
            Line::unlock();
            Line::template pause<10>();
        }
        return level;
    }
};
