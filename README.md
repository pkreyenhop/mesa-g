# mesa-g — a small Xerox Mesa interpreter in Go

A tree-walking interpreter for a practical subset of **Mesa**, the systems
language developed at Xerox PARC in the 1970s–80s (and a direct ancestor of
Modula-2). It lexes and parses Mesa source and evaluates it directly — no
bytecode, no compiler.

```bash
go build -o mesa .
./mesa samples/Factorial.mesa
```

## Pipeline

```
source ──▶ Lexer ──▶ []Token ──▶ Parser ──▶ *Module (AST) ──▶ Interp ──▶ output
         lexer.go              parser.go     ast.go          interp.go
```

| File          | Responsibility                                              |
|---------------|-------------------------------------------------------------|
| `token.go`    | Token kinds and the reserved-word table                     |
| `lexer.go`    | Hand-written scanner (identifiers, numbers, `'c`, strings, `--` comments, `←`) |
| `ast.go`      | Expression / statement / type node definitions              |
| `parser.go`   | Recursive-descent parser with small lookaheads               |
| `value.go`    | Runtime value representation and type descriptors           |
| `interp.go`   | Environments, evaluation, control flow, type resolution     |
| `builtins.go` | Predefined constants and the `IO` runtime library           |
| `main.go`     | CLI (`run`, `-tokens`, `-ast`)                              |

Control flow (`RETURN`, `EXIT`, `LOOP`) is implemented with typed
`panic`/`recover` signals; runtime and parse errors carry source lines.

## Language subset

**Module**
```
Name: PROGRAM = BEGIN … END.
```
`DEFINITIONS` and `MODULE` are accepted; any `IMPORTS`/`EXPORTS`/parameter
clause before `=` is skipped.

**Types** — `INTEGER`, `CARDINAL`, `BOOLEAN`, `CHARACTER`, `REAL`, `STRING`
(plus aliases like `NAT`, `ROPE`), enumerations `{a, b, c}`, records
`RECORD [f: T, …]`, arrays `ARRAY [lo..hi] OF T`, and subranges
`INTEGER[0..9]`.

**Declarations**
```
x, y: INTEGER;              -- default-initialised
count: INTEGER ← 0;         -- variable with init (← or <-)
N: INTEGER = 50;            -- constant (=)
Color: TYPE = {red, green}; -- type
Sq: PROCEDURE [n: INTEGER] RETURNS [INTEGER] = BEGIN RETURN [n*n] END;
```

**Statements** — assignment (`←`), `IF/THEN/ELSE`, `SELECT … FROM … ENDCASE`,
loops (`FOR v IN [a..b)`, `FOR v ← s, next`, `THROUGH`, `WHILE`, `UNTIL`, bare
`DO`) all closed by `ENDLOOP`, `EXIT`, `LOOP`, `RETURN [..]`, nested blocks.

**Expressions** — arithmetic `+ - * / MOD`, relational `= # < <= > >=`,
boolean `AND OR NOT` (short-circuit), procedure calls and array/string
indexing `f[…]` (Mesa's bracket syntax), record field access `r.f`,
aggregates `[1, 2, 3]` / `[x: 1, y: 2]`, `IF…THEN…ELSE` as an expression,
and `NEW T`.

**Intervals** — `[a..b]` closed, `[a..b)` half-open, etc., used by `FOR`,
`THROUGH`, array bounds, and subranges.

## Runtime library

Real Mesa/Cedar reaches the terminal through the `IO` interface; a faithful
subset is provided, plus convenience globals:

- `IO.PutRope`, `IO.PutLine`, `IO.PutInt`, `IO.PutReal`, `IO.PutChar`,
  `IO.PutF[fmt, …]` (`%g %d %r %c %s` consume successive arguments)
- `WriteLine`, `WriteString`, `WriteInt`, `WriteReal`, `WriteChar`, `WriteLn`
- `ABS`, `MIN`, `MAX`, `Real`, `Round`, `Floor`, `Trunc`, `Sqrt`
- `ORD`, `CHAR`, `LENGTH`, `SIZE`

## Samples

| File                 | Shows                                               |
|----------------------|-----------------------------------------------------|
| `HelloWorld.mesa`    | modules, `IO.PutLine`                                |
| `Factorial.mesa`     | recursion, `RETURNS`, `FOR … IN`                     |
| `Fibonacci.mesa`     | local variables, half-open interval `[0..n)`         |
| `Primes.mesa`        | `ARRAY OF BOOLEAN`, nested loops, `WHILE`, constants |
| `Shapes.mesa`        | enumerations, records, constructors, `SELECT`        |

```bash
for f in samples/*.mesa; do echo "== $f =="; ./mesa "$f"; done
go test ./...        # parser/evaluator tests + sample golden output
```

## Not implemented

This is a teaching interpreter, not a Mesa system. Notably absent: separate
compilation and real interface binding, the process/monitor concurrency
model, `SIGNAL`/`ERROR` exception handling, genuine pointers and storage
management, variant records, and the Pilot/Cedar operating environment.
