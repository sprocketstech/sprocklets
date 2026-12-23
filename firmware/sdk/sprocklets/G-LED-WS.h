
#pragma once

#include <stdint.h>
 
#define DLEDWS_DEVICE_ID 0xde02
#define DLEDWS_DEVICE_VERSION 0x0001


/**********************************************
 * Registers
 */
/* The device ID -- should always be 0xde02 */
#define DLEDWS_DEVICE_ID_REGISTER 0
/* The device version -- should always be 0x0001  */
#define DLEDWS_DEVICE_VERSION_REGISTER 2
/* The device's address */
#define DLEDWS_DEVICE_ADDRESS_REGISTER 4
/* The action to take when the switch is pressed (DLEDWS_SW_ACTION) */
#define DLEDWS_SWITCH_ACTION_REGISTER 5
/* The type of switch attached (DSPROCKLET_SWITCH_TYPE) */
#define DLEDWS_SWITCH_TYPE_REGISTER 6
/* The time to hold the switch's state (in ms) (uint16) */
#define DLEDWS_SWITCH_AGE_REGISTER 7
/* The state of the switch if a toggle switch (uint8) */
#define DLEDWS_SWITCH_TOGGLE_STATE_REGISTER 9
/* The number of clicks if a momentary switch (uint8) */
#define DLEDWS_SWITCH_MOMENTARY_CLICK_COUNT_REGISTER 10
/* The length of the press if a momentary switch (in ms) (uint32) */
#define DLEDWS_SWITCH_MOMENTARY_PRESS_DURATION_REGISTER 11
/* The number of LEDs in the strip (up to 70 with 3 channels, 50 with 4) (uint8) */
#define DLEDWS_NUM_LEDS_REGISTER 15
/* Channels per LED; set it before writing any colour (DLEDWS_LED_TYPE) */
#define DLEDWS_LED_TYPE_REGISTER 16
/* The state of the LEDs (boolean) */
#define DLEDWS_LED_STATE_REGISTER 17
/* Set the brightness of all LEDs (0=off, 255=full bright) (uint8) */
#define DLEDWS_GLOBAL_BRIGHTNESS_REGISTER 18
/* Value for all LEDs of the first channel the strip expects (green on a GRB strip) (uint8) */
#define DLEDWS_GLOBAL_CHANNEL1_REGISTER 19
/* Value for all LEDs of the second channel the strip expects (red on a GRB strip) (uint8) */
#define DLEDWS_GLOBAL_CHANNEL2_REGISTER 20
/* Value for all LEDs of the third channel the strip expects (blue on a GRB strip) (uint8) */
#define DLEDWS_GLOBAL_CHANNEL3_REGISTER 21
/* Value for all LEDs of the fourth channel the strip expects; ignored with 3 channels (uint8) */
#define DLEDWS_GLOBAL_CHANNEL4_REGISTER 22
/* Strip current budget in mA; the cog scales LED values down to stay under it (capped at 1800). 65535 = no limit, only for a strip with its own power supply (uint16) */
#define DLEDWS_POWER_LIMIT_REGISTER 23
/* Estimated strip current in mA for the frame being displayed, after limiting (uint16) */
#define DLEDWS_POWER_ESTIMATE_REGISTER 25
/* Start of the per-LED channel bytes, in the order the strip expects (3 or 4 bytes per LED) (uint8) */
#define DLEDWS_PIXEL_START_REGISTER 40
    


/**********************************************
* Enumerations
*/
enum DLEDWS_SW_ACTION
{
    DLEDWS_ACTION_NONE = 0, 
    DLEDWS_ACTION_TOGGLE_LED = 1, 
    DLEDWS_ACTION_LED_OFF = 2, 
    DLEDWS_ACTION_LED_ON = 3
};    

enum DLEDWS_LED_TYPE
{
    DLEDWS_LED_3_CHANNEL = 0, 
    DLEDWS_LED_4_CHANNEL = 1
};    

