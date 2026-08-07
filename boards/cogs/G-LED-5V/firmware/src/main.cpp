
#include "board.h"

DLED5V _board;

void setup()
{
    _board.setup();
}

void loop()
{
    _board.loop();
}
