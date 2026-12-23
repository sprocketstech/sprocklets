#pragma once
#include <stdint.h>

// Records what the runtime asked of the watchdog; nothing ever times out.
#define WDTO_1S 6

extern int mockWdtTimeout; // -1 = off
extern int mockWdtResets;

inline void wdt_enable(uint8_t timeout) { mockWdtTimeout = timeout; }
inline void wdt_disable() { mockWdtTimeout = -1; }
inline void wdt_reset() { ++mockWdtResets; }
