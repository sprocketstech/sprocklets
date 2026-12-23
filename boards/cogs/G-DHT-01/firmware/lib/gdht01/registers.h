
#pragma once

#include <stdint.h>
#include <sprocklet_defs.h>
 
#define GDHT01_DEVICE_ID 0xde05
#define GDHT01_DEVICE_VERSION 0x0001


/**********************************************
 * Registers defines
 */
/** GDHT01 **/
const uint8_t GDHT01_DEVICE_ID_REGISTER = 0;
const uint8_t GDHT01_DEVICE_VERSION_REGISTER = 2;
const uint8_t GDHT01_DEVICE_ADDRESS_REGISTER = 4; 
const uint8_t GDHT01_SENSOR_TYPE_REGISTER = 5; 
const uint8_t GDHT01_INTERVAL_REGISTER = 6; 
const uint8_t GDHT01_STATUS_REGISTER = 7; 
const uint8_t GDHT01_READ_COUNT_REGISTER = 8; 
const uint8_t GDHT01_TEMPERATURE_REGISTER = 9; 
const uint8_t GDHT01_HUMIDITY_REGISTER = 11;
const uint8_t GDHT01_REGISTER_SIZE = 13;        
    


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
/**********************************************
* Register accessors
*/
#define GDHT01_REGISTER_ACCESSORS \
    uint16_t deviceId() \
    { \
        return getRegister<uint16_t>(GDHT01_DEVICE_ID_REGISTER); \
    } \
    void deviceId(uint16_t val) \
    { \
        setRegister<uint16_t>(GDHT01_DEVICE_ID_REGISTER, val); \
    } \
    uint16_t deviceVersion() \
    { \
        return getRegister<uint16_t>(GDHT01_DEVICE_VERSION_REGISTER); \
    } \
    void deviceVersion(uint16_t val) \
    { \
        setRegister<uint16_t>(GDHT01_DEVICE_VERSION_REGISTER, val); \
    } \
    uint8_t sensorType() \
    { \
        return getRegister<uint8_t>(GDHT01_SENSOR_TYPE_REGISTER); \
    } \
    void sensorType(uint8_t val) \
    { \
        setRegister<uint8_t>(GDHT01_SENSOR_TYPE_REGISTER, val); \
    } \
    uint8_t interval() \
    { \
        return getRegister<uint8_t>(GDHT01_INTERVAL_REGISTER); \
    } \
    void interval(uint8_t val) \
    { \
        setRegister<uint8_t>(GDHT01_INTERVAL_REGISTER, val); \
    } \
    uint8_t status() \
    { \
        return getRegister<uint8_t>(GDHT01_STATUS_REGISTER); \
    } \
    void status(uint8_t val) \
    { \
        setRegister<uint8_t>(GDHT01_STATUS_REGISTER, val); \
    } \
    uint8_t readCount() \
    { \
        return getRegister<uint8_t>(GDHT01_READ_COUNT_REGISTER); \
    } \
    void readCount(uint8_t val) \
    { \
        setRegister<uint8_t>(GDHT01_READ_COUNT_REGISTER, val); \
    } \
    int16_t temperature() \
    { \
        return getRegister<int16_t>(GDHT01_TEMPERATURE_REGISTER); \
    } \
    void temperature(int16_t val) \
    { \
        setRegister<int16_t>(GDHT01_TEMPERATURE_REGISTER, val); \
    } \
    uint16_t humidity() \
    { \
        return getRegister<uint16_t>(GDHT01_HUMIDITY_REGISTER); \
    } \
    void humidity(uint16_t val) \
    { \
        setRegister<uint16_t>(GDHT01_HUMIDITY_REGISTER, val); \
    }
