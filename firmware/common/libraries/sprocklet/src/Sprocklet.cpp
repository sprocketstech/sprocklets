#include <Arduino.h>
#include <Sprocklet.h>
#include <TinyWireS.h>
#include <stdint.h>

#include <avr/io.h>
#include <avr/interrupt.h>

#ifndef TWI_RX_BUFFER_SIZE
#define TWI_RX_BUFFER_SIZE (16)
#endif

/***************************************
 * Pin Definitions
 ***************************************/
#define PGM_OUT PB1

static _Sprocklet *_instance;

void receiveWrapper(uint8_t howMany)
{
    _instance->_onReceive(howMany);
}

void requestWrapper()
{
    _instance->_onRequest();
}

_Sprocklet::_Sprocklet() : _thisAddress(_Sprocklet::DEFAULT_ADDRESS),
                           _currentRegister(0),
                           _setupCalled(false)
{
    _instance = this;
}
void _Sprocklet::setup()
{
    void *registerStart = (void *)getRegisters();
    memset(registerStart, '\0', getRegisterSize());
    // we default to program out low
    pullupOn(PGM_OUT);
    configureAsOutput(PGM_OUT);
    setLow(PGM_OUT);

    // start listening on address 1
    TinyWireS.begin(_thisAddress);
    TinyWireS.onRequest(requestWrapper);
    TinyWireS.onReceive(receiveWrapper);
    onBoot();
}

void _Sprocklet::loop()
{
    // if address is not default (e.g. we are configured with an i2c id),
    // pass to board logic
    if (_thisAddress != DEFAULT_ADDRESS)
    {
        if (!_setupCalled)
        {
            onSetup();
            _setupCalled = true;
        }
        onLoop();
    }
    TinyWireS_stop_check();
    // if address is still 1, awaiting programming...
}

void _Sprocklet::_onReceive(uint8_t howMany)
{
    // Sanity-checks
    if (howMany < 1)
    {
        return;
    }
    if (howMany > TWI_RX_BUFFER_SIZE)
    {
        return;
    }

    // read the first byte which is the register
    _currentRegister = _readWire<uint8_t>();
    --howMany;

    if (!howMany)
    {
        // This write was only to set the buffer position for next read
        return;
    }

    if (_thisAddress == DEFAULT_ADDRESS && _currentRegister == SET_DEVICE_ADDR_REGISTER)
    {
        // when set device address, read our new address off of the
        // wire; then reconfigure the slave to use it and signal downstream
        // so the next cog starts listening
        uint8_t newAddr = _readWire<uint8_t>();
        // reset the wire interface
        TinyWireS.begin(newAddr);
        TinyWireS.onRequest(requestWrapper);
        TinyWireS.onReceive(receiveWrapper);
        // signal downstream
        setHigh(PGM_OUT);
        _thisAddress = newAddr;
    }
    else if (_thisAddress != DEFAULT_ADDRESS)
    {
        while (howMany--)
        {
            uint8_t val = _readWire<uint8_t>();
            setRegister(_currentRegister, val);
            onRegisterUpdate(_currentRegister);
            ++_currentRegister;
            if (_currentRegister >= getRegisterSize())
            {
                _currentRegister = 0;
            }
        }
    }
}

void _Sprocklet::_onRequest()
{
    if (_currentRegister == SET_DEVICE_ADDR_REGISTER)
    {
        _writeWire(_thisAddress);
        return;
    }

    _writeWire(getRegister<uint8_t>(_currentRegister));
    // Increment the reg position on each read, and loop back to zero
    ++_currentRegister;
    if (_currentRegister >= getRegisterSize())
    {
        _currentRegister = 0;
    }
}

template <>
volatile uint8_t _Sprocklet::getRegister<uint8_t>(uint8_t reg)
{
    return getRegisters()[reg];
}

template <>
volatile uint16_t _Sprocklet::getRegister<uint16_t>(uint8_t reg)
{
    return getRegisters()[reg] << 8 |
           getRegisters()[reg + 1];
}

template <>
void _Sprocklet::setRegister<uint8_t>(uint8_t reg, const uint8_t &val)
{
    getRegisters()[reg] = val;
}

template <>
void _Sprocklet::setRegister<uint16_t>(uint8_t reg, const uint16_t &val)
{
    getRegisters()[reg] = val >> 8;
    getRegisters()[reg + 1] = val & 0xff;
}

template <>
void _Sprocklet::setRegister<uint32_t>(uint8_t reg, const uint32_t &val)
{
    getRegisters()[reg] = val >> 24;
    getRegisters()[reg + 1] = val >> 16 & 0xff;
    getRegisters()[reg + 2] = val >> 8 & 0xff;
    getRegisters()[reg + 3] = val & 0xff;
}

template <>
uint8_t _Sprocklet::_readWire()
{
    return TinyWireS.receive();
}

template <>
void _Sprocklet::_writeWire(uint8_t val)
{
    TinyWireS.send(val);
}

void sprocket_delay(unsigned long ms)
{
    tws_delay(ms);
}