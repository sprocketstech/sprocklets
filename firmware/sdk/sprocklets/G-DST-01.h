
#pragma once

#include <stdint.h>
 
#define GDST01_DEVICE_ID 0xde07
#define GDST01_DEVICE_VERSION 0x0001


/**********************************************
 * Registers
 */
/* The device ID -- should always be 0xde07 */
#define GDST01_DEVICE_ID_REGISTER 0
/* The device version -- should always be 0x0001  */
#define GDST01_DEVICE_VERSION_REGISTER 2
/* The device's address */
#define GDST01_DEVICE_ADDRESS_REGISTER 4
/* Seconds between readings (uint8) */
#define GDST01_INTERVAL_REGISTER 5
/* 1-8 forgets that probe, 255 forgets all; 0 again when done (uint8) */
#define GDST01_FORGET_REGISTER 6
/* Goes up with every good reading of any probe; wraps from 255 to 0 (uint8) */
#define GDST01_READ_COUNT_REGISTER 7
/* Probe 1: result of the last readings; an error is only shown after 3 failures in a row (GDST01_STATUS) */
#define GDST01_STATUS1_REGISTER 8
/* Probe 2: result of the last readings; an error is only shown after 3 failures in a row (GDST01_STATUS) */
#define GDST01_STATUS2_REGISTER 9
/* Probe 3: result of the last readings; an error is only shown after 3 failures in a row (GDST01_STATUS) */
#define GDST01_STATUS3_REGISTER 10
/* Probe 4: result of the last readings; an error is only shown after 3 failures in a row (GDST01_STATUS) */
#define GDST01_STATUS4_REGISTER 11
/* Probe 5: result of the last readings; an error is only shown after 3 failures in a row (GDST01_STATUS) */
#define GDST01_STATUS5_REGISTER 12
/* Probe 6: result of the last readings; an error is only shown after 3 failures in a row (GDST01_STATUS) */
#define GDST01_STATUS6_REGISTER 13
/* Probe 7: result of the last readings; an error is only shown after 3 failures in a row (GDST01_STATUS) */
#define GDST01_STATUS7_REGISTER 14
/* Probe 8: result of the last readings; an error is only shown after 3 failures in a row (GDST01_STATUS) */
#define GDST01_STATUS8_REGISTER 15
/* Probe 1: last good temperature in 0.01 degrees Celsius (int16) */
#define GDST01_TEMPERATURE1_REGISTER 16
/* Probe 2: last good temperature in 0.01 degrees Celsius (int16) */
#define GDST01_TEMPERATURE2_REGISTER 18
/* Probe 3: last good temperature in 0.01 degrees Celsius (int16) */
#define GDST01_TEMPERATURE3_REGISTER 20
/* Probe 4: last good temperature in 0.01 degrees Celsius (int16) */
#define GDST01_TEMPERATURE4_REGISTER 22
/* Probe 5: last good temperature in 0.01 degrees Celsius (int16) */
#define GDST01_TEMPERATURE5_REGISTER 24
/* Probe 6: last good temperature in 0.01 degrees Celsius (int16) */
#define GDST01_TEMPERATURE6_REGISTER 26
/* Probe 7: last good temperature in 0.01 degrees Celsius (int16) */
#define GDST01_TEMPERATURE7_REGISTER 28
/* Probe 8: last good temperature in 0.01 degrees Celsius (int16) */
#define GDST01_TEMPERATURE8_REGISTER 30
/* Probe 1: upper half of the 64-bit ID (checksum and serial number); 0 = no probe (uint32) */
#define GDST01_ID_HIGH1_REGISTER 32
/* Probe 1: lower half of the 64-bit ID (serial number and family code) (uint32) */
#define GDST01_ID_LOW1_REGISTER 36
/* Probe 2: upper half of the 64-bit ID (checksum and serial number); 0 = no probe (uint32) */
#define GDST01_ID_HIGH2_REGISTER 40
/* Probe 2: lower half of the 64-bit ID (serial number and family code) (uint32) */
#define GDST01_ID_LOW2_REGISTER 44
/* Probe 3: upper half of the 64-bit ID (checksum and serial number); 0 = no probe (uint32) */
#define GDST01_ID_HIGH3_REGISTER 48
/* Probe 3: lower half of the 64-bit ID (serial number and family code) (uint32) */
#define GDST01_ID_LOW3_REGISTER 52
/* Probe 4: upper half of the 64-bit ID (checksum and serial number); 0 = no probe (uint32) */
#define GDST01_ID_HIGH4_REGISTER 56
/* Probe 4: lower half of the 64-bit ID (serial number and family code) (uint32) */
#define GDST01_ID_LOW4_REGISTER 60
/* Probe 5: upper half of the 64-bit ID (checksum and serial number); 0 = no probe (uint32) */
#define GDST01_ID_HIGH5_REGISTER 64
/* Probe 5: lower half of the 64-bit ID (serial number and family code) (uint32) */
#define GDST01_ID_LOW5_REGISTER 68
/* Probe 6: upper half of the 64-bit ID (checksum and serial number); 0 = no probe (uint32) */
#define GDST01_ID_HIGH6_REGISTER 72
/* Probe 6: lower half of the 64-bit ID (serial number and family code) (uint32) */
#define GDST01_ID_LOW6_REGISTER 76
/* Probe 7: upper half of the 64-bit ID (checksum and serial number); 0 = no probe (uint32) */
#define GDST01_ID_HIGH7_REGISTER 80
/* Probe 7: lower half of the 64-bit ID (serial number and family code) (uint32) */
#define GDST01_ID_LOW7_REGISTER 84
/* Probe 8: upper half of the 64-bit ID (checksum and serial number); 0 = no probe (uint32) */
#define GDST01_ID_HIGH8_REGISTER 88
/* Probe 8: lower half of the 64-bit ID (serial number and family code) (uint32) */
#define GDST01_ID_LOW8_REGISTER 92
    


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

