#include "board.h"

GGPIO01 _board;

void setup()
{
    _board.setup();
}

void loop()
{
    _board.loop();
}
