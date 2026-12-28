#pragma once
#include "one_wire.h"

// DS18B20 temperature probes and their relatives, and what their data means.

enum ProbeResult : uint8_t
{
    PROBE_OK,
    PROBE_NO_RESPONSE,
    PROBE_BAD_DATA
};

// Family codes. The DS1825 (0x3B) is left out: the MAX31850 thermocouple chip has the same code but
// other data.
static const uint8_t PROBE_DS18S20 = 0x10;
static const uint8_t PROBE_DS1822 = 0x22;
static const uint8_t PROBE_DS18B20 = 0x28;

static const uint8_t PROBE_CONVERT = 0x44;
static const uint8_t PROBE_READ = 0xBE;

// What a probe reports after power-up, before its first measurement: 85 C, here in 0.01 C.
static const int16_t PROBE_POWER_UP = 8500;

bool probeSupported(const OneWireId &id);

// Checks the 9 bytes and converts them to 0.01 C.
ProbeResult probeDecode(uint8_t family, const uint8_t (&data)[9], int16_t &temperature);
