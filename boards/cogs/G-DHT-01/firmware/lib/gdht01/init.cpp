#include "board.h"
void GDHT01::init()
{
    deviceId(GDHT01_DEVICE_ID);
    deviceVersion(GDHT01_DEVICE_VERSION);
    sensorType(GDHT01_TYPE_DHT22);
    interval(10);
    status(GDHT01_STATUS_WAITING);
    readCount(0);
    temperature(0);
    humidity(0);
}

