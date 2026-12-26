#pragma once
#include <stdint.h>

// Bit-banged I2C to one SHT4x, and what its bytes mean (Sensirion SHT4x data sheet V7.3).
// The sensor never stretches the clock, and an interrupt only makes a clock phase longer, so interrupts
// stay on throughout.

enum ShtResult : uint8_t
{
    SHT_OK,
    SHT_NO_RESPONSE,
    SHT_BAD_DATA
};

struct ShtReading
{
    int16_t temperature; // 0.01 degrees C
    uint16_t humidity;   // 0.01 %
};

static const uint8_t SHT_ADDRESS = 0x44;
static const uint8_t SHT_MEASURE = 0xFD; // both values, highest precision: 8.3 ms at most

// Checks both checksums. Humidity is limited to 0-100 %, as the data sheet asks.
ShtResult shtDecode(const uint8_t (&data)[6], ShtReading &reading);

// Pins provides `static` sda(bool), scl(bool) (true = let go, false = pull low), `bool sda()` and `bool
// scl()` (the levels), and pause(), half a clock period.
template <class Pins>
class ShtBus
{
public:
    // Starts a measurement. False: the sensor doesn't answer, or a line is stuck low.
    static bool measure()
    {
        bool ok = start() && send(SHT_ADDRESS << 1) && send(SHT_MEASURE);
        stop();
        return ok;
    }

    // Reads the result. A sensor that is still measuring doesn't acknowledge its address.
    static ShtResult read(uint8_t (&data)[6])
    {
        bool ok = start() && send(SHT_ADDRESS << 1 | 1);
        if (ok)
        {
            for (uint8_t i = 0; i < 6; ++i)
            {
                data[i] = receive(i < 5);
            }
        }
        stop();
        return ok ? SHT_OK : SHT_NO_RESPONSE;
    }

private:
    static bool start()
    {
        Pins::sda(true);
        Pins::scl(true);
        Pins::pause();
        // A reset of the cog in the middle of a transfer leaves the sensor holding SDA: clock it free.
        for (uint8_t i = 0; i < 9 && !Pins::sda(); ++i)
        {
            clock();
            Pins::scl(true);
            Pins::pause();
        }
        if (!Pins::sda() || !Pins::scl())
        {
            return false;
        }
        Pins::sda(false);
        Pins::pause();
        Pins::scl(false);
        return true;
    }

    static void stop()
    {
        Pins::scl(false);
        Pins::sda(false);
        Pins::pause();
        Pins::scl(true);
        Pins::pause();
        Pins::sda(true);
        Pins::pause();
    }

    // One clock pulse. Returns SDA while the clock is high; ends with the clock low.
    static bool clock()
    {
        Pins::scl(false);
        Pins::pause();
        Pins::scl(true);
        Pins::pause();
        bool level = Pins::sda();
        Pins::scl(false);
        return level;
    }

    static bool send(uint8_t value)
    {
        for (uint8_t i = 0; i < 8; ++i)
        {
            Pins::sda(value & 0x80);
            clock();
            value <<= 1;
        }
        Pins::sda(true);
        return !clock();
    }

    static uint8_t receive(bool acknowledge)
    {
        uint8_t value = 0;
        Pins::sda(true);
        for (uint8_t i = 0; i < 8; ++i)
        {
            value = value << 1 | (clock() ? 1 : 0);
        }
        Pins::sda(!acknowledge);
        clock();
        Pins::sda(true);
        return value;
    }
};
