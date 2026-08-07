#pragma once

extern "C"
{
    typedef void (*callbackFunction)(void);
    typedef void (*parameterizedCallbackFunction)(void *);
}

class OneButton
{
public:
    void attachClick(parameterizedCallbackFunction newFunction, void *parameter)
    {
        _paramClickFunc = newFunction;
        _clickFuncParam = parameter;
    }

    void attachDoubleClick(parameterizedCallbackFunction newFunction, void *parameter)
    {
        _paramDoubleClickFunc = newFunction;
        _doubleClickFuncParam = parameter;
    }

    void attachMultiClick(parameterizedCallbackFunction newFunction, void *parameter)
    {
        _paramMultiClickFunc = newFunction;
        _multiClickFuncParam = parameter;
    }

    void attachLongPressStart(parameterizedCallbackFunction newFunction, void *parameter)
    {
        _paramLongPressStartFunc = newFunction;
        _longPressStartFuncParam = parameter;
    }

    void attachLongPressStop(parameterizedCallbackFunction newFunction, void *parameter)
    {
        _paramLongPressStopFunc = newFunction;
        _longPressStopFuncParam = parameter;
    }

    void setPressTicks(const int ticks) {}
    void setClickTicks(const int ticks) {}

    int getNumberClicks(void) { return _numClicks; }
    void tick(bool) {}

    void fireClick()
    {
        _paramClickFunc(_clickFuncParam);
    }

    void fireMultiClick(int count)
    {
        _numClicks = count;
        if (count == 2)
        {
            _paramDoubleClickFunc(_doubleClickFuncParam);
        }
        else
        {
            _paramMultiClickFunc(_multiClickFuncParam);
        }
    }

    void fireLongPressStart()
    {
        _paramLongPressStartFunc(_longPressStartFuncParam);
    }

    void fireLongPressStop()
    {
        _paramLongPressStopFunc(_longPressStopFuncParam);
    }

private:
    parameterizedCallbackFunction _paramClickFunc;
    void *_clickFuncParam;

    parameterizedCallbackFunction _paramMultiClickFunc;
    void *_multiClickFuncParam;

    parameterizedCallbackFunction _paramDoubleClickFunc;
    void *_doubleClickFuncParam;

    parameterizedCallbackFunction _paramLongPressStartFunc;
    void *_longPressStartFuncParam;

    parameterizedCallbackFunction _paramLongPressStopFunc;
    void *_longPressStopFuncParam;
    int _numClicks;
};