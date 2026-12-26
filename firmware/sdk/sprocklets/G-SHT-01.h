
#pragma once

#include <stdint.h>
 
#define GSHT01_DEVICE_ID 0xde06
#define GSHT01_DEVICE_VERSION 0x0001


/**********************************************
 * Registers
 */
/* The device ID -- should always be 0xde06 */
#define GSHT01_DEVICE_ID_REGISTER 0
/* The device version -- should always be 0x0001  */
#define GSHT01_DEVICE_VERSION_REGISTER 2
/* The device's address */
#define GSHT01_DEVICE_ADDRESS_REGISTER 4
/* Seconds between readings (uint8) */
#define GSHT01_INTERVAL_REGISTER 5
/* Result of the last readings; an error is only shown after 3 failures in a row (GSHT01_STATUS) */
#define GSHT01_STATUS_REGISTER 6
/* Goes up with every good reading; wraps from 255 to 0 (uint8) */
#define GSHT01_READ_COUNT_REGISTER 7
/* Last good temperature in 0.01 degrees Celsius (int16) */
#define GSHT01_TEMPERATURE_REGISTER 8
/* Last good relative humidity in 0.01 % (uint16) */
#define GSHT01_HUMIDITY_REGISTER 10
    


/**********************************************
* Enumerations
*/
enum GSHT01_STATUS
{
    GSHT01_STATUS_WAITING = 0, 
    GSHT01_STATUS_OK = 1, 
    GSHT01_STATUS_NO_RESPONSE = 2, 
    GSHT01_STATUS_BAD_DATA = 3
};    

