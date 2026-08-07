#include "TinyWireS.h"
#include "CircularBuffer.h"

_TinyWireS TinyWireS;

void (*_recvCallback)(uint8_t);
void (*_requestCallback)(void);

CircularBuffer<uint8_t, 64> _buffer;

void _TinyWireS::mockWrite(uint8_t data)
{
    _buffer.put(data);
}

void _TinyWireS::mockSend()
{
    _recvCallback(_buffer.size());
}

void _TinyWireS::begin(uint8_t I2C_SLAVE_ADDR)
{
}

void _TinyWireS::send(uint8_t data)
{
}

uint8_t _TinyWireS::available()
{
    return _buffer.size();
}

uint8_t _TinyWireS::receive()
{
    return _buffer.get();
}

void _TinyWireS::onReceive(void (*cb)(uint8_t))
{
    _recvCallback = cb;
}

void _TinyWireS::onRequest(void (*cb)(void))
{
    _requestCallback = cb;
}

void TinyWireS_stop_check()
{
}