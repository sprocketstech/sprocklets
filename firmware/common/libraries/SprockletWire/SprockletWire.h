// SprockletWire: I2C target (slave) for the ATtiny85, using the USI in two-wire mode.
// SDA = PB0, SCL = PB2, both open drain with external pull-ups.
//
// Copyright (c) 2026 Sprockets Technology
// SPDX-License-Identifier: MIT

#ifndef SPROCKLET_WIRE_H
#define SPROCKLET_WIRE_H

#include <stdint.h>

// Longest write that is kept: a register number and 15 data bytes.
#define SPROCKLET_WIRE_BUFFER 16

class SprockletWireClass {
public:
    // Starts listening at a 7-bit address. Later calls only change the address, from the next
    // START on, so they are also safe inside a callback.
    void begin(uint8_t address);

    // Inside onReceive: bytes not read yet, and the next one (0 if there is none).
    // Outside it there is never anything to read.
    uint8_t available();
    uint8_t receive();

    // Inside onRequest: the byte to return. The last call counts; without one, 0xFF is returned.
    // Does nothing elsewhere.
    void send(uint8_t data);

    // Both callbacks can run in interrupt context with SCL held low. Keep them short, and don't
    // enable interrupts in them.
    void onReceive(void (*callback)(uint8_t count));
    void onRequest(void (*callback)());

    // Call often from loop(): hands over a write that ended with a STOP.
    void poll();

    // True while a transfer with this cog runs. Work that has to turn interrupts off can wait for it to
    // end. Only looks: a START can come right after.
    bool busy();

private:
    friend struct SprockletWireEngine; // the interrupt side, in SprockletWire.cpp

    void (*_onReceive)(uint8_t);
    void (*_onRequest)();
    uint8_t _address;
    uint8_t _phase;
    uint8_t _stored; // bytes of a write that wait for delivery
    uint8_t _unread; // bytes the running onReceive has not taken yet
    uint8_t _next;   // buffer index of the next one of those
    uint8_t _buffer[SPROCKLET_WIRE_BUFFER]; // during a read, the first byte holds the reply
};

extern SprockletWireClass SprockletWire;

#endif
