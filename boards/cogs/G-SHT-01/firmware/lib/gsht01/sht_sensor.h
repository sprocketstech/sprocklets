#pragma once
#include "sht_bus.h"

// The SHT40, on its own two-wire bus: SDA on PB3, SCL on PB4, pull-ups R1 and R2.
void shtInit();
bool shtMeasure();
ShtResult shtRead(uint8_t (&data)[6]);
