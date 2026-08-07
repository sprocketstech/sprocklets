
#pragma once

#include <stdint.h>
#include <sprocklet_defs.h>
 
#define DLED5V_DEVICE_ID 0xdead
#define DLED5V_DEVICE_VERSION 0x0001


/**********************************************
 * Registers defines
 */
/** DLED5V **/
const uint8_t DLED5V_DEVICE_ID_REGISTER = 0;
const uint8_t DLED5V_DEVICE_VERSION_REGISTER = 2;
const uint8_t DLED5V_DEVICE_ADDRESS_REGISTER = 4; 
const uint8_t DLED5V_LED_STATE_REGISTER = 5; 
const uint8_t DLED5V_LED_EFFECT_REGISTER = 6; 
const uint8_t DLED5V_LED_BRIGHTNESS_REGISTER = 7; 
const uint8_t DLED5V_SWITCH_ACTION_REGISTER = 8; 
const uint8_t DLED5V_SWITCH_TYPE_REGISTER = 9; 
const uint8_t DLED5V_SWITCH_AGE_REGISTER = 10; 
const uint8_t DLED5V_SWITCH_TOGGLE_STATE_REGISTER = 12; 
const uint8_t DLED5V_SWITCH_MOMENTARY_CLICK_COUNT_REGISTER = 13; 
const uint8_t DLED5V_SWITCH_MOMENTARY_PRESS_DURATION_REGISTER = 14;
const uint8_t DLED5V_REGISTER_SIZE = 18;        
    


/**********************************************
* Enumerations
*/
enum DSPROCKLET_SWITCH_TYPE
{
    DSPROCKLET_SWITCH_NONE = 0, 
    DSPROCKLET_SWITCH_MOMENTARY = 1, 
    DSPROCKLET_SWITCH_TOGGLE = 2
};    

enum DLED5V_EFFECTS
{
    DLED5V_EFFECT_STATIC = 0, 
    DLED5V_EFFECT_SLOW_BLINK = 1, 
    DLED5V_EFFECT_FAST_BLINK = 2, 
    DLED5V_EFFECT_BREATHE = 3, 
    DLED5V_EFFECT_CANDLE = 4, 
    DLED5V_EFFECT_SPARKLE = 5
};    

enum DLED5V_SW_ACTION
{
    DLED5V_ACTION_NONE = 0, 
    DLED5V_ACTION_TOGGLE_LED = 1, 
    DLED5V_ACTION_LED_OFF = 2, 
    DLED5V_ACTION_LED_ON = 3
};    
/**********************************************
* Register accessors
*/
#define DLED5V_REGISTER_ACCESSORS \
    uint16_t deviceId() \
    { \
        return getRegister<uint16_t>(DLED5V_DEVICE_ID_REGISTER); \
    } \
    void deviceId(uint16_t val) \
    { \
        setRegister<uint16_t>(DLED5V_DEVICE_ID_REGISTER, val); \
    } \
    uint16_t deviceVersion() \
    { \
        return getRegister<uint16_t>(DLED5V_DEVICE_VERSION_REGISTER); \
    } \
    void deviceVersion(uint16_t val) \
    { \
        setRegister<uint16_t>(DLED5V_DEVICE_VERSION_REGISTER, val); \
    } \
    uint8_t ledState() \
    { \
        return getRegister<uint8_t>(DLED5V_LED_STATE_REGISTER); \
    } \
    void ledState(uint8_t val) \
    { \
        setRegister<uint8_t>(DLED5V_LED_STATE_REGISTER, val); \
    } \
    uint8_t ledEffect() \
    { \
        return getRegister<uint8_t>(DLED5V_LED_EFFECT_REGISTER); \
    } \
    void ledEffect(uint8_t val) \
    { \
        setRegister<uint8_t>(DLED5V_LED_EFFECT_REGISTER, val); \
    } \
    uint8_t ledBrightness() \
    { \
        return getRegister<uint8_t>(DLED5V_LED_BRIGHTNESS_REGISTER); \
    } \
    void ledBrightness(uint8_t val) \
    { \
        setRegister<uint8_t>(DLED5V_LED_BRIGHTNESS_REGISTER, val); \
    } \
    uint8_t switchAction() \
    { \
        return getRegister<uint8_t>(DLED5V_SWITCH_ACTION_REGISTER); \
    } \
    void switchAction(uint8_t val) \
    { \
        setRegister<uint8_t>(DLED5V_SWITCH_ACTION_REGISTER, val); \
    } \
    uint8_t switchType() \
    { \
        return getRegister<uint8_t>(DLED5V_SWITCH_TYPE_REGISTER); \
    } \
    void switchType(uint8_t val) \
    { \
        setRegister<uint8_t>(DLED5V_SWITCH_TYPE_REGISTER, val); \
    } \
    uint16_t switchAge() \
    { \
        return getRegister<uint16_t>(DLED5V_SWITCH_AGE_REGISTER); \
    } \
    void switchAge(uint16_t val) \
    { \
        setRegister<uint16_t>(DLED5V_SWITCH_AGE_REGISTER, val); \
    } \
    uint8_t switchToggleState() \
    { \
        return getRegister<uint8_t>(DLED5V_SWITCH_TOGGLE_STATE_REGISTER); \
    } \
    void switchToggleState(uint8_t val) \
    { \
        setRegister<uint8_t>(DLED5V_SWITCH_TOGGLE_STATE_REGISTER, val); \
    } \
    uint8_t switchMomentaryClickCount() \
    { \
        return getRegister<uint8_t>(DLED5V_SWITCH_MOMENTARY_CLICK_COUNT_REGISTER); \
    } \
    void switchMomentaryClickCount(uint8_t val) \
    { \
        setRegister<uint8_t>(DLED5V_SWITCH_MOMENTARY_CLICK_COUNT_REGISTER, val); \
    } \
    uint32_t switchMomentaryPressDuration() \
    { \
        return getRegister<uint32_t>(DLED5V_SWITCH_MOMENTARY_PRESS_DURATION_REGISTER); \
    } \
    void switchMomentaryPressDuration(uint32_t val) \
    { \
        setRegister<uint32_t>(DLED5V_SWITCH_MOMENTARY_PRESS_DURATION_REGISTER, val); \
    }
