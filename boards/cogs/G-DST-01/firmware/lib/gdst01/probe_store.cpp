// The hardware side of probe_store.h. Desktop tests supply their own.
#ifdef __AVR__
#include <avr/eeprom.h>

#include "probe_store.h"

static uint8_t *address(uint8_t slot)
{
    return (uint8_t *)(uint16_t)(8 + 8 * slot);
}

OneWireId probeLoad(uint8_t slot)
{
    OneWireId id;
    eeprom_read_block(id.bytes, address(slot), 8);
    return id;
}

void probeSave(uint8_t slot, const OneWireId &id)
{
    eeprom_update_block(id.bytes, address(slot), 8);
}

void probeErase(uint8_t slot)
{
    eeprom_update_byte(address(slot), 0xFF); // no family has this code
}
#endif
