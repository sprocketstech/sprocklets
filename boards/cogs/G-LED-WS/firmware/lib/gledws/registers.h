
#pragma once

#include <stdint.h>
#include <sprocklet_defs.h>
 
#define DLEDWS_DEVICE_ID 0xde02
#define DLEDWS_DEVICE_VERSION 0x0001


/**********************************************
 * Registers defines
 */
/** DLEDWS **/
const uint8_t DLEDWS_DEVICE_ID_REGISTER = 0;
const uint8_t DLEDWS_DEVICE_VERSION_REGISTER = 2;
const uint8_t DLEDWS_DEVICE_ADDRESS_REGISTER = 4; 
const uint8_t DLEDWS_SWITCH_ACTION_REGISTER = 5; 
const uint8_t DLEDWS_SWITCH_TYPE_REGISTER = 6; 
const uint8_t DLEDWS_SWITCH_AGE_REGISTER = 7; 
const uint8_t DLEDWS_SWITCH_TOGGLE_STATE_REGISTER = 9; 
const uint8_t DLEDWS_SWITCH_MOMENTARY_CLICK_COUNT_REGISTER = 10; 
const uint8_t DLEDWS_SWITCH_MOMENTARY_PRESS_DURATION_REGISTER = 11; 
const uint8_t DLEDWS_NUM_LEDS_REGISTER = 15; 
const uint8_t DLEDWS_LED_STATE_REGISTER = 16; 
const uint8_t DLEDWS_GLOBAL_BRIGHTNESS_REGISTER = 17; 
const uint8_t DLEDWS_GLOBAL_RED_REGISTER = 18; 
const uint8_t DLEDWS_GLOBAL_GREEN_REGISTER = 19; 
const uint8_t DLEDWS_GLOBAL_BLUE_REGISTER = 20; 
const uint8_t DLEDWS_RGB_START_REGISTER = 21;
const uint8_t DLEDWS_REGISTER_SIZE = 22;        
    


/**********************************************
* Enumerations
*/
enum DSPROCKLET_SWITCH_TYPE
{
    DSPROCKLET_SWITCH_NONE = 0, 
    DSPROCKLET_SWITCH_MOMENTARY = 1, 
    DSPROCKLET_SWITCH_TOGGLE = 2
};    

enum DLEDWS_SW_ACTION
{
    DLEDWS_ACTION_NONE = 0, 
    DLEDWS_ACTION_TOGGLE_LED = 1, 
    DLEDWS_ACTION_LED_OFF = 2, 
    DLEDWS_ACTION_LED_ON = 3
};    
/**********************************************
* Register accessors
*/
#define DLEDWS_REGISTER_ACCESSORS \
    uint16_t deviceId() \
    { \
        return getRegister<uint16_t>(DLEDWS_DEVICE_ID_REGISTER); \
    } \
    void deviceId(uint16_t val) \
    { \
        setRegister<uint16_t>(DLEDWS_DEVICE_ID_REGISTER, val); \
    } \
    uint16_t deviceVersion() \
    { \
        return getRegister<uint16_t>(DLEDWS_DEVICE_VERSION_REGISTER); \
    } \
    void deviceVersion(uint16_t val) \
    { \
        setRegister<uint16_t>(DLEDWS_DEVICE_VERSION_REGISTER, val); \
    } \
    uint8_t switchAction() \
    { \
        return getRegister<uint8_t>(DLEDWS_SWITCH_ACTION_REGISTER); \
    } \
    void switchAction(uint8_t val) \
    { \
        setRegister<uint8_t>(DLEDWS_SWITCH_ACTION_REGISTER, val); \
    } \
    uint8_t switchType() \
    { \
        return getRegister<uint8_t>(DLEDWS_SWITCH_TYPE_REGISTER); \
    } \
    void switchType(uint8_t val) \
    { \
        setRegister<uint8_t>(DLEDWS_SWITCH_TYPE_REGISTER, val); \
    } \
    uint16_t switchAge() \
    { \
        return getRegister<uint16_t>(DLEDWS_SWITCH_AGE_REGISTER); \
    } \
    void switchAge(uint16_t val) \
    { \
        setRegister<uint16_t>(DLEDWS_SWITCH_AGE_REGISTER, val); \
    } \
    uint8_t switchToggleState() \
    { \
        return getRegister<uint8_t>(DLEDWS_SWITCH_TOGGLE_STATE_REGISTER); \
    } \
    void switchToggleState(uint8_t val) \
    { \
        setRegister<uint8_t>(DLEDWS_SWITCH_TOGGLE_STATE_REGISTER, val); \
    } \
    uint8_t switchMomentaryClickCount() \
    { \
        return getRegister<uint8_t>(DLEDWS_SWITCH_MOMENTARY_CLICK_COUNT_REGISTER); \
    } \
    void switchMomentaryClickCount(uint8_t val) \
    { \
        setRegister<uint8_t>(DLEDWS_SWITCH_MOMENTARY_CLICK_COUNT_REGISTER, val); \
    } \
    uint32_t switchMomentaryPressDuration() \
    { \
        return getRegister<uint32_t>(DLEDWS_SWITCH_MOMENTARY_PRESS_DURATION_REGISTER); \
    } \
    void switchMomentaryPressDuration(uint32_t val) \
    { \
        setRegister<uint32_t>(DLEDWS_SWITCH_MOMENTARY_PRESS_DURATION_REGISTER, val); \
    } \
    uint8_t numLeds() \
    { \
        return getRegister<uint8_t>(DLEDWS_NUM_LEDS_REGISTER); \
    } \
    void numLeds(uint8_t val) \
    { \
        setRegister<uint8_t>(DLEDWS_NUM_LEDS_REGISTER, val); \
    } \
    uint8_t ledState() \
    { \
        return getRegister<uint8_t>(DLEDWS_LED_STATE_REGISTER); \
    } \
    void ledState(uint8_t val) \
    { \
        setRegister<uint8_t>(DLEDWS_LED_STATE_REGISTER, val); \
    } \
    uint8_t globalBrightness() \
    { \
        return getRegister<uint8_t>(DLEDWS_GLOBAL_BRIGHTNESS_REGISTER); \
    } \
    void globalBrightness(uint8_t val) \
    { \
        setRegister<uint8_t>(DLEDWS_GLOBAL_BRIGHTNESS_REGISTER, val); \
    } \
    uint8_t globalRed() \
    { \
        return getRegister<uint8_t>(DLEDWS_GLOBAL_RED_REGISTER); \
    } \
    void globalRed(uint8_t val) \
    { \
        setRegister<uint8_t>(DLEDWS_GLOBAL_RED_REGISTER, val); \
    } \
    uint8_t globalGreen() \
    { \
        return getRegister<uint8_t>(DLEDWS_GLOBAL_GREEN_REGISTER); \
    } \
    void globalGreen(uint8_t val) \
    { \
        setRegister<uint8_t>(DLEDWS_GLOBAL_GREEN_REGISTER, val); \
    } \
    uint8_t globalBlue() \
    { \
        return getRegister<uint8_t>(DLEDWS_GLOBAL_BLUE_REGISTER); \
    } \
    void globalBlue(uint8_t val) \
    { \
        setRegister<uint8_t>(DLEDWS_GLOBAL_BLUE_REGISTER, val); \
    } \
    uint8_t RGBStart() \
    { \
        return getRegister<uint8_t>(DLEDWS_RGB_START_REGISTER); \
    } \
    void RGBStart(uint8_t val) \
    { \
        setRegister<uint8_t>(DLEDWS_RGB_START_REGISTER, val); \
    }
