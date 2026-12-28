// SprockletWire: I2C target (slave) for the ATtiny85, using the USI in two-wire mode.
//
// Copyright (c) 2026 Sprockets Technology
// SPDX-License-Identifier: MIT
//
// Section numbers refer to the ATtiny25/45/85 datasheet (Atmel 2586Q), "UM" to the I2C
// specification UM10204.
//
// The USI shifts SDA in on rising SCL edges and counts both edges with a 4-bit counter (15.5.3).
// It can hold SCL low by itself in two cases (table 15-1): after a START, and when the counter
// overflows. The driver has two settings:
//   listening   only the START detector is active, so traffic for other targets costs nothing
//   engaged     a counter overflow also holds SCL and interrupts
// Every step happens while the hardware holds SCL, so late interrupts only stretch the clock,
// and nothing here has to wait for the bus.

#include "SprockletWire.h"

#ifdef __AVR__

#include <avr/interrupt.h>
#include <avr/io.h>

#if !defined(__AVR_ATtiny85__) && !defined(__AVR_ATtiny45__) && !defined(__AVR_ATtiny25__)
#error "SprockletWire needs the USI pins of the ATtiny25/45/85"
#endif

SprockletWireClass SprockletWire;

namespace {

const uint8_t SDA_BIT = PB0;
const uint8_t SCL_BIT = PB2;

// USICR values. All: two-wire mode, shift on the rising SCL edge, count both edges (table 15-2).
const uint8_t MUTED = _BV(USIWM1) | _BV(USICS1); // a START is still held, but doesn't interrupt
const uint8_t LISTENING = MUTED | _BV(USISIE);
const uint8_t ENGAGED = LISTENING | _BV(USIWM0) | _BV(USIOIE);

// Counter start values: the overflow comes at 16 edges.
const uint8_t EDGES_BYTE = 16 - 16; // 8 clocks
const uint8_t EDGES_ACK = 16 - 2;   // 1 clock
const uint8_t EDGES_FALL = 16 - 1;  // the falling edge that completes a START

// What the next counter overflow means.
enum Phase : uint8_t {
    START_DONE,  // SCL fell after a START
    ADDRESS_IN,  // address and R/W bit are in USIDR
    WRITE_ACKED, // our ACK of an address or data byte is over; the controller sends next
    BYTE_IN,     // a data byte is in USIDR
    READ_ACKED,  // our ACK of a read address is over; we send next
    BYTE_OUT     // our data byte is out
};

// SDA is only driven while its DDR bit is set, and then follows USIDR bit 7 (table 15-1).
// PORTB0 stays 1, or it would pull SDA low too.
inline void releaseSda() { DDRB &= ~_BV(SDA_BIT); }

inline void driveSda(uint8_t bits) {
    USIDR = bits; // first, so that no stale bit appears
    DDRB |= _BV(SDA_BIT);
}

} // namespace

struct SprockletWireEngine {
    // The caller makes sure that no USI interrupt can run meanwhile.
    static void deliver() {
        SprockletWireClass &w = SprockletWire;
        uint8_t count = w._stored;
        if (!count) return;
        w._stored = 0; // before the callback, so that nothing can deliver it a second time
        w._next = 0;
        w._unread = count;
        if (w._onReceive) w._onReceive(count);
        w._unread = 0;
    }

    // A START or repeated START, wherever the previous transfer was.
    static inline void started() {
        SprockletWireClass &w = SprockletWire;
        releaseSda();
        deliver(); // USISIF is still set: SCL is held as soon as it falls

        // SCL may still be high (START hold time), and that falling edge must not count as part
        // of the address. Let it overflow the counter by itself instead of waiting for it. The
        // old overflow flag has to go before ENGAGED, or it would pull SCL low at once.
        USISR = _BV(USIOIF) | _BV(USIPF) | EDGES_FALL;
        USICR = ENGAGED;
        w._phase = START_DONE;
        __builtin_avr_delay_cycles(4); // let an edge seen by PINB reach the counter too

        if (PINB & _BV(SCL_BIT)) {
            // SBI clears this one flag and leaves the counter alone (5.4), so it doesn't matter
            // if SCL falls right now.
            asm volatile("sbi %0, %1" : : "I"(_SFR_IO_ADDR(USISR)), "I"(USISIF));
        } else {
            // SCL is low and held; that edge is over.
            w._phase = ADDRESS_IN;
            USISR = _BV(USISIF) | _BV(USIOIF) | _BV(USIPF) | EDGES_BYTE;
        }
    }

