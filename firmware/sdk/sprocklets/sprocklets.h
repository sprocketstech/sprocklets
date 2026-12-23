#pragma once

#define SPROCKET_UNADDRESSED 129
#define SPROCKLET_BUS_BUFFER_SIZE 16

// Register that sets (write, unaddressed cog only) and reads back a cog's I2C address.
// Outside every register file (registers are 0x00-0xFE). Spec: protocol/i2c.md.
#define SPROCKLET_SET_ADDRESS_REGISTER 0xFF
