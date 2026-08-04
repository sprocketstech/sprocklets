# sboardc

Go compiler for Sprocklet hardware DSL (`.part`, `.sboard`).

Pipeline (same approach as sprkc):

```
lex → parse → AST → resolve → emit (.ato + ato.yaml → obj/)
```

## Install

From the sprocklets repo root (requires `go.work` in the repo):

```bash
go install ./tools/sboardc/...
```

## Commands

```bash
sboardc version
sboardc validate ./components ./lib
sboardc compile boards/cogs/G-EXAMPLE/G-EXAMPLE.sboard -o obj/G-EXAMPLE
```

## Layout

```
cmd/sboardc/          CLI
internal/
  token/              Token kinds
  lexer/              Scanner
  parser/             Recursive-descent parser → AST
  ast/                AST node types
  resolve/            Catalog load, includes, validation
  emit/               atopile IR (.ato, ato.yaml)
  compile/            Orchestration
```

## Tests

```bash
cd tools/sboardc && go test ./...
```

## Status

v0.1 bootstrap: parse, validate, stub atopile emit. Real atopile module wiring and `cog_base` expansion are next.
