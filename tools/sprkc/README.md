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
  -o firmware/G-LED-5V/lib/registers.h \
  firmware/G-LED-5V/G-LED-5V.sprk
```

`-include` may be repeated. Import paths are also searched relative to the `.sprk` file's directory.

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

## Tests

```bash
cd tools/sprkc && go test ./...
```

## Status

v0.1 bootstrap: parse `.sprk`, `generate registers` with golden test on `D-LED-5V.sprk`. `init`, `json`, and `sdk` generators next.
