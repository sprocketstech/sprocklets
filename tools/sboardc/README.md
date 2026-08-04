# sboardc

Go compiler for Sprocklet hardware DSL (`.part`, `.sboard`).

Pipeline: **lex → parse → AST → resolve → emit** (same approach as [yadlc](https://github.com/sprocketstech/yadl)).

```bash
go install ./...
sboardc validate components/
sboardc compile boards/cogs/G-LED-5V/G-LED-5V.sboard -o ../../obj/G-LED-5V
```

Implementation in progress.
