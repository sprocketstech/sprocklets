"""Draws our own simplified 3D models of parts whose makers publish no licence for theirs.

    pip install build123d && python generate_models.py

The models show size and position, not detail. Each keeps the origin its footprint's (model ...) block expects, so don't
move one without changing the footprint too. Dimensions in mm.
"""

from pathlib import Path

from build123d import Align, Axis, Box, Color, Compound, Cylinder, Pos, Rot, chamfer, export_step

HERE = Path(__file__).parent
MID = (Align.CENTER, Align.CENTER, Align.CENTER)
UP = (Align.CENTER, Align.CENTER, Align.MIN)

GREEN = Color(0.10, 0.45, 0.20)
METAL = Color(0.78, 0.78, 0.76)
GOLD = Color(0.85, 0.68, 0.25)
YELLOW = Color(0.88, 0.70, 0.12)
BLACK = Color(0.06, 0.06, 0.07)
WHITE = Color(0.92, 0.92, 0.90)


def block(x0, x1, y0, y1, z0, z1):
    return Pos((x0 + x1) / 2, (y0 + y1) / 2, (z0 + z1) / 2) * Box(x1 - x0, y1 - y0, z1 - z0, align=MID)


def save(name, *parts):
    children = []
    for label, color, shape in parts:
        shape = Compound(shape.solids()) if len(shape.solids()) > 1 else shape.solid()
        shape.label, shape.color = label, color
        children.append(shape)
    export_step(Compound(label=name, children=children), str(HERE / f"{name}.step"))


def terminal(ways):
    """TE 1776275-<ways>: 3.5 mm pitch screw terminal. Y is up, the seating plane is Y = -2, wires enter at Z = 0."""
    pitch, half = 3.5, 3.5 * ways / 2 + 0.25
    along = Rot(-90, 0, 0)  # turns a Z cylinder to run along Y
    body = block(-half, half, -2, 6.3, -7, 0)
    body = chamfer(body.edges().filter_by(Axis.X).group_by(Axis.Y)[-1], 0.9)
    screws = pins = None
    for i in range(ways):
        x = (i - (ways - 1) / 2) * pitch
        body -= Pos(x, 0.3, -1.5) * Box(2.5, 2.8, 3.1, align=MID)
        body -= Pos(x, 5.3, -3.6) * along * Cylinder(1.4, 2.4, align=MID)
        screw = Pos(x, 4.9, -3.6) * along * Cylinder(1.3, 1.6, align=MID)
        screw -= Pos(x, 5.6, -3.6) * Box(2.4, 0.8, 0.45, align=MID)
        pin = Pos(x, -4.1, -3.6) * along * Cylinder(0.45, 4.2, align=MID)
        screws = screw if screws is None else screws + screw
        pins = pin if pins is None else pins + pin
    save(f"1776275-{ways}", ("body", GREEN, body), ("screws", METAL, screws), ("pins", METAL, pins))


def ptc():
    """Bourns MF-R110: radial disc on two staggered leads. Y is up, the board surface is Y = -9.55."""
    disc = Pos(0, 0, 0.75) * Cylinder(4.45, 3.0, align=MID)
    disc = chamfer(disc.edges(), 0.5)
    leads = None
    for x, z in ((-2.55, -0.24), (2.55, 1.74)):
        lead = Pos(x, -12.55, z) * Rot(-90, 0, 0) * Cylinder(0.285, 10.0, align=UP)
        lead -= disc
        leads = lead if leads is None else leads + lead
    save("Fuse_Bourns_MF-R110", ("disc", YELLOW, disc), ("leads", METAL, leads))


def zero_module():
    """Waveshare ESP32-H2-Zero on two 1x09 headers: 18.0 x 23.5 mm. Parts on the board are placed by eye.

    Pin 1 column at X = 0, the other at X = -15.24; Z = 0 is the top of the module's PCB. The file keeps the name of the
    ESP32-C6-Zero-M model it replaced, because the boards refer to it.
    """
    cx = -7.62
    pcb = block(cx - 9, cx + 9, -14.29, 9.21, -1.6, 0)
    usb = block(cx - 4.47, cx + 4.47, 2.9, 10.2, 0, 3.2)
    usb = chamfer(usb.edges().filter_by(Axis.Y), 0.9)
    usb -= block(cx - 3.9, cx + 3.9, 5, 10.2, 0.5, 2.7)
    chip = block(cx - 2, cx + 2, -6.5, -2.5, 0, 0.85)
    antenna = block(cx - 2.6, cx + 2.6, -13.9, -12.3, 0, 1.0)
    buttons = caps = plastic = pins = None
    for side in (-1, 1):
        x = cx + side * 4.3
        button = block(x - 1.9, x + 1.9, -1.8, 0.8, 0, 1.3)
        cap = Pos(x, -0.5, 1.3) * Cylinder(0.7, 0.4, align=UP)
        strip = block(cx + side * 7.62 - 1.25, cx + side * 7.62 + 1.25, -13.97, 8.89, -4.14, -1.6)
        buttons = button if buttons is None else buttons + button
        caps = cap if caps is None else caps + cap
        plastic = strip if plastic is None else plastic + strip
        for i in range(9):
            y = -12.7 + 2.54 * i
            pin = block(cx + side * 7.62 - 0.32, cx + side * 7.62 + 0.32, y - 0.32, y + 0.32, -7.2, 0.8)
            pcb -= pin
            plastic -= pin
            pins = pin if pins is None else pins + pin
    save(
        "Waveshare_ESP32-C6-Zero-M",
        ("pcb", BLACK, pcb), ("usb", METAL, usb), ("chip", Color(0.18, 0.18, 0.2), chip), ("antenna", WHITE, antenna),
        ("buttons", METAL, buttons), ("caps", BLACK, caps), ("headers", BLACK, plastic), ("pins", GOLD, pins),
    )


def h2_mini():
    """Espressif ESP32-H2-MINI-1: 13.2 x 16.6 x 2.4 mm (data sheet). Origin and outline as its footprint, antenna at +Y."""
    pcb = block(-6.6, 6.6, -5.6, 11, 0, 0.8)
    shield = block(-6.0, 6.0, -5.0, 5.4, 0.8, 2.4)
    antenna = block(-5.6, 5.6, 6.4, 10.2, 0.8, 0.84)
    save("ESP32-H2-MINI-1", ("pcb", BLACK, pcb), ("shield", METAL, shield), ("antenna", GOLD, antenna))


def sot_883():
    """Diodes Inc. X2-DFN1006-3: 1.0 x 0.6 x 0.4 mm (MMBT2222ALP4 data sheet)."""
    save("SOT-883", ("body", BLACK, block(-0.5, 0.5, -0.3, 0.3, 0, 0.4)))


if __name__ == "__main__":
    for ways in (2, 3, 4, 5):
        terminal(ways)
    ptc()
    zero_module()
    h2_mini()
    sot_883()
