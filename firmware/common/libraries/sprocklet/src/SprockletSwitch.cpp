#include <Arduino.h>

#include <OneButton.h>

#include "SprockletSwitch.h"

enum SWITCH_TYPE
{
    SWITCH_NONE = 0, 
    SWITCH_MOMENTARY = 1, 
    SWITCH_TOGGLE = 2
};    

void SprockletSwitch::tick(bool level)
{
    switch (_registers.switchType()) {
        case SWITCH_NONE:
            _noop.tick(level);
            break;
        case SWITCH_MOMENTARY:
            _momentary.tick(level);
            break;
        case SWITCH_TOGGLE:
            _toggle.tick(level);
            break;
    }
}

bool SprockletSwitch::state()
{
    switch (_registers.switchType()) {
        case SWITCH_NONE:
            return _noop.state();
        case SWITCH_MOMENTARY:
            return _momentary.state();
        case SWITCH_TOGGLE:
            return _toggle.state();
    }
    return false;
}

void SprockletSwitch::setup(volatile uint8_t * registerStart)
{
    _registers.setRegisterStart(registerStart);    
    _noop.setup();
    _toggle.setup(&_registers);
    _momentary.setup(&_registers);
}


void SprockletMomentarySwitch::setup(SwitchRegisters * registers)
{
    _registers = registers;
    _button.attachClick(SprockletMomentarySwitch::_onClick, this);
    _button.attachDoubleClick(SprockletMomentarySwitch::_onDoubleClick, this);
    _button.attachMultiClick(SprockletMomentarySwitch::_onMultiClick, this);
    _button.attachLongPressStart(SprockletMomentarySwitch::_onLongPressStart, this);
    _button.attachLongPressStop(SprockletMomentarySwitch::_onLongPressStop, this);
}

void SprockletMomentarySwitch::tick(bool level)
{
    _button.tick(level);
    // Age off events
    uint32_t now = millis();
    if (_lastStateChange + _registers->switchAge() < now)
    {
        _registers->switchMomentaryClickCount(0);
        _registers->switchMomentaryPressDuration(0);
    }
}

bool SprockletMomentarySwitch::state()
{
    return _registers->switchToggleState() == 1;
}

void SprockletMomentarySwitch::handleClick()
{
    _registers->switchToggleState(_registers->switchToggleState() == 0 ? 1 : 0);
    _registers->switchMomentaryClickCount(1);
    _lastStateChange = millis();
}

void SprockletMomentarySwitch::handleMultiClick(int clickCount)
{
    _registers->switchMomentaryClickCount(clickCount);
    _lastStateChange = millis();
}

void SprockletMomentarySwitch::handleLongPress(uint32_t pressDuration)
{
    _registers->switchMomentaryPressDuration(pressDuration);
    _lastStateChange = millis();
}

void SprockletToggleSwitch::tick(bool level)
{
    _registers->switchToggleState(level ? 1 : 0);
}

void SprockletToggleSwitch::setup(SwitchRegisters * registers)
{
    _registers = registers;
}

bool SprockletToggleSwitch::state()
{
    return _registers->switchToggleState() == 1;
}
