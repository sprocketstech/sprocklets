#pragma once
#include <stdint.h>
// Stands in for the real SprockletWire in desktop tests: the test plays the controller.
class SprockletWireClass
{
public:
    void begin(uint8_t address);
    void send(uint8_t data);
    uint8_t available();
    uint8_t receive();
    void onReceive(void (*)(uint8_t));
    void onRequest(void (*)(void));
    void poll();
    bool busy();

    void mockWrite(uint8_t);
    void mockSend();
    uint8_t mockRequest();   // master reads one byte: runs onRequest, returns what was sent
    uint8_t mockAddress();   // last address passed to begin()
    uint8_t mockPending();   // bytes still unread in the receive buffer
};

extern SprockletWireClass SprockletWire;