    // The bits of the current phase are done and SCL is held low.
    static inline void overflowed() {
        SprockletWireClass &w = SprockletWire;
        uint8_t data = USIDR;
        uint8_t edges = EDGES_BYTE;
        bool engaged = false; // anything unexpected goes back to listening
        bool ack = false;
        releaseSda();

        // After a STOP only noise can clock us; a START would have cleared the flag.
        if (!(USISR & _BV(USIPF))) {
            switch (w._phase) {
            case START_DONE:
                w._phase = ADDRESS_IN;
                engaged = true;
                break;
            case ADDRESS_IN:
                if ((data >> 1) == w._address) {
                    w._phase = (data & 1) ? READ_ACKED : WRITE_ACKED;
                    ack = true;
                }
                break;
            case WRITE_ACKED:
                w._phase = BYTE_IN;
                engaged = true;
                break;
            case BYTE_IN:
                // With a full buffer the byte gets no ACK, and the rest is not listened to.
                if (w._stored < SPROCKLET_WIRE_BUFFER) {
                    w._buffer[w._stored++] = data;
                    w._phase = WRITE_ACKED;
                    ack = true;
                }
                break;
            case READ_ACKED:
                // Any write was delivered at the START, so the buffer is free.
                w._buffer[0] = 0xFF;
                if (w._onRequest) w._onRequest();
                driveSda(w._buffer[0]);
                w._phase = BYTE_OUT;
                engaged = true;
                break;
            default:
                // BYTE_OUT: no need to look at the controller's ACK. With SDA released, any
                // further byte it reads is 0xFF.
                break;
            }
        }
        if (ack) {
            driveSda(0);
            edges = EDGES_ACK;
            engaged = true;
        }

        // SCL often rises as soon as it is let go. Give SDA its 1 us rise time and 250 ns setup time
        // first (UM, standard-mode timing), or a change could even look like a STOP.
        __builtin_avr_delay_cycles(10);
        if (!engaged) USICR = LISTENING;
        USISR = _BV(USIOIF) | edges; // lets SCL go
    }
};

ISR(USI_START_vect) { SprockletWireEngine::started(); }
ISR(USI_OVF_vect) { SprockletWireEngine::overflowed(); }

void SprockletWireClass::begin(uint8_t address) {
    _address = address;
    if (USICR) return; // running already

    // Two-wire mode first: it makes the pins open drain, so SCL is never driven high.
    USICR = MUTED;
    releaseSda();
    PORTB |= _BV(SDA_BIT);
    PORTB |= _BV(SCL_BIT);
    DDRB |= _BV(SCL_BIT); // lets the USI hold SCL
    USISR = _BV(USISIF) | _BV(USIOIF) | _BV(USIPF);
    USICR = LISTENING;
}

uint8_t SprockletWireClass::available() { return _unread; }

uint8_t SprockletWireClass::receive() {
    if (!_unread) return 0;
    _unread--;
    return _buffer[_next++];
}

void SprockletWireClass::send(uint8_t data) {
    if (_phase == READ_ACKED) _buffer[0] = data;
}

void SprockletWireClass::onReceive(void (*callback)(uint8_t count)) { _onReceive = callback; }

void SprockletWireClass::onRequest(void (*callback)()) { _onRequest = callback; }

void SprockletWireClass::poll() {
    uint8_t sreg = SREG;
    cli();
    // The STOP flag is cleared by the next START interrupt, which delivers the write itself.
    bool ended = _stored && (USISR & _BV(USIPF));
    // Only the USI has to wait during the callback: a START is held on the bus until then.
    if (ended) USICR = MUTED;
    SREG = sreg;
    if (ended) {
        SprockletWireEngine::deliver();
        asm volatile("" : : : "memory"); // finish all writes to RAM before the interrupt may run
        USICR = LISTENING;
    }
}

// The counter interrupt is on from a START until the transfer turns out to be for another target or a read
// ends. A write leaves it on, but then there is the STOP flag.
bool SprockletWireClass::busy() { return (USICR & _BV(USIOIE)) && !(USISR & _BV(USIPF)); }

#endif // __AVR__
