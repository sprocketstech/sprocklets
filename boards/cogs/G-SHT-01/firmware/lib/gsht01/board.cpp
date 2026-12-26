#include <SprockletCore.h>

#include "board.h"
#include "sht_sensor.h"

// The sensor needs 1 ms after power-up and up to 8.3 ms to measure. millis() moves in steps of about 2 ms
// here, so the real time can be 2 ms shorter than what is measured.
#define POWER_UP_MS 10
#define MEASURE_MS 12
#define MIN_INTERVAL_S 1

#define MAX_FAILURES 3

GSHT01::GSHT01()
{
}

GSHT01::~GSHT01()
{
}

void GSHT01::onBoot()
{
  init();
}

void GSHT01::onSetup()
{
  shtInit();
  _measuring = false;
  _failures = 0;
  _since = millis();
  _wait = POWER_UP_MS;
}

void GSHT01::onLoop()
{
  uint32_t elapsed = millis() - _since;
  ShtReading reading;

  if (_measuring)
  {
    if (elapsed >= MEASURE_MS)
    {
      uint8_t data[6];
      ShtResult result = shtRead(data);
      if (result == SHT_OK)
      {
        result = shtDecode(data, reading);
      }
      finish(result, reading);
    }
  }
  else if (elapsed >= _wait)
  {
    if (shtMeasure())
    {
      _measuring = true;
      _since = millis();
    }
    else
    {
      finish(SHT_NO_RESPONSE, reading);
    }
  }
}

void GSHT01::finish(ShtResult result, const ShtReading &reading)
{
  _measuring = false;
  _since = millis();

  uint8_t seconds = interval();
  if (seconds < MIN_INTERVAL_S)
  {
    seconds = MIN_INTERVAL_S;
  }

  if (result == SHT_OK)
  {
    _failures = 0;
    // The host reads byte by byte. The count goes last, so it sees that a value changed under it.
    temperature(reading.temperature);
    humidity(reading.humidity);
    status(GSHT01_STATUS_OK);
    readCount(readCount() + 1);
  }
  else
  {
    if (_failures < MAX_FAILURES)
    {
      ++_failures;
    }
    if (_failures == MAX_FAILURES)
    {
      status(result == SHT_NO_RESPONSE ? GSHT01_STATUS_NO_RESPONSE : GSHT01_STATUS_BAD_DATA);
    }
    else
    {
      seconds = MIN_INTERVAL_S; // try again soon
    }
  }
  _wait = seconds * 1000UL;
}

void GSHT01::onRegisterUpdate(uint8_t registerNumber)
{
  // Can run in the I2C interrupt; finish() picks the interval up.
}
