#include <SprockletCore.h>
#include <Sprocklet.h>
#include <SprockletWire.h>
#include <stdint.h>

#include <avr/io.h>
#include <avr/interrupt.h>
#include <avr/wdt.h>

/***************************************
 * Pin Definitions
 ***************************************/
#define PGM_OUT PB1

static _Sprocklet *_instance;

#ifdef __AVR__
// After a watchdog reset the watchdog stays on at its shortest timeout (15 ms), which would reset the
// cog again before setup() is done. Turn it off before anything else runs.
void _watchdogOff(void) __attribute__((naked, used, section(".init3")));
void _watchdogOff(void)
{
    MCUSR = 0;
    wdt_disable();
}
#endif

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
    // Frozen firmware can keep answering I2C reads from the interrupt, so the controller wouldn't notice it.
    // The watchdog turns a freeze into a reset, which the controller does recover from.
    wdt_enable(WDTO_1S);

    void *registerStart = (void *)getRegisters();
    memset(registerStart, '\0', getRegisterSize());
    // Hold the next cog in reset. Set the level before the direction, so the pin never pulses high.
    setLow(PGM_OUT);
    configureAsOutput(PGM_OUT);

    onBoot();

    // Listen on the programming address. Last, with the callbacks already in place: the controller polls
    // this address, so a write can arrive as soon as we answer.
    SprockletWire.onRequest(requestWrapper);
    SprockletWire.onReceive(receiveWrapper);
    SprockletWire.begin(_thisAddress);
}

void _Sprocklet::loop()
{
    wdt_reset();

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
    SprockletWire.poll();
    // if address is still the default, awaiting programming...
}

void _Sprocklet::_onReceive(uint8_t howMany)
{
    if (howMany < 1)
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
        --howMany;
        // reset the wire interface
        SprockletWire.begin(newAddr);
        SprockletWire.onRequest(requestWrapper);
        SprockletWire.onReceive(receiveWrapper);
        // signal downstream
        setHigh(PGM_OUT);
        _thisAddress = newAddr;
    }
    else if (_thisAddress != DEFAULT_ADDRESS && _currentRegister < getRegisterSize())
    {
        // Writes starting at or past the end of the register file (including the address
        // register when addressed) are ignored; the bytes are drained below.
        while (howMany)
        {
            --howMany;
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

    // Discard anything not consumed, so it can't be read as the next transaction's register byte.
    while (howMany--)
    {
        _readWire<uint8_t>();
    }
}

void _Sprocklet::_onRequest()
{
    if (_currentRegister == SET_DEVICE_ADDR_REGISTER)
    {
        // Pointer stays on the address register.
        _writeWire(_thisAddress);
        return;
    }

    if (_currentRegister >= getRegisterSize())
    {
        // Past the end of the register file: read as 0x00, pointer stays.
        _writeWire<uint8_t>(0);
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
volatile int16_t _Sprocklet::getRegister<int16_t>(uint8_t reg)
{
    return (int16_t)getRegister<uint16_t>(reg);
}

template <>
volatile uint32_t _Sprocklet::getRegister<uint32_t>(uint8_t reg)
{
    return (uint32_t)getRegisters()[reg] << 24 |
           (uint32_t)getRegisters()[reg + 1] << 16 |
           (uint32_t)getRegisters()[reg + 2] << 8 |
           getRegisters()[reg + 3];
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
void _Sprocklet::setRegister<int16_t>(uint8_t reg, const int16_t &val)
{
    setRegister<uint16_t>(reg, (uint16_t)val);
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
    return SprockletWire.receive();
}

template <>
void _Sprocklet::_writeWire(uint8_t val)
{
    SprockletWire.send(val);
}

void sprocket_delay(unsigned long ms)
{
    while (ms--)
    {
        delay(1);
        SprockletWire.poll();
        wdt_reset();
    }
}
