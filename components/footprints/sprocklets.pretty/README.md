# Sprocklets custom footprints

KiCad 10 `(footprint …)` libraries for Sprocklets-specific parts.

| Footprint | Part | Use |
|-----------|------|-----|
| `SAMTEC_TSW-106-16-G-S-RA` | Samtec `TSW-106-16-G-S-RA` | Cog chain **In** (male plug) — manufacturer geometry |
| `SAMTEC_SSW-106-02-G-S-RA` | Samtec `SSW-106-02-G-S-RA` | Cog chain **Out** (female socket) — manufacturer geometry |
| `1776275-4` | Phoenix `1776275-4` | 4-pos 3.5 mm terminal block |
| `DIP-8_W7.62mm_Socket_1.0mm` | Preci-Dip `115-87-308-41-003101` | DIP-8 socket: the KiCad footprint with 1.0 mm holes for 0.78 mm pins |
| `sprocklets_logo_small` | — | Back-silk vector brand mark |

3D models for custom footprints live in the sibling directory
[`../sprocklets.3dshapes/`](../sprocklets.3dshapes/).

Symbols for manufacturer parts live in
[`../../symbols/sprocklets.kicad_sym`](../../symbols/sprocklets.kicad_sym).

Reference in DSL / emit as `sprocklets:<FootprintName>` (no `.kicad_mod` suffix).
