"""Draws the footprints of the four Samtec board-to-board connectors.  Run: python generate_samtec.py

Dimensions in mm. Pad row and body positions follow sprocklets_spec/hardware/mechanical.md#connector-position; pads meet
its fabrication rules. The origin is pad 1 and the row runs towards -X: boards already use this, so don't change it.
"""

import uuid
from pathlib import Path

OUT = Path(__file__).parent / "sprocklets.pretty"
PITCH = 2.54

SOCKET = dict(
    kind="socket", part="SSW-1{n:02}-02-G-S-RA", step="SSW_106_02_G_S_RA", offset="-6.35 1.4 1.4", rotate="0 180 0",
    pad=1.54, drill=1.04, overhang=1.525, back=-1.524, edge=-10.034, tip=None,
    descr="female, right angle, on the top side. The opening is level with the board edge, 10.03 mm from the pad row",
)
HEADER = dict(
    kind="pin header", part="TSW-1{n:02}-16-G-S-RA", step="TSW_106_16_G_S_RA", offset="-6.4 -1.5 1.8", rotate="0 180 180",
    pad=1.52, drill=1.02, overhang=1.27, back=1.5, edge=4.04, tip=12.17,
    descr="male, right angle, on the top side. The plastic ends at the board edge, 4.04 mm from the pad row",
)


def draw(c, n):
    name = "SAMTEC_" + c["part"].format(n=n)
    left, right, mid = -(n - 1) * PITCH - c["overhang"], c["overhang"], -(n - 1) * PITCH / 2
    back, edge = c["back"], c["edge"]
    out = 1 if edge > 0 else -1  # direction of the board edge
    far = edge if c["tip"] is None else c["tip"]
    ids = iter(range(10_000))
    uid = lambda: f'(uuid "{uuid.uuid5(uuid.NAMESPACE_URL, f"sprocklets/{name}/{next(ids)}")}")'
    num = lambda v: f"{round(v, 4):g}"

    def poly(layer, width, points):
        return [
            f'\t(fp_line (start {num(a[0])} {num(a[1])}) (end {num(b[0])} {num(b[1])}) '
            f'(stroke (width {width}) (type solid)) (layer "{layer}") {uid()})'
            for a, b in zip(points, points[1:])
        ]

    def text(what, value, layer, x, y, extra=""):
        return (f'\t({what} "{value}" (at {num(x)} {num(y)} 0) (layer "{layer}"){extra} {uid()} '
                f"(effects (font (size 1 1) (thickness 0.15))))")

    s = [
        f'(footprint "{name}"', "\t(version 20260206)", '\t(generator "generate_samtec")', '\t(layer "F.Cu")',
        f'\t(descr "Samtec {c["part"].format(n=n)}: {n}-pin 2.54 mm {c["kind"]}, {c["descr"]}")',
        f'\t(tags "samtec sprocklets chain power {c["kind"]}")',
        text('property "Reference"', "REF**", "F.SilkS", mid, -2 * out),
        text('property "Value"', name, "F.Fab", mid, -3.6 * out),
        "\t(attr through_hole)",
    ]
    # Body on F.Fab, with a cut corner at pin 1, and the contact pins of the header
    s += poly("F.Fab", 0.1, [(right - 1, back), (left, back), (left, edge), (right, edge), (right, back + out), (right - 1, back)])
    s.append(text("fp_text user", "${REFERENCE}", "F.Fab", mid, (back + edge) / 2))
    if c["tip"] is not None:
        for i in range(n):
            x = -i * PITCH
            s += poly("F.Fab", 0.1, [(x - 0.32, edge), (x - 0.32, far), (x + 0.32, far), (x + 0.32, edge)])
    # Silkscreen: the three sides on the board, ending 0.6 mm before its edge, and a dot beside pin 1
    stop = edge - 0.6 * out
    s += poly("F.SilkS", 0.15, [(left, stop), (left, back), (right, back), (right, stop)])
    s.append(f'\t(fp_circle (center 1.2 0) (end 1.3 0) (stroke (width 0.1) (type solid)) (fill yes) (layer "F.SilkS") {uid()})')
    near = -0.94 * out  # clears the pads
    s += poly("F.CrtYd", 0.05, [(left - 0.25, near), (right + 0.25, near), (right + 0.25, far + 0.25 * out),
                                (left - 0.25, far + 0.25 * out), (left - 0.25, near)])
    for i in range(n):
        s.append(
            f'\t(pad "{i + 1}" thru_hole {"circle" if i else "rect"} (at {num(-i * PITCH)} 0) (size {c["pad"]} {c["pad"]}) '
            f'(drill {c["drill"]}) (layers "*.Cu" "*.Mask") (remove_unused_layers no) (solder_mask_margin 0.102) {uid()})'
        )
    # The 8-pin parts show the 6-pin model: there is none for them
    s += ["\t(embedded_fonts no)", f'\t(model "../sprocklets.3dshapes/{c["step"]}.step"', f'\t\t(offset (xyz {c["offset"]}))',
          "\t\t(scale (xyz 1 1 1))", f'\t\t(rotate (xyz {c["rotate"]}))', "\t)", ")", ""]
    (OUT / f"{name}.kicad_mod").write_text("\n".join(s))


for connector in (SOCKET, HEADER):
    for pins in (6, 8):
        draw(connector, pins)
