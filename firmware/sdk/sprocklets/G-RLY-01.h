
#pragma once

#include <stdint.h>
 
#define GRLY01_DEVICE_ID 0xde08
#define GRLY01_DEVICE_VERSION 0x0001


/**********************************************
 * Registers
 */
/* The device ID -- should always be 0xde08 */
#define GRLY01_DEVICE_ID_REGISTER 0
/* The device version -- should always be 0x0001  */
#define GRLY01_DEVICE_VERSION_REGISTER 2
/* The device's address */
#define GRLY01_DEVICE_ADDRESS_REGISTER 4
/* 0=the relays are independent; otherwise only one can be on, and the other waits this long after it goes off, in 0.1 s (uint8) */
#define GRLY01_INTERLOCK_REGISTER 5
/* Switch both relays off after this many seconds without a register write; 0=never (uint8) */
#define GRLY01_HOST_TIMEOUT_REGISTER 6
/* Relay 1: 0=off, anything else=on (uint8) */
#define GRLY01_RELAY1_REGISTER 7
/* Relay 2: 0=off, anything else=on (uint8) */
#define GRLY01_RELAY2_REGISTER 8
/* Switch relay 1 on for this long and then off, in 0.1 s; reads 0 again once accepted (uint8) */
#define GRLY01_PULSE1_REGISTER 9
/* Switch relay 2 on for this long and then off, in 0.1 s; reads 0 again once accepted (uint8) */
#define GRLY01_PULSE2_REGISTER 10
/* What output 1 does now: 1=conducting (relay on) (uint8) */
#define GRLY01_STATE1_REGISTER 11
/* What output 2 does now: 1=conducting (relay on) (uint8) */
#define GRLY01_STATE2_REGISTER 12
    


