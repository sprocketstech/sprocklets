
#pragma once

#include <stdint.h>
 
#define GGPIO01_DEVICE_ID 0xde04
#define GGPIO01_DEVICE_VERSION 0x0001


/**********************************************
 * Registers
 */
/* The device ID -- should always be 0xde04 */
#define GGPIO01_DEVICE_ID_REGISTER 0
/* The device version -- should always be 0x0001  */
#define GGPIO01_DEVICE_VERSION_REGISTER 2
/* The device's address */
#define GGPIO01_DEVICE_ADDRESS_REGISTER 4
/* IO1 output: 0=low, anything else=high; in PWM mode the duty cycle (0=off, 255=fully on) (uint8) */
#define GGPIO01_IO1_OUTPUT_REGISTER 5
/* IO2 output: 0=low, anything else=high (uint8) */
#define GGPIO01_IO2_OUTPUT_REGISTER 6
/* What IO1 does (GGPIO01_MODE) */
#define GGPIO01_IO1_MODE_REGISTER 7
/* What IO2 does (GGPIO01_MODE) */
#define GGPIO01_IO2_MODE_REGISTER 8
/* Debounced level of IO1 in the digital input modes, otherwise 0 (uint8) */
#define GGPIO01_IO1_STATE_REGISTER 9
/* Debounced level of IO2 in the digital input modes, otherwise 0 (uint8) */
#define GGPIO01_IO2_STATE_REGISTER 10
/* Level changes of io1State since the mode was set; wraps from 255 to 0 (uint8) */
#define GGPIO01_IO1_COUNT_REGISTER 11
/* Level changes of io2State since the mode was set; wraps from 255 to 0 (uint8) */
#define GGPIO01_IO2_COUNT_REGISTER 12
/* IO1 voltage in analog mode, 0-1023 relative to +3V3, otherwise 0 (uint16) */
#define GGPIO01_IO1_ANALOG_REGISTER 13
/* IO2 voltage in analog mode, 0-1023 relative to +3V3, otherwise 0 (uint16) */
#define GGPIO01_IO2_ANALOG_REGISTER 15
    


/**********************************************
* Enumerations
*/
enum GGPIO01_MODE
{
    GGPIO01_MODE_OFF = 0, 
    GGPIO01_MODE_INPUT = 1, 
    GGPIO01_MODE_INPUT_PULLUP = 2, 
    GGPIO01_MODE_OUTPUT = 3, 
    GGPIO01_MODE_ANALOG = 4, 
    GGPIO01_MODE_PWM = 5
};    

