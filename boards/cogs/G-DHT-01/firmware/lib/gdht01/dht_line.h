#pragma once
#include "dht_frame.h"

// The data line, on PB3. Open drain: it is driven low or left to the pull-up R1.
void dhtLineInit();
void dhtLineLow();
// Lets the line go and reads the answer. Interrupts are off for up to 5.5 ms.
DhtResult dhtLineRead(uint8_t (&data)[5]);
