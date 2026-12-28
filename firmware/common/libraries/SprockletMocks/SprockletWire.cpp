#include "SprockletWire.h"
#include "CircularBuffer.h"

SprockletWireClass SprockletWire;

void (*_recvCallback)(uint8_t);
void (*_requestCallback)(void);

CircularBuffer<uint8_t, 64> _buffer;
static uint8_t _lastSent;
static uint8_t _address;

void SprockletWireClass::mockWrite(uint8_t data)
{
    _buffer.put(data);
}

void SprockletWireClass::mockSend()
{
    _recvCallback(_buffer.size());
}

uint8_t SprockletWireClass::mockRequest()
{
    _requestCallback();
    return _lastSent;
}

uint8_t SprockletWireClass::mockAddress()
{
    return _address;
}

uint8_t SprockletWireClass::mockPending()
{
    return _buffer.size();
}

void SprockletWireClass::begin(uint8_t address)
{
    _address = address;
}

void SprockletWireClass::send(uint8_t data)
{
    _lastSent = data;
}

uint8_t SprockletWireClass::available()
{
    return _buffer.size();
}

uint8_t SprockletWireClass::receive()
{
    return _buffer.get();
}

void SprockletWireClass::onReceive(void (*cb)(uint8_t))
{
    _recvCallback = cb;
}

void SprockletWireClass::onRequest(void (*cb)(void))
{
    _requestCallback = cb;
}

// No-op: mockSend() delivers a write at once.
void SprockletWireClass::poll()
{
}

// A mocked transfer is over at once.
bool SprockletWireClass::busy()
{
    return false;
}
