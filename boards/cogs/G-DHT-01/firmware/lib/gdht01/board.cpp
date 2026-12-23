#include <SprockletCore.h>

#include "board.h"
#include "dht_line.h"

// The sensor needs 1 s after power-up, and at least 2 s between readings.
#define POWER_UP_MS 1200
#define MIN_INTERVAL_S 2

// Start signal. DHT22: at least 1 ms. DHT11: 18-30 ms. millis() moves in steps of about 2 ms here, so the
// real time can be 2 ms shorter than what is measured.
#define START_DHT22_MS 4
#define START_DHT11_MS 21

#define MAX_FAILURES 3

GDHT01::GDHT01()
{
}

GDHT01::~GDHT01()
{
}

void GDHT01::onBoot()
{
  init();
}

void GDHT01::onSetup()
{
  dhtLineInit();
  _type = sensorType();
  _starting = false;
  restart();
}

void GDHT01::restart()
{
  _failures = 0;
  _since = millis();
  _wait = POWER_UP_MS;
}

void GDHT01::onLoop()
{
  uint32_t elapsed = millis() - _since;

  if (_starting)
  {
    // Keep the type for the whole reading, even if the host changes it now.
    bool dht11 = _type == GDHT01_TYPE_DHT11;
    if (elapsed >= (dht11 ? START_DHT11_MS : START_DHT22_MS))
    {
      uint8_t data[5];
      DhtReading reading;
      DhtResult result = dhtLineRead(data);
      if (result == DHT_OK)
      {
        result = dhtDecode(data, dht11, reading);
      }
      finish(result, reading);
    }
    return;
  }

  if (sensorType() != _type)
  {
    // The last reading may be from the wrong decoding.
    _type = sensorType();
    status(GDHT01_STATUS_WAITING);
    restart();
    return;
  }

  if (elapsed >= _wait)
  {
    dhtLineLow();
    _starting = true;
    _since = millis();
  }
}

void GDHT01::finish(DhtResult result, const DhtReading &reading)
{
  _starting = false;
  _since = millis();

  uint8_t seconds = interval();
  if (seconds < MIN_INTERVAL_S)
  {
    seconds = MIN_INTERVAL_S;
  }

  if (result == DHT_OK)
  {
    _failures = 0;
    // The host reads byte by byte. The count goes last, so it sees that a value changed under it.
    temperature(reading.temperature);
    humidity(reading.humidity);
    status(GDHT01_STATUS_OK);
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
      status(result == DHT_NO_RESPONSE ? GDHT01_STATUS_NO_RESPONSE : GDHT01_STATUS_BAD_DATA);
    }
    else
    {
      seconds = MIN_INTERVAL_S; // try again soon
    }
  }
  _wait = seconds * 1000UL;
}

void GDHT01::onRegisterUpdate(uint8_t registerNumber)
{
  // Can run in the I2C interrupt; onLoop() picks the settings up.
}
