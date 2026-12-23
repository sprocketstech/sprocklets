
#pragma once

#include <stdint.h>
 
#define GDHT01_DEVICE_ID 0xde05
#define GDHT01_DEVICE_VERSION 0x0001


/**********************************************
 * Registers
 */
/* The device ID -- should always be 0xde05 */
#define GDHT01_DEVICE_ID_REGISTER 0
/* The device version -- should always be 0x0001  */
#define GDHT01_DEVICE_VERSION_REGISTER 2
/* The device's address */
#define GDHT01_DEVICE_ADDRESS_REGISTER 4
/* The sensor that is connected (GDHT01_TYPE) */
#define GDHT01_SENSOR_TYPE_REGISTER 5
/* Seconds between readings (uint8) */
#define GDHT01_INTERVAL_REGISTER 6
/* Result of the last readings; an error is only shown after 3 failures in a row (GDHT01_STATUS) */
#define GDHT01_STATUS_REGISTER 7
/* Goes up with every good reading; wraps from 255 to 0 (uint8) */
#define GDHT01_READ_COUNT_REGISTER 8
/* Last good temperature in 0.1 degrees Celsius (int16) */
#define GDHT01_TEMPERATURE_REGISTER 9
/* Last good relative humidity in 0.1 % (uint16) */
#define GDHT01_HUMIDITY_REGISTER 11
    


/**********************************************
* Enumerations
*/
enum GDHT01_TYPE
{
    GDHT01_TYPE_DHT22 = 0, 
    GDHT01_TYPE_DHT11 = 1
};    

enum GDHT01_STATUS
{
    GDHT01_STATUS_WAITING = 0, 
    GDHT01_STATUS_OK = 1, 
    GDHT01_STATUS_NO_RESPONSE = 2, 
    GDHT01_STATUS_BAD_DATA = 3
};    

