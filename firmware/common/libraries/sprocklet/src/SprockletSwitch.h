#pragma once
#include <sprocklet_defs.h>
#include <stdint.h>
#include <OneButton.h>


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
        _registers[SWITCH_AGE_REGISTER + 1] = val & 0xf;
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
                    ((uint32_t)_registers[SWITCH_MOMENTARY_PRESS_DURATION_REGISTER + 1]) << 8 |
                    ((uint32_t)_registers[SWITCH_MOMENTARY_PRESS_DURATION_REGISTER + 1]);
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

class SprockletNoopSwitch
{
public:
    void setup() {}
    void tick(bool level) {}
    bool state() { return false; }
};

class SprockletToggleSwitch
{
public:
    SprockletToggleSwitch() {}
    void setup(SwitchRegisters * registers);
    void tick(bool level);
    bool state();
private:
    uint16_t _age;
    SwitchRegisters * _registers;
};

#define LONG_PRESS_TICKS 800

class SprockletMomentarySwitch
{
public:
    SprockletMomentarySwitch() {}
    void setup(SwitchRegisters * registers);
    void tick(bool level);
    bool state();
private:
    void handleClick();
    void handleMultiClick(int clickCount);
    void handleLongPress(uint32_t pressDuration);

    static void _onClick(void *param)
    {
        ((SprockletMomentarySwitch *)param)->handleClick();
    }

    static void _onDoubleClick(void *param)
    {
        ((SprockletMomentarySwitch *)param)->handleMultiClick(2);
    }

    static void _onMultiClick(void *param)
    {
        SprockletMomentarySwitch *btn = ((SprockletMomentarySwitch *)param);
        int clickCount = btn->_button.getNumberClicks();
        btn->handleMultiClick(clickCount);
    }

    static void _onLongPressStart(void *param)
    {
        SprockletMomentarySwitch *btn = ((SprockletMomentarySwitch *)param);
        btn->_longPressStart = millis() - LONG_PRESS_TICKS;
    }

    static void _onLongPressStop(void *param)
    {
        uint32_t now = millis();
        SprockletMomentarySwitch *btn = ((SprockletMomentarySwitch *)param);
        btn->handleLongPress(now - btn->_longPressStart);
    }

    OneButton _button;
    uint16_t _age;
    SwitchRegisters * _registers;
    uint32_t _longPressStart;
    uint32_t _lastStateChange;
};

class SprockletSwitch
{
public:
    SprockletSwitch() {}
    
    void setup(volatile uint8_t * registerStart);
    void tick(bool level);
    bool state();
private:
    SwitchRegisters _registers;
    SprockletNoopSwitch _noop;
    SprockletToggleSwitch _toggle;
    SprockletMomentarySwitch _momentary;
};
