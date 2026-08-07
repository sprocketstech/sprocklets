#pragma once
#include <stdint.h>
class _TinyWireS
{
public:
    void begin(uint8_t I2C_SLAVE_ADDR);
    void send(uint8_t data);
    uint8_t available();
    uint8_t receive();
    void onReceive(void (*)(uint8_t));
    void onRequest(void (*)(void));

    void mockWrite(uint8_t);
    void mockSend();
};

void TinyWireS_stop_check();
// Implement a delay loop that checks for the stop bit (basically direct copy of the stock arduino implementation from wiring.c)
void tws_delay(unsigned long);

extern _TinyWireS TinyWireS;
