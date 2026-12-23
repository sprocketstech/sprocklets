#pragma once
// WS2812 strip current limiter. Pure C++, no AVR dependencies, so it runs under the desktop tests.
//
// Current model (inferred from WS2812B datasheet typicals, not bench-measured):
//   each colour channel draws WS_MA_PER_CHANNEL mA at value 255, linear in the value;
//   each LED draws WS_MA_IDLE mA even when dark.
// Full white is therefore ~61 mA per RGB LED, matching the spec's ~60 mA figure, and ~81 mA per RGBW
// LED with all four channels on.
#include <stdint.h>

#define WS_MA_PER_CHANNEL 20
#define WS_MA_IDLE 1

// Hard ceiling on the strip budget: the 2 A chain limit minus ~200 mA for the controller and cog
// logic. Host writes above this are treated as this value.
#define WS_POWER_LIMIT_MAX 1800

// This limit turns limiting off, for strips with their own power supply.
#define WS_POWER_LIMIT_OFF 0xffff

// Estimated current (mA) for numLeds LEDs whose channel bytes add up to channelSum. Rounds up.
uint16_t wsEstimate_mA(uint16_t numLeds, uint32_t channelSum);

// Scales the count channel bytes of numLeds LEDs in place so the estimate fits under limit_mA (capped at
// WS_POWER_LIMIT_MAX, unless it is WS_POWER_LIMIT_OFF). All channels are scaled by the same factor, so hues are kept. If the
// frame already fits, nothing changes. If the limit is below the idle draw, every byte is zeroed.
// Returns the estimate for the bytes as they are after the call.
uint16_t wsLimitPower(uint8_t *bytes, uint8_t count, uint8_t numLeds, uint16_t limit_mA);
