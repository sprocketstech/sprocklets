#pragma once
#include <stdint.h>
#include <SprockletCore.h>

class _Sprocklet
{
public:
    _Sprocklet();
    virtual ~_Sprocklet() {}
    void setup();
    void loop();

    void _onReceive(uint8_t howMany);
    void _onRequest();

protected:
    virtual void onBoot() = 0;
    virtual void onSetup() = 0;
    virtual void onLoop() = 0;
    virtual void onRegisterUpdate(uint8_t registerNumber) = 0;

    virtual volatile uint8_t *getRegisters() = 0;
    virtual uint8_t getRegisterSize() = 0;

    inline void pullupOn(uint8_t bit) { PORTB |= (1 << bit); }
    inline void pullupOff(uint8_t bit) { PORTB &= ~(1 << bit); }
    inline void configureAsInput(uint8_t bit) { DDRB &= ~(1 << bit); }
    inline void configureAsOutput(uint8_t bit) { DDRB |= (1 << bit); }
    inline void setLow(uint8_t bit) { PORTB &= ~(1 << bit); }
    inline void setHigh(uint8_t bit) { PORTB |= (1 << bit); }

    template <typename T>
    void setRegister(uint8_t reg, const T &val);

    template <typename T>
    volatile T getRegister(uint8_t reg);

private:
    // Outside every register file: Sprocklet<regSize> takes a uint8_t size, so registers are 0x00-0xFE.
    static const uint8_t SET_DEVICE_ADDR_REGISTER = 0xff;
    // Programming address (spec: protocol/i2c.md). Outside the cog range and used by no common breakout,
    // unlike 0x77 (BME280, BMP180, ...). Not 0x00: that is the general call, which
    // cogs with firmware from before 2026-12-23 ACK even when they already have an address.
    static const uint8_t DEFAULT_ADDRESS = 0x0a;

    template <typename T>
    T _readWire();

    template <typename T>
    void _writeWire(T val);

    uint8_t _thisAddress;
    volatile uint8_t _currentRegister;
    bool _setupCalled;
};

template <>
volatile uint8_t _Sprocklet::getRegister<uint8_t>(uint8_t reg);
template <>
volatile uint16_t _Sprocklet::getRegister<uint16_t>(uint8_t reg);
template <>
volatile int16_t _Sprocklet::getRegister<int16_t>(uint8_t reg);
template <>
volatile uint32_t _Sprocklet::getRegister<uint32_t>(uint8_t reg);
template <>
void _Sprocklet::setRegister<uint8_t>(uint8_t reg, const uint8_t &val);
template <>
void _Sprocklet::setRegister<uint16_t>(uint8_t reg, const uint16_t &val);
template <>
void _Sprocklet::setRegister<int16_t>(uint8_t reg, const int16_t &val);
template <>
void _Sprocklet::setRegister<uint32_t>(uint8_t reg, const uint32_t &val);

template <>
uint8_t _Sprocklet::_readWire();
template <>
void _Sprocklet::_writeWire(uint8_t val);


template <uint8_t regSize>
class Sprocklet : public _Sprocklet
{
public:
    Sprocklet() {}
    virtual ~Sprocklet() {}

protected:
    virtual volatile uint8_t *getRegisters() { return _register; }
    virtual uint8_t getRegisterSize() { return regSize; }

private:
    volatile uint8_t _register[regSize];
};

void sprocket_delay(unsigned long);