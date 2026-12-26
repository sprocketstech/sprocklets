# sprkc

Go compiler for Sprocklet **sprk** (`.sprk`) cog register-map definitions.

```
lex → parse → resolve (imports) → codegen (text/template) → registers.h / …
```

Same architecture as `sboardc`: hand-rolled lexer/parser, no ANTLR.

## Install

From the repo root (requires `go.work`):

```bash
go install ./tools/sprkc/...
```

## Commands

```bash
sprkc version

sprkc generate registers \
  -include firmware/lib/definitions \
  -t firmware/lib/templates/registers.tmpl \
  -o boards/cogs/G-LED-5V/firmware/lib/registers.h \
  boards/cogs/G-LED-5V/firmware/G-LED-5V.sprk
```

`-include` may be repeated. Import paths are also searched relative to the `.sprk` file's directory.

## Fixed registers

Attributes get consecutive registers from 5 on. `register = N` pins one to register `N`; the registers it
skips stay reserved and appear in no output. `N` must not be below the first free register.

```
pixelStart: uint8 (register = 40, friendly="pixel_start");
```

## Layout

```
cmd/sprkc/           CLI
internal/
  token/ lexer/      Scanner
  parser/            Recursive-descent parser
  ast/               AST types
  resolve/           Import merge
  codegen/           Template execution + func map
testdata/            D-LED-5V fixture + golden registers.h
```

sprkc build boards/cogs/G-LED-5V/firmware/
```

`build` writes `lib/<board>/registers.h`, `init.cpp`, and `bin/<board>/<board>.json`. PlatformIO builds to `obj/<board>/firmware/`; `scripts/build-firmware` copies `firmware.hex` to `bin/<board>/`. Flash with `scripts/flash-firmware`.

```bash
sprkc sdk
# or: scripts/generate-sdk
```

Writes host headers under `firmware/sdk/sprocklets/` (`sprocklets.h`, `switch.h`, `G-*.h`).

```bash
sprkc sync-host [-check] [-force] ../esphome-sprocklets
```

Copies those headers into the host integration, with one file per cog version (`G-LED-WS.v1.h`). `generate-sdk` runs
it too. It refuses to replace a header whose registers changed under the same `device_version`; `-force` is for a
version that was never on a cog. `-check` writes nothing and exits 1 if anything is out of date, or if a version
has no register map in the integration.

It leaves out cogs whose builds are all marked `unpublished` in their `.sboard`, and stops if the integration still has one.

## Tests

```bash
cd tools/sprkc && go test ./...
```

## Status

v0.1: parse `.sprk`, `generate` (registers/init/json/sdk), `build`, and `sdk` for host headers.
