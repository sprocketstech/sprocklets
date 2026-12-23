
#pragma once

#include <stdint.h>
#include <sprocklet_defs.h>
 
#define GGPIO01_DEVICE_ID 0xde04
#define GGPIO01_DEVICE_VERSION 0x0001


/**********************************************
 * Registers defines
 */
/** GGPIO01 **/
const uint8_t GGPIO01_DEVICE_ID_REGISTER = 0;
const uint8_t GGPIO01_DEVICE_VERSION_REGISTER = 2;
const uint8_t GGPIO01_DEVICE_ADDRESS_REGISTER = 4; 
const uint8_t GGPIO01_IO1_OUTPUT_REGISTER = 5; 
const uint8_t GGPIO01_IO2_OUTPUT_REGISTER = 6; 
const uint8_t GGPIO01_IO1_MODE_REGISTER = 7; 
const uint8_t GGPIO01_IO2_MODE_REGISTER = 8; 
const uint8_t GGPIO01_IO1_STATE_REGISTER = 9; 
const uint8_t GGPIO01_IO2_STATE_REGISTER = 10; 
const uint8_t GGPIO01_IO1_COUNT_REGISTER = 11; 
const uint8_t GGPIO01_IO2_COUNT_REGISTER = 12; 
const uint8_t GGPIO01_IO1_ANALOG_REGISTER = 13; 
const uint8_t GGPIO01_IO2_ANALOG_REGISTER = 15;
const uint8_t GGPIO01_REGISTER_SIZE = 17;        
    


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
/**********************************************
* Register accessors
*/
#define GGPIO01_REGISTER_ACCESSORS \
    uint16_t deviceId() \
    { \
        return getRegister<uint16_t>(GGPIO01_DEVICE_ID_REGISTER); \
    } \
    void deviceId(uint16_t val) \
    { \
        setRegister<uint16_t>(GGPIO01_DEVICE_ID_REGISTER, val); \
    } \
    uint16_t deviceVersion() \
    { \
        return getRegister<uint16_t>(GGPIO01_DEVICE_VERSION_REGISTER); \
    } \
    void deviceVersion(uint16_t val) \
    { \
        setRegister<uint16_t>(GGPIO01_DEVICE_VERSION_REGISTER, val); \
    } \
    uint8_t io1Output() \
    { \
        return getRegister<uint8_t>(GGPIO01_IO1_OUTPUT_REGISTER); \
    } \
    void io1Output(uint8_t val) \
    { \
        setRegister<uint8_t>(GGPIO01_IO1_OUTPUT_REGISTER, val); \
    } \
    uint8_t io2Output() \
    { \
        return getRegister<uint8_t>(GGPIO01_IO2_OUTPUT_REGISTER); \
    } \
    void io2Output(uint8_t val) \
    { \
        setRegister<uint8_t>(GGPIO01_IO2_OUTPUT_REGISTER, val); \
    } \
    uint8_t io1Mode() \
    { \
        return getRegister<uint8_t>(GGPIO01_IO1_MODE_REGISTER); \
    } \
    void io1Mode(uint8_t val) \
    { \
        setRegister<uint8_t>(GGPIO01_IO1_MODE_REGISTER, val); \
    } \
    uint8_t io2Mode() \
    { \
        return getRegister<uint8_t>(GGPIO01_IO2_MODE_REGISTER); \
    } \
    void io2Mode(uint8_t val) \
    { \
        setRegister<uint8_t>(GGPIO01_IO2_MODE_REGISTER, val); \
    } \
    uint8_t io1State() \
    { \
        return getRegister<uint8_t>(GGPIO01_IO1_STATE_REGISTER); \
    } \
    void io1State(uint8_t val) \
    { \
        setRegister<uint8_t>(GGPIO01_IO1_STATE_REGISTER, val); \
    } \
    uint8_t io2State() \
    { \
        return getRegister<uint8_t>(GGPIO01_IO2_STATE_REGISTER); \
    } \
    void io2State(uint8_t val) \
    { \
        setRegister<uint8_t>(GGPIO01_IO2_STATE_REGISTER, val); \
    } \
    uint8_t io1Count() \
    { \
        return getRegister<uint8_t>(GGPIO01_IO1_COUNT_REGISTER); \
    } \
    void io1Count(uint8_t val) \
    { \
        setRegister<uint8_t>(GGPIO01_IO1_COUNT_REGISTER, val); \
    } \
    uint8_t io2Count() \
    { \
        return getRegister<uint8_t>(GGPIO01_IO2_COUNT_REGISTER); \
    } \
    void io2Count(uint8_t val) \
    { \
        setRegister<uint8_t>(GGPIO01_IO2_COUNT_REGISTER, val); \
    } \
    uint16_t io1Analog() \
    { \
        return getRegister<uint16_t>(GGPIO01_IO1_ANALOG_REGISTER); \
    } \
    void io1Analog(uint16_t val) \
    { \
        setRegister<uint16_t>(GGPIO01_IO1_ANALOG_REGISTER, val); \
    } \
    uint16_t io2Analog() \
    { \
        return getRegister<uint16_t>(GGPIO01_IO2_ANALOG_REGISTER); \
    } \
    void io2Analog(uint16_t val) \
    { \
        setRegister<uint16_t>(GGPIO01_IO2_ANALOG_REGISTER, val); \
    }
