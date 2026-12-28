#include <SprockletCore.h>

#include "board.h"
#include "probe_line.h"
#include "probe_store.h"

// A measurement takes up to 750 ms (DS18B20 at 12 bits). The ATtiny's clock can be 10 % fast.
#define MEASURE_MS 850
#define POWER_UP_MS 10
#define MIN_INTERVAL_S 2

#define MAX_FAILURES 3
#define FORGET_ALL 255
#define FORGET_GUARD_MS 5000
// More than this can't be on the line sensibly; ends a search that errors keep going.
#define MAX_PASSES 16
// How far from 85 C the last reading may be for a reading of exactly 85 C to be believed (0.01 C)
#define POWER_UP_MARGIN 500

GDST01::GDST01()
{
}

GDST01::~GDST01()
{
}

void GDST01::onBoot()
{
  init();
  for (uint8_t i = 0; i < PROBES; ++i)
  {
    OneWireId id = probeLoad(i);
    if (probeSupported(id) && !oneWireCrc(id.bytes, 8))
    {
      assign(i, id);
    }
  }
}

void GDST01::onSetup()
{
  probeInit();
  memset(_failures, 0, sizeof(_failures));
  _start = millis();
  _wait = POWER_UP_MS;
  begin(WAIT);
}

void GDST01::begin(Step step)
{
  _step = step;
  _since = millis();
}

void GDST01::onLoop()
{
  runForget();
  uint32_t elapsed = millis() - _since;
  switch (_step)
  {
  case WAIT:
    if (elapsed >= _wait)
    {
      _fork = 0;
      _found = 0;
      begin(SEARCH);
    }
    break;
  case SEARCH:
    search();
    break;
  case MEASURE:
    if (elapsed >= MEASURE_MS)
    {
      _slot = 0;
      begin(READ);
    }
    break;
  case READ:
    read();
    break;
  }
}

// Every round looks for new probes, so they can be connected at any time.
void GDST01::search()
{
  if (probeSearch(_last, _fork))
  {
    if (probeSupported(_last))
    {
      add(_last);
    }
    if (_fork && ++_found < MAX_PASSES)
    {
      return;
    }
  }
  probeConvertAll(); // if this fails, so does every reading
  begin(MEASURE);
}

bool GDST01::used(uint8_t slot)
{
  return getRegister<uint8_t>(GDST01_ID_LOW1_REGISTER + 3 + 8 * slot); // the family code is never 0
}

// The registers hold the ID as one 64-bit number, high byte first, with the family code at the low end.
OneWireId GDST01::id(uint8_t slot)
{
  OneWireId id;
  for (uint8_t i = 0; i < 8; ++i)
  {
    id.bytes[i] = getRegister<uint8_t>(GDST01_ID_HIGH1_REGISTER + 7 - i + 8 * slot);
  }
  return id;
}

// A new probe gets the first free slot and keeps it, also over restarts. A slot is only freed by the forget
// register: the cog can't tell a replaced probe from one with a loose wire.
void GDST01::add(const OneWireId &id)
{
  uint8_t slot = PROBES;
  for (uint8_t i = PROBES; i--;)
  {
    if (!used(i))
    {
      slot = i;
      continue;
    }
    OneWireId other = this->id(i);
    if (!memcmp(other.bytes, id.bytes, 8))
    {
      return;
    }
  }
  if (slot < PROBES)
  {
    probeSave(slot, id);
    assign(slot, id);
  }
}

void GDST01::assign(uint8_t slot, const OneWireId &id)
{
  for (uint8_t i = 0; i < 8; ++i)
  {
    setRegister<uint8_t>(GDST01_ID_HIGH1_REGISTER + 7 - i + 8 * slot, id.bytes[i]);
  }
}

void GDST01::clear(uint8_t slot)
{
  // Status first: the host must not take the old temperature for the next probe's.
  setRegister<uint8_t>(GDST01_STATUS1_REGISTER + slot, GDST01_STATUS_EMPTY);
  setRegister<int16_t>(GDST01_TEMPERATURE1_REGISTER + 2 * slot, 0);
  assign(slot, OneWireId());
  _failures[slot] = 0;
}

void GDST01::runForget()
{
  uint8_t which = forget();
  if (!which)
  {
    return;
  }
  // A host that restores all settings after a reset would send an old command again.
  if (millis() - _start >= FORGET_GUARD_MS)
  {
    for (uint8_t i = 0; i < PROBES; ++i)
    {
      if (which == FORGET_ALL || which == i + 1)
      {
        probeErase(i);
        clear(i);
      }
    }
  }
  forget(0);
}

void GDST01::read()
{
  while (_slot < PROBES && !used(_slot))
  {
    ++_slot;
  }
  if (_slot < PROBES)
  {
    int16_t value = 0;
    ProbeResult result = probeRead(id(_slot), value);
    finish(_slot, result, value);
    ++_slot;
    return;
  }

  uint8_t seconds = interval();
  if (seconds < MIN_INTERVAL_S)
  {
    seconds = MIN_INTERVAL_S;
  }
  for (uint8_t i = 0; i < PROBES; ++i)
  {
    if (_failures[i] && _failures[i] < MAX_FAILURES)
    {
      seconds = MIN_INTERVAL_S; // try again soon
    }
  }
  // The interval runs from one measurement to the next.
  _wait = seconds * 1000UL - MEASURE_MS;
  begin(WAIT);
}

void GDST01::finish(uint8_t slot, ProbeResult result, int16_t value)
{
  uint8_t statusRegister = GDST01_STATUS1_REGISTER + slot;
  uint8_t valueRegister = GDST01_TEMPERATURE1_REGISTER + 2 * slot;

  // A probe that lost power, or never had enough, reports 85 C without having measured.
  if (result == PROBE_OK && value == PROBE_POWER_UP)
  {
    int16_t before = getRegister<int16_t>(valueRegister);
    if (before < PROBE_POWER_UP - POWER_UP_MARGIN || before > PROBE_POWER_UP + POWER_UP_MARGIN)
    {
      result = PROBE_BAD_DATA;
    }
  }

  if (result == PROBE_OK)
  {
    _failures[slot] = 0;
    // The host reads byte by byte. The count goes last, so it sees that a value changed under it.
    setRegister<int16_t>(valueRegister, value);
    setRegister<uint8_t>(statusRegister, GDST01_STATUS_OK);
    readCount(readCount() + 1);
    return;
  }
  if (_failures[slot] < MAX_FAILURES)
  {
    ++_failures[slot];
  }
  if (_failures[slot] == MAX_FAILURES)
  {
    setRegister<uint8_t>(statusRegister,
                         result == PROBE_NO_RESPONSE ? GDST01_STATUS_NO_RESPONSE : GDST01_STATUS_BAD_DATA);
  }
}

void GDST01::onRegisterUpdate(uint8_t registerNumber)
{
  // Can run in the I2C interrupt; read() picks the interval up, runForget() the command.
}
