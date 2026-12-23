#include <SprockletCore.h>

#include "SprockletSwitch.h"

enum SWITCH_TYPE
{
    SWITCH_NONE = 0,
    SWITCH_MOMENTARY = 1,
    SWITCH_TOGGLE = 2
};

void SprockletSwitch::setup(volatile uint8_t *registerStart)
{
    _registers.setRegisterStart(registerStart);
    _stateStart = _pressStart = _lastEvent = 0;
    _state = _previous = IDLE;
    _clicks = 0;
}

void SprockletSwitch::tick(bool level)
{
    switch (_registers.switchType())
    {
    case SWITCH_MOMENTARY:
        tickMomentary(level);
        break;
    case SWITCH_TOGGLE:
        _registers.switchToggleState(level ? 1 : 0);
        break;
    }
}

bool SprockletSwitch::state()
{
    uint8_t type = _registers.switchType();
    return (type == SWITCH_MOMENTARY || type == SWITCH_TOGGLE) && _registers.switchToggleState() == 1;
}

void SprockletSwitch::enter(State next)
{
    _previous = _state;
    _state = next;
}

void SprockletSwitch::tickMomentary(bool level)
{
    uint32_t now = millis();
    uint32_t elapsed = now - _stateStart;
    bool bouncing = elapsed < DEBOUNCE_MS;

    switch (_state)
    {
    case IDLE:
        if (level)
        {
            enter(DOWN);
            _stateStart = now;
            _clicks = 0;
        }
        break;

    case DOWN:
        if (!level)
        {
            if (bouncing)
            {
                enter(_previous);
            }
            else
            {
                enter(UP);
                _stateStart = now;
            }
        }
        else if (elapsed > PRESS_MS)
        {
            _pressStart = _stateStart;
            enter(PRESS);
        }
        break;

    case UP:
        if (!bouncing)
        {
            ++_clicks;
            enter(COUNT);
        }
        else if (level)
        {
            enter(_previous);
        }
        break;

    case COUNT:
        if (level)
        {
            enter(DOWN);
            _stateStart = now;
        }
        else if (elapsed > CLICK_MS || _clicks >= MAX_CLICKS)
        {
            if (_clicks == 1)
            {
                _registers.switchToggleState(_registers.switchToggleState() == 0 ? 1 : 0);
            }
            _registers.switchMomentaryClickCount(_clicks);
            _lastEvent = now;
            _state = _previous = IDLE;
        }
        break;

    case PRESS:
        if (!level)
        {
            enter(PRESS_END);
            _stateStart = now;
        }
        break;

    case PRESS_END:
        if (!bouncing)
        {
            _registers.switchMomentaryPressDuration(now - _pressStart);
            _lastEvent = now;
            _state = _previous = IDLE;
        }
        else if (level)
        {
            enter(_previous);
        }
        break;
    }

    // Age off events
    if (now - _lastEvent > _registers.switchAge())
    {
        _registers.switchMomentaryClickCount(0);
        _registers.switchMomentaryPressDuration(0);
    }
}
