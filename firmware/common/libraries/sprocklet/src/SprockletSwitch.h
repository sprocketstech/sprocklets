#pragma once
#include <sprocklet_defs.h>
#include <stdint.h>


const uint8_t SWITCH_TYPE_REGISTER = 0;
const uint8_t SWITCH_AGE_REGISTER = 1;
const uint8_t SWITCH_TOGGLE_STATE_REGISTER = 3;
const uint8_t SWITCH_MOMENTARY_CLICK_COUNT_REGISTER = 4;
const uint8_t SWITCH_MOMENTARY_PRESS_DURATION_REGISTER = 5;

class SwitchRegisters
{
public:
    SwitchRegisters()
    {
    }

    void setRegisterStart(volatile uint8_t * registerStart)
    {
        _registers = registerStart;
    }

    uint8_t switchType()
    {
        return _registers[SWITCH_TYPE_REGISTER];
    }
    
    void switchType(uint8_t val)
    {
        _registers[SWITCH_TYPE_REGISTER] = val;
    }

    uint16_t switchAge()
    {
        return _registers[SWITCH_AGE_REGISTER] << 8 |
                    _registers[SWITCH_AGE_REGISTER + 1];
    }

    void switchAge(uint16_t val)
    {    
        _registers[SWITCH_AGE_REGISTER] = val >> 8;
        _registers[SWITCH_AGE_REGISTER + 1] = val & 0xff;
    }

    uint8_t switchToggleState()
    {
        return _registers[SWITCH_TOGGLE_STATE_REGISTER];
    }

    void switchToggleState(uint8_t val)
    {
        _registers[SWITCH_TOGGLE_STATE_REGISTER] = val;
    }

    uint8_t switchMomentaryClickCount()
    {
        return _registers[SWITCH_MOMENTARY_CLICK_COUNT_REGISTER];
    }

    void switchMomentaryClickCount(uint8_t val)
    {
        _registers[SWITCH_MOMENTARY_CLICK_COUNT_REGISTER] = val;
    }

    uint32_t switchMomentaryPressDuration()
    {
        return ((uint32_t)_registers[SWITCH_MOMENTARY_PRESS_DURATION_REGISTER]) << 24 |
                    ((uint32_t)_registers[SWITCH_MOMENTARY_PRESS_DURATION_REGISTER + 1]) << 16 |
                    ((uint32_t)_registers[SWITCH_MOMENTARY_PRESS_DURATION_REGISTER + 2]) << 8 |
                    ((uint32_t)_registers[SWITCH_MOMENTARY_PRESS_DURATION_REGISTER + 3]);
    }
    
    void switchMomentaryPressDuration(uint32_t val)
    {
        _registers[SWITCH_MOMENTARY_PRESS_DURATION_REGISTER] = val >> 24;
        _registers[SWITCH_MOMENTARY_PRESS_DURATION_REGISTER + 1] = val >> 16 & 0xff;
        _registers[SWITCH_MOMENTARY_PRESS_DURATION_REGISTER + 2] = val >> 8 & 0xff;
        _registers[SWITCH_MOMENTARY_PRESS_DURATION_REGISTER + 3] = val & 0xff;
    }

protected:
    volatile uint8_t * _registers;
};

// Debounces the switch input and keeps the switch registers up to date.
//   none:      ignored, state() is false
//   toggle:    switchToggleState follows the input
//   momentary: a single click flips switchToggleState; click counts and long presses are reported in
//              the registers and cleared after switchAge ms
class SprockletSwitch
{
public:
    void setup(volatile uint8_t *registerStart);
    void tick(bool level);
    bool state();

private:
    enum State : uint8_t
    {
        IDLE,
        DOWN,     // pressed, maybe still bouncing
        UP,       // released, maybe still bouncing
        COUNT,    // released for good; waiting for another click
        PRESS,    // long press
        PRESS_END // long press released, maybe still bouncing
    };
    static const uint16_t DEBOUNCE_MS = 50;
    static const uint16_t CLICK_MS = 400; // longest gap between the clicks of one multi-click
    static const uint16_t PRESS_MS = 800; // pressed longer than this is a long press
    static const uint8_t MAX_CLICKS = 100;

    void enter(State next);
    void tickMomentary(bool level);

    SwitchRegisters _registers;
    uint32_t _stateStart;
    uint32_t _pressStart;
    uint32_t _lastEvent;
    State _state;
    State _previous; // to go back to when a change turns out to be a bounce
    uint8_t _clicks;
};
