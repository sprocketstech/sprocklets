
#pragma once

#include <stdint.h>
 
#define GEXAMPLE_DEVICE_ID 0xbeef
#define GEXAMPLE_DEVICE_VERSION 0x0001


/**********************************************
 * Registers
 */
/* The device ID -- should always be 0xbeef */
#define GEXAMPLE_DEVICE_ID_REGISTER 0
/* The device version -- should always be 0x0001  */
#define GEXAMPLE_DEVICE_VERSION_REGISTER 2
/* The device's address */
#define GEXAMPLE_DEVICE_ADDRESS_REGISTER 4
/* Example PB3 pull-up sense (uint8) */
#define GEXAMPLE_TIE_HIGH_REGISTER 5
    


