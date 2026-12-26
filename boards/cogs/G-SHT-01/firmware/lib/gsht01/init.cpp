#include "board.h"
void GSHT01::init()
{
    deviceId(GSHT01_DEVICE_ID);
    deviceVersion(GSHT01_DEVICE_VERSION);
    interval(10);
    status(GSHT01_STATUS_WAITING);
    readCount(0);
    temperature(0);
    humidity(0);
}

