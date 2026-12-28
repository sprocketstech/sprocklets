#pragma once
#include "ds_probe.h"

// The 1-Wire line on PB3 with pull-up R1. Every call takes under 20 ms.
void probeInit();
// See OneWire::search.
bool probeSearch(OneWireId &id, uint8_t &fork);
// Starts a measurement in all probes at once.
bool probeConvertAll();
ProbeResult probeRead(const OneWireId &id, int16_t &temperature);
