#pragma once
#include <SprockletCore.h>

class switchAction
{
public:
    virtual bool invoke(bool currentState) = 0;
};

class actionNone : public switchAction
{
public:
    bool invoke(bool currentState) {
        return currentState;
    }
};

class actionToggle : public switchAction
{
public:
    bool invoke(bool currentState) {
        return !currentState;
    }
};

class actionOff : public switchAction
{
public:
    bool invoke(bool currentState) {
        return false;
    }
};

class actionOn : public switchAction
{
public:
    bool invoke(bool currentState) {
        return true;
    }
};