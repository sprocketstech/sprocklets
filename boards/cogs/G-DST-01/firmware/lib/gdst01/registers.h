
#pragma once

#include <stdint.h>
#include <sprocklet_defs.h>
 
#define GDST01_DEVICE_ID 0xde07
#define GDST01_DEVICE_VERSION 0x0001


/**********************************************
 * Registers defines
 */
/** GDST01 **/
const uint8_t GDST01_DEVICE_ID_REGISTER = 0;
const uint8_t GDST01_DEVICE_VERSION_REGISTER = 2;
const uint8_t GDST01_DEVICE_ADDRESS_REGISTER = 4; 
const uint8_t GDST01_INTERVAL_REGISTER = 5; 
const uint8_t GDST01_FORGET_REGISTER = 6; 
const uint8_t GDST01_READ_COUNT_REGISTER = 7; 
const uint8_t GDST01_STATUS1_REGISTER = 8; 
const uint8_t GDST01_STATUS2_REGISTER = 9; 
const uint8_t GDST01_STATUS3_REGISTER = 10; 
const uint8_t GDST01_STATUS4_REGISTER = 11; 
const uint8_t GDST01_STATUS5_REGISTER = 12; 
const uint8_t GDST01_STATUS6_REGISTER = 13; 
const uint8_t GDST01_STATUS7_REGISTER = 14; 
const uint8_t GDST01_STATUS8_REGISTER = 15; 
const uint8_t GDST01_TEMPERATURE1_REGISTER = 16; 
const uint8_t GDST01_TEMPERATURE2_REGISTER = 18; 
const uint8_t GDST01_TEMPERATURE3_REGISTER = 20; 
const uint8_t GDST01_TEMPERATURE4_REGISTER = 22; 
const uint8_t GDST01_TEMPERATURE5_REGISTER = 24; 
const uint8_t GDST01_TEMPERATURE6_REGISTER = 26; 
const uint8_t GDST01_TEMPERATURE7_REGISTER = 28; 
const uint8_t GDST01_TEMPERATURE8_REGISTER = 30; 
const uint8_t GDST01_ID_HIGH1_REGISTER = 32; 
const uint8_t GDST01_ID_LOW1_REGISTER = 36; 
const uint8_t GDST01_ID_HIGH2_REGISTER = 40; 
const uint8_t GDST01_ID_LOW2_REGISTER = 44; 
const uint8_t GDST01_ID_HIGH3_REGISTER = 48; 
const uint8_t GDST01_ID_LOW3_REGISTER = 52; 
const uint8_t GDST01_ID_HIGH4_REGISTER = 56; 
const uint8_t GDST01_ID_LOW4_REGISTER = 60; 
const uint8_t GDST01_ID_HIGH5_REGISTER = 64; 
const uint8_t GDST01_ID_LOW5_REGISTER = 68; 
const uint8_t GDST01_ID_HIGH6_REGISTER = 72; 
const uint8_t GDST01_ID_LOW6_REGISTER = 76; 
const uint8_t GDST01_ID_HIGH7_REGISTER = 80; 
const uint8_t GDST01_ID_LOW7_REGISTER = 84; 
const uint8_t GDST01_ID_HIGH8_REGISTER = 88; 
const uint8_t GDST01_ID_LOW8_REGISTER = 92;
const uint8_t GDST01_REGISTER_SIZE = 96;        
    


/**********************************************
* Enumerations
*/
enum GDST01_STATUS
{
    GDST01_STATUS_EMPTY = 0, 
    GDST01_STATUS_OK = 1, 
    GDST01_STATUS_NO_RESPONSE = 2, 
    GDST01_STATUS_BAD_DATA = 3
};    
/**********************************************
* Register accessors
*/
#define GDST01_REGISTER_ACCESSORS \
    uint16_t deviceId() \
    { \
        return getRegister<uint16_t>(GDST01_DEVICE_ID_REGISTER); \
    } \
    void deviceId(uint16_t val) \
    { \
        setRegister<uint16_t>(GDST01_DEVICE_ID_REGISTER, val); \
    } \
    uint16_t deviceVersion() \
    { \
        return getRegister<uint16_t>(GDST01_DEVICE_VERSION_REGISTER); \
    } \
    void deviceVersion(uint16_t val) \
    { \
        setRegister<uint16_t>(GDST01_DEVICE_VERSION_REGISTER, val); \
    } \
    uint8_t interval() \
    { \
        return getRegister<uint8_t>(GDST01_INTERVAL_REGISTER); \
    } \
    void interval(uint8_t val) \
    { \
        setRegister<uint8_t>(GDST01_INTERVAL_REGISTER, val); \
    } \
    uint8_t forget() \
    { \
        return getRegister<uint8_t>(GDST01_FORGET_REGISTER); \
    } \
    void forget(uint8_t val) \
    { \
        setRegister<uint8_t>(GDST01_FORGET_REGISTER, val); \
    } \
    uint8_t readCount() \
    { \
        return getRegister<uint8_t>(GDST01_READ_COUNT_REGISTER); \
    } \
    void readCount(uint8_t val) \
    { \
        setRegister<uint8_t>(GDST01_READ_COUNT_REGISTER, val); \
    } \
    uint8_t status1() \
    { \
        return getRegister<uint8_t>(GDST01_STATUS1_REGISTER); \
    } \
    void status1(uint8_t val) \
    { \
        setRegister<uint8_t>(GDST01_STATUS1_REGISTER, val); \
    } \
    uint8_t status2() \
    { \
        return getRegister<uint8_t>(GDST01_STATUS2_REGISTER); \
    } \
    void status2(uint8_t val) \
    { \
        setRegister<uint8_t>(GDST01_STATUS2_REGISTER, val); \
    } \
    uint8_t status3() \
    { \
        return getRegister<uint8_t>(GDST01_STATUS3_REGISTER); \
    } \
    void status3(uint8_t val) \
    { \
        setRegister<uint8_t>(GDST01_STATUS3_REGISTER, val); \
    } \
    uint8_t status4() \
    { \
        return getRegister<uint8_t>(GDST01_STATUS4_REGISTER); \
    } \
    void status4(uint8_t val) \
    { \
        setRegister<uint8_t>(GDST01_STATUS4_REGISTER, val); \
    } \
    uint8_t status5() \
    { \
        return getRegister<uint8_t>(GDST01_STATUS5_REGISTER); \
    } \
    void status5(uint8_t val) \
    { \
        setRegister<uint8_t>(GDST01_STATUS5_REGISTER, val); \
    } \
    uint8_t status6() \
    { \
        return getRegister<uint8_t>(GDST01_STATUS6_REGISTER); \
    } \
    void status6(uint8_t val) \
    { \
        setRegister<uint8_t>(GDST01_STATUS6_REGISTER, val); \
    } \
    uint8_t status7() \
    { \
        return getRegister<uint8_t>(GDST01_STATUS7_REGISTER); \
    } \
    void status7(uint8_t val) \
    { \
        setRegister<uint8_t>(GDST01_STATUS7_REGISTER, val); \
    } \
    uint8_t status8() \
    { \
        return getRegister<uint8_t>(GDST01_STATUS8_REGISTER); \
    } \
    void status8(uint8_t val) \
    { \
        setRegister<uint8_t>(GDST01_STATUS8_REGISTER, val); \
    } \
    int16_t temperature1() \
    { \
        return getRegister<int16_t>(GDST01_TEMPERATURE1_REGISTER); \
    } \
    void temperature1(int16_t val) \
    { \
        setRegister<int16_t>(GDST01_TEMPERATURE1_REGISTER, val); \
    } \
    int16_t temperature2() \
    { \
        return getRegister<int16_t>(GDST01_TEMPERATURE2_REGISTER); \
    } \
    void temperature2(int16_t val) \
    { \
        setRegister<int16_t>(GDST01_TEMPERATURE2_REGISTER, val); \
    } \
    int16_t temperature3() \
    { \
        return getRegister<int16_t>(GDST01_TEMPERATURE3_REGISTER); \
    } \
    void temperature3(int16_t val) \
    { \
        setRegister<int16_t>(GDST01_TEMPERATURE3_REGISTER, val); \
    } \
    int16_t temperature4() \
    { \
        return getRegister<int16_t>(GDST01_TEMPERATURE4_REGISTER); \
    } \
    void temperature4(int16_t val) \
    { \
        setRegister<int16_t>(GDST01_TEMPERATURE4_REGISTER, val); \
    } \
    int16_t temperature5() \
    { \
        return getRegister<int16_t>(GDST01_TEMPERATURE5_REGISTER); \
    } \
    void temperature5(int16_t val) \
    { \
        setRegister<int16_t>(GDST01_TEMPERATURE5_REGISTER, val); \
    } \
    int16_t temperature6() \
    { \
        return getRegister<int16_t>(GDST01_TEMPERATURE6_REGISTER); \
    } \
    void temperature6(int16_t val) \
    { \
        setRegister<int16_t>(GDST01_TEMPERATURE6_REGISTER, val); \
    } \
    int16_t temperature7() \
    { \
        return getRegister<int16_t>(GDST01_TEMPERATURE7_REGISTER); \
    } \
    void temperature7(int16_t val) \
    { \
        setRegister<int16_t>(GDST01_TEMPERATURE7_REGISTER, val); \
    } \
    int16_t temperature8() \
    { \
        return getRegister<int16_t>(GDST01_TEMPERATURE8_REGISTER); \
    } \
    void temperature8(int16_t val) \
    { \
        setRegister<int16_t>(GDST01_TEMPERATURE8_REGISTER, val); \
    } \
    uint32_t idHigh1() \
    { \
        return getRegister<uint32_t>(GDST01_ID_HIGH1_REGISTER); \
    } \
    void idHigh1(uint32_t val) \
    { \
        setRegister<uint32_t>(GDST01_ID_HIGH1_REGISTER, val); \
    } \
    uint32_t idLow1() \
    { \
        return getRegister<uint32_t>(GDST01_ID_LOW1_REGISTER); \
    } \
    void idLow1(uint32_t val) \
    { \
        setRegister<uint32_t>(GDST01_ID_LOW1_REGISTER, val); \
    } \
    uint32_t idHigh2() \
    { \
        return getRegister<uint32_t>(GDST01_ID_HIGH2_REGISTER); \
    } \
    void idHigh2(uint32_t val) \
    { \
        setRegister<uint32_t>(GDST01_ID_HIGH2_REGISTER, val); \
    } \
    uint32_t idLow2() \
    { \
        return getRegister<uint32_t>(GDST01_ID_LOW2_REGISTER); \
    } \
    void idLow2(uint32_t val) \
    { \
        setRegister<uint32_t>(GDST01_ID_LOW2_REGISTER, val); \
    } \
    uint32_t idHigh3() \
    { \
        return getRegister<uint32_t>(GDST01_ID_HIGH3_REGISTER); \
    } \
    void idHigh3(uint32_t val) \
    { \
        setRegister<uint32_t>(GDST01_ID_HIGH3_REGISTER, val); \
    } \
    uint32_t idLow3() \
    { \
        return getRegister<uint32_t>(GDST01_ID_LOW3_REGISTER); \
    } \
    void idLow3(uint32_t val) \
    { \
        setRegister<uint32_t>(GDST01_ID_LOW3_REGISTER, val); \
    } \
    uint32_t idHigh4() \
    { \
        return getRegister<uint32_t>(GDST01_ID_HIGH4_REGISTER); \
    } \
    void idHigh4(uint32_t val) \
    { \
        setRegister<uint32_t>(GDST01_ID_HIGH4_REGISTER, val); \
    } \
    uint32_t idLow4() \
    { \
        return getRegister<uint32_t>(GDST01_ID_LOW4_REGISTER); \
    } \
    void idLow4(uint32_t val) \
    { \
        setRegister<uint32_t>(GDST01_ID_LOW4_REGISTER, val); \
    } \
    uint32_t idHigh5() \
    { \
        return getRegister<uint32_t>(GDST01_ID_HIGH5_REGISTER); \
    } \
    void idHigh5(uint32_t val) \
    { \
        setRegister<uint32_t>(GDST01_ID_HIGH5_REGISTER, val); \
    } \
    uint32_t idLow5() \
    { \
        return getRegister<uint32_t>(GDST01_ID_LOW5_REGISTER); \
    } \
    void idLow5(uint32_t val) \
    { \
        setRegister<uint32_t>(GDST01_ID_LOW5_REGISTER, val); \
    } \
    uint32_t idHigh6() \
    { \
        return getRegister<uint32_t>(GDST01_ID_HIGH6_REGISTER); \
    } \
    void idHigh6(uint32_t val) \
    { \
        setRegister<uint32_t>(GDST01_ID_HIGH6_REGISTER, val); \
    } \
    uint32_t idLow6() \
    { \
        return getRegister<uint32_t>(GDST01_ID_LOW6_REGISTER); \
    } \
    void idLow6(uint32_t val) \
    { \
        setRegister<uint32_t>(GDST01_ID_LOW6_REGISTER, val); \
    } \
    uint32_t idHigh7() \
    { \
        return getRegister<uint32_t>(GDST01_ID_HIGH7_REGISTER); \
    } \
    void idHigh7(uint32_t val) \
    { \
        setRegister<uint32_t>(GDST01_ID_HIGH7_REGISTER, val); \
    } \
    uint32_t idLow7() \
    { \
        return getRegister<uint32_t>(GDST01_ID_LOW7_REGISTER); \
    } \
    void idLow7(uint32_t val) \
    { \
        setRegister<uint32_t>(GDST01_ID_LOW7_REGISTER, val); \
    } \
    uint32_t idHigh8() \
    { \
        return getRegister<uint32_t>(GDST01_ID_HIGH8_REGISTER); \
    } \
    void idHigh8(uint32_t val) \
    { \
        setRegister<uint32_t>(GDST01_ID_HIGH8_REGISTER, val); \
    } \
    uint32_t idLow8() \
    { \
        return getRegister<uint32_t>(GDST01_ID_LOW8_REGISTER); \
    } \
    void idLow8(uint32_t val) \
    { \
        setRegister<uint32_t>(GDST01_ID_LOW8_REGISTER, val); \
    }
