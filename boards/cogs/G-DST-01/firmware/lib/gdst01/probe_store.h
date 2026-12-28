#pragma once
#include "one_wire.h"

// The probes' IDs by slot, in EEPROM, so that a probe keeps its number for good.
// A chip erase (flashing the cog) clears them, as the EESAVE fuse is not set.

// Returns whatever is there: check it before use.
OneWireId probeLoad(uint8_t slot);
// Up to 30 ms. If the power fails meanwhile, the checksum in the ID is wrong.
void probeSave(uint8_t slot, const OneWireId &id);
void probeErase(uint8_t slot);
