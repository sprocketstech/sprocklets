
#pragma once

#include <stdint.h>
#include <sprocklet_defs.h>
 
#define GRLY01_DEVICE_ID 0xde08
#define GRLY01_DEVICE_VERSION 0x0001


/**********************************************
 * Registers defines
 */
/** GRLY01 **/
const uint8_t GRLY01_DEVICE_ID_REGISTER = 0;
const uint8_t GRLY01_DEVICE_VERSION_REGISTER = 2;
const uint8_t GRLY01_DEVICE_ADDRESS_REGISTER = 4; 
const uint8_t GRLY01_INTERLOCK_REGISTER = 5; 
const uint8_t GRLY01_HOST_TIMEOUT_REGISTER = 6; 
const uint8_t GRLY01_RELAY1_REGISTER = 7; 
const uint8_t GRLY01_RELAY2_REGISTER = 8; 
const uint8_t GRLY01_PULSE1_REGISTER = 9; 
const uint8_t GRLY01_PULSE2_REGISTER = 10; 
const uint8_t GRLY01_STATE1_REGISTER = 11; 
const uint8_t GRLY01_STATE2_REGISTER = 12;
const uint8_t GRLY01_REGISTER_SIZE = 13;        
    


/**********************************************
* Enumerations
*//**********************************************
* Register accessors
*/
#define GRLY01_REGISTER_ACCESSORS \
    uint16_t deviceId() \
    { \
        return getRegister<uint16_t>(GRLY01_DEVICE_ID_REGISTER); \
    } \
    void deviceId(uint16_t val) \
    { \
        setRegister<uint16_t>(GRLY01_DEVICE_ID_REGISTER, val); \
    } \
    uint16_t deviceVersion() \
    { \
        return getRegister<uint16_t>(GRLY01_DEVICE_VERSION_REGISTER); \
    } \
    void deviceVersion(uint16_t val) \
    { \
        setRegister<uint16_t>(GRLY01_DEVICE_VERSION_REGISTER, val); \
    } \
    uint8_t interlock() \
    { \
        return getRegister<uint8_t>(GRLY01_INTERLOCK_REGISTER); \
    } \
    void interlock(uint8_t val) \
    { \
        setRegister<uint8_t>(GRLY01_INTERLOCK_REGISTER, val); \
    } \
    uint8_t hostTimeout() \
    { \
        return getRegister<uint8_t>(GRLY01_HOST_TIMEOUT_REGISTER); \
    } \
    void hostTimeout(uint8_t val) \
    { \
        setRegister<uint8_t>(GRLY01_HOST_TIMEOUT_REGISTER, val); \
    } \
    uint8_t relay1() \
    { \
        return getRegister<uint8_t>(GRLY01_RELAY1_REGISTER); \
    } \
    void relay1(uint8_t val) \
    { \
        setRegister<uint8_t>(GRLY01_RELAY1_REGISTER, val); \
    } \
    uint8_t relay2() \
    { \
        return getRegister<uint8_t>(GRLY01_RELAY2_REGISTER); \
    } \
    void relay2(uint8_t val) \
    { \
        setRegister<uint8_t>(GRLY01_RELAY2_REGISTER, val); \
    } \
    uint8_t pulse1() \
    { \
        return getRegister<uint8_t>(GRLY01_PULSE1_REGISTER); \
    } \
    void pulse1(uint8_t val) \
    { \
        setRegister<uint8_t>(GRLY01_PULSE1_REGISTER, val); \
    } \
    uint8_t pulse2() \
    { \
        return getRegister<uint8_t>(GRLY01_PULSE2_REGISTER); \
    } \
    void pulse2(uint8_t val) \
    { \
        setRegister<uint8_t>(GRLY01_PULSE2_REGISTER, val); \
    } \
    uint8_t state1() \
    { \
        return getRegister<uint8_t>(GRLY01_STATE1_REGISTER); \
    } \
    void state1(uint8_t val) \
    { \
        setRegister<uint8_t>(GRLY01_STATE1_REGISTER, val); \
    } \
    uint8_t state2() \
    { \
        return getRegister<uint8_t>(GRLY01_STATE2_REGISTER); \
    } \
    void state2(uint8_t val) \
    { \
        setRegister<uint8_t>(GRLY01_STATE2_REGISTER, val); \
    }
