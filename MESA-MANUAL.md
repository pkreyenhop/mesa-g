# The Mini-Mesa Language Manual

This manual describes the dialect of **Mesa** accepted by the `mesa-g`
interpreter. It is a practical subset of the Xerox PARC systems language,
chosen to be small enough to implement as a tree-walker yet large enough to
run recognisable Mesa programs. Where this dialect departs from historical
Mesa, the difference is noted.

- [1. Running programs](#1-running-programs)
- [2. Lexical structure](#2-lexical-structure)
- [3. Modules](#3-modules)
- [4. Types](#4-types)
- [5. Declarations](#5-declarations)
- [6. Expressions](#6-expressions)
- [7. Statements](#7-statements)
- [8. Procedures](#8-procedures)
- [9. The runtime library](#9-the-runtime-library)
- [10. Errors](#10-errors)
- [11. Grammar summary](#11-grammar-summary)
- [12. Differences from historical Mesa](#12-differences-from-historical-mesa)

---

## 1. Running programs

```bash
go build -o mesa .
./mesa program.mesa          # parse and run
./mesa -tokens program.mesa  # dump the token stream
./mesa -ast program.mesa     # print a one-line AST summary
```

A source file holds exactly one module. The module body executes from top to
bottom when the program is run.

```mesa
Hello: PROGRAM =
BEGIN
  IO.PutLine["Hello from Mesa!"];
END.
```

---

## 2. Lexical structure

### Comments

A comment begins with `--` and runs to the end of the line.

```mesa
count: INTEGER ← 0;   -- number of items seen
```

> Historical Mesa also allows a comment to be *closed* by a second `--` on
> the same line (`-- note -- x ← 1`). This dialect treats `--` as
> comment-to-end-of-line only.

### Identifiers

A letter or `_` followed by letters, digits, or `_`. Identifiers are
case-sensitive. By convention, module, type, and procedure names are
capitalised; variables are lower camel-case.

### Reserved words

```
PROGRAM DEFINITIONS MODULE BEGIN END
IF THEN ELSE DO ENDLOOP FOR WHILE UNTIL THROUGH IN
SELECT FROM ENDCASE RETURN RETURNS PROCEDURE PROC
TYPE RECORD ARRAY OF EXIT LOOP NEW NIL NULL
AND OR NOT MOD
```

Base type names (`INTEGER`, `REAL`, …) and the constants `TRUE`, `FALSE`,
`NIL` are **predefined identifiers**, not reserved words — they live in the
global environment and could in principle be shadowed.

### Literals

| Kind        | Examples                    | Notes                                     |
|-------------|-----------------------------|-------------------------------------------|
| Integer     | `0`, `42`, `1000`           | 64-bit signed                             |
| Real        | `3.14`, `1.0`, `6.02e23`    | fraction and/or exponent                  |
| Character   | `'A`, `'x`, `'0`            | a leading quote and **one** character     |
| String      | `"hello"`, `"tab\there"`    | escapes `\n \t \r \" \\`                   |
| Boolean     | `TRUE`, `FALSE`             | predefined constants                       |

The character literal syntax is Mesa's: `'A` is the letter A. There is no
closing quote.

### Operators and punctuation

```
+  -  *  /  MOD           arithmetic
=  #  <  <=  >  >=        relational   (# means "not equal")
AND  OR  NOT             boolean
←  (or <-)               assignment
..                       interval range
=>                       SELECT arm arrow
:  ;  ,  .  [ ]  ( )  { }  @  ^
```

The left-arrow `←` may be written as the two characters `<-`.

---

## 3. Modules

```
ModuleName : PROGRAM = block .
```

The keyword may be `PROGRAM`, `DEFINITIONS`, or `MODULE`; all three are
parsed the same way. Any interface clause between the keyword and `=`
(historically `IMPORTS`, `EXPORTS`, or module parameters) is skipped. The
`block` is a `BEGIN … END` (or `{ … }`) body, optionally followed by `.`.

The module body is a scope. Type and procedure declarations in it are
**hoisted**, so procedures may call one another regardless of order and refer
to types declared later in the module.

---

## 4. Types

### Predefined types

| Type        | Values                          | Aliases accepted                       |
|-------------|---------------------------------|----------------------------------------|
| `INTEGER`   | 64-bit signed integers          | `CARDINAL`, `NAT`, `LONG`, `WORD`, `UNSPECIFIED` |
| `REAL`      | 64-bit floating point           | —                                      |
| `BOOLEAN`   | `TRUE`, `FALSE`                 | `BOOL`                                 |
| `CHARACTER` | single characters               | `CHAR`                                 |
| `STRING`    | text                            | `ROPE`, `TEXT`                         |

> This dialect is dynamically typed at run time; `CARDINAL` does not enforce
> non-negativity and subrange bounds are not range-checked. Declared types
> drive default initialisation, enumeration lookup, and loop ranges.

### Enumerations

```mesa
Color: TYPE = {red, green, blue};
```

Declaring an enumeration binds each member as a constant in the enclosing
scope, so `red`, `green`, `blue` may be used directly. Members are ordered;
`ORD[green]` is `1`. Enumerations may be compared with `= # < <= > >=` and
dispatched on with `SELECT`.

### Records

```mesa
Point: TYPE = RECORD [x, y: INTEGER];
Shape: TYPE = RECORD [origin: Point, color: Color, sides: INTEGER];
```

Fields are accessed with `.`:

```mesa
p.x ← p.x + 1;
```

Records are reference values: passing one to a procedure and mutating a field
is visible to the caller.

### Arrays

```mesa
row:   ARRAY [0..10) OF INTEGER;   -- indices 0..9
board: ARRAY [1..8]  OF CHARACTER; -- indices 1..8 (arbitrary lower bound)
```

The index interval fixes both the size and the lower bound. Elements are
read and written with bracket syntax:

```mesa
row[0] ← 100;
WriteInt[row[0]];
```

Indexing outside the declared bounds is a runtime error.

### Subranges

```mesa
Digit: TYPE = INTEGER[0..9];
Small: TYPE = [0..100];           -- base defaults to INTEGER
```

A subrange behaves as its base type; the bounds document intent and give the
default value (the low bound).

### Procedure types

```mesa
BinOp: TYPE = PROCEDURE [a, b: INTEGER] RETURNS [INTEGER];
```

---

## 5. Declarations

A declaration names one or more items and gives a type, with an optional
initial value.

```mesa
x, y: INTEGER;              -- default-initialised to 0
count: INTEGER ← 0;        -- variable, initialised with ← (or <-)
N: INTEGER = 50;           -- constant, initialised with =
name: STRING ← "Mesa";
Color: TYPE = {red, green, blue};   -- type declaration
```

- `←` (or `<-`) introduces a **variable** with an initial value.
- `=` introduces a **constant** binding (or a type / procedure).
- With no initialiser, a variable gets its type's default: `0`, `0.0`,
  `FALSE`, `CHARACTER 0`, `""`, the first enumeration member, or a record /
  array whose fields / elements are themselves default-initialised.

Multiple names may share one type and initialiser: `a, b, c: INTEGER ← 0`.

---

## 6. Expressions

### Operator precedence

From lowest to highest binding:

1. `OR`
2. `AND`
3. `=  #  <  <=  >  >=`
4. `+  -`
5. `*  /  MOD`
6. unary `NOT  -  @`
7. postfix `[…]` (call / index) and `.field`

`AND` and `OR` short-circuit. Use parentheses to group: `(a + b) * c`.

### Arithmetic

`+ - * /` work on `INTEGER` and `REAL`. If either operand is `REAL` the
result is `REAL`; otherwise the operation is integer arithmetic and `/` is
**integer division** (`17 / 5` is `3`). `MOD` is defined for integers only
(`17 MOD 5` is `2`). Division or `MOD` by zero is a runtime error.

`+` also concatenates when either operand is a `STRING`; the other operand is
formatted to text (`"n=" + 3` yields `"n=3"`).

### Comparison

`=` and `#` (not-equal) compare numbers, booleans, characters, strings, and
enumeration members. `< <= > >=` order numbers, characters, strings
(lexicographically), and members of the *same* enumeration.

### Calls and indexing

Both use bracket syntax; the interpreter decides by the operand:

```mesa
Fact[5]        -- procedure call
row[i]         -- array element
text[0]        -- character at position 0 of a STRING
```

### Field access

```mesa
shape.origin.x
```

### Aggregates (constructors)

A bracketed list builds a record or array value:

```mesa
[1, 2, 3]                          -- positional
[x: 1, y: 2]                       -- named (record)
[origin: [x: 1, y: 2], sides: 3]   -- nested
```

When an aggregate initialises a declared record or array, positional elements
fill fields / elements in order, and named elements match by field name.

### Conditional expression

```mesa
max: INTEGER ← IF a > b THEN a ELSE b;
```

The `ELSE` branch is required in expression position.

### Allocation

`NEW T` yields a fresh default value of type `T`.

---

## 7. Statements

Statements are separated by `;`. A trailing `;` before a block terminator is
allowed, and `NULL` is the empty statement.

### Assignment

```mesa
count ← count + 1;
row[i] ← 0;
shape.color ← blue;
```

The target must be a variable, an array element, or a record field.

### Conditional

```mesa
IF n <= 1 THEN RETURN [1];

IF x > 0 THEN
  IO.PutLine["positive"]
ELSE
  IO.PutLine["non-positive"];
```

The branches may be single statements or `BEGIN … END` blocks.

### Selection

```mesa
SELECT grade FROM
  1, 2, 3 => IO.PutLine["low"];
  4, 5    => IO.PutLine["mid"];
  ENDCASE => IO.PutLine["high"];
```

The subject is compared for equality against each arm's guard list; the first
match runs. An arm may list several guards separated by commas. `ENDCASE =>`
supplies an optional default.

### Loops

Every loop is closed by `ENDLOOP`. `EXIT` leaves the nearest loop; `LOOP`
skips to its next iteration.

```mesa
FOR i IN [1..10] DO   sum ← sum + i;        ENDLOOP;   -- inclusive 1..10
FOR i IN [0..n)  DO   total ← total + a[i]; ENDLOOP;   -- half-open 0..n-1
FOR c: CHARACTER IN ['a..'e] DO WriteChar[c]; ENDLOOP; -- typed loop variable

THROUGH [1..3] DO IO.PutRope["tick "]; ENDLOOP;        -- no loop variable

WHILE j <= N DO  j ← j + i;  ENDLOOP;
UNTIL done    DO  step[];     ENDLOOP;

FOR k: INTEGER ← 1, k*2 WHILE k < 100 DO WriteInt[k]; ENDLOOP;

DO                                                      -- bare loop
  line ← Read[];
  IF line = "" THEN EXIT;
ENDLOOP;
```

- `FOR v IN interval` iterates `v` over the interval, stepping by 1. If the
  variable's declared type is `CHARACTER`, `v` is a character.
- `FOR v ← start, next` sets `v` to `start`, then to `next` after each
  iteration.
- A `WHILE` or `UNTIL` guard may be attached to any iterator form and is
  tested before each iteration.

### Return

```mesa
RETURN;            -- from a procedure with no results
RETURN [x];        -- single result
RETURN [q, r];     -- multiple results
```

---

## 8. Procedures

A procedure is declared like any other named item, with a procedure type and
a body:

```mesa
Square: PROCEDURE [n: INTEGER] RETURNS [INTEGER] =
BEGIN
  RETURN [n * n];
END;
```

Call it with bracketed arguments: `Square[7]`.

Arguments are passed by value, but records and arrays are references, so field
and element mutations are visible to the caller.

### Results

Results may be named or anonymous:

```mesa
DivMod: PROCEDURE [a, b: INTEGER] RETURNS [q, r: INTEGER] =
BEGIN
  q ← a / b;
  r ← a MOD b;
  RETURN;          -- returns the current q, r
END;
```

Named result variables exist inside the body and are returned by a bare
`RETURN`. An explicit `RETURN [ … ]` supplies results positionally and
overrides them. A procedure with two or more results yields a record whose
fields are the result names (or `f0`, `f1`, … if anonymous); access them by
name.

The module body's own procedures are hoisted, so mutual recursion works:

```mesa
Even: PROCEDURE [n: INTEGER] RETURNS [BOOLEAN] =
  BEGIN RETURN [IF n = 0 THEN TRUE ELSE Odd[n - 1]] END;
Odd: PROCEDURE [n: INTEGER] RETURNS [BOOLEAN] =
  BEGIN RETURN [IF n = 0 THEN FALSE ELSE Even[n - 1]] END;
```

---

## 9. The runtime library

Historical Mesa and Cedar reach the terminal through the `IO` interface. This
dialect provides a faithful-looking subset as a predefined `IO` record, plus
convenience procedures in the global scope.

### The `IO` interface

| Call                       | Effect                                             |
|----------------------------|----------------------------------------------------|
| `IO.PutRope[s]`            | write a string (also `PutText`, `PutString`)       |
| `IO.PutLine[s]`            | write a string followed by a newline               |
| `IO.PutInt[n]`             | write an integer                                    |
| `IO.PutReal[r]`            | write a real                                        |
| `IO.PutChar[c]`            | write one character (`IO.PutChar[10]` is a newline) |
| `IO.PutF[fmt, …]`          | formatted write; `%g %d %r %c %s` each consume one argument, `%%` is a literal `%` |

```mesa
IO.PutF["fib[%g] = %g\n", n, Fib[n]];
```

### Convenience globals

| Procedure                                   | Effect                                  |
|---------------------------------------------|-----------------------------------------|
| `WriteLine[…]`                              | write arguments, then a newline         |
| `Write[…]`, `WriteString[…]`                | write arguments with no newline         |
| `WriteInt[n]`, `WriteReal[r]`, `WriteChar[c]`, `WriteBool[b]` | typed writes            |
| `WriteLn[]`, `NewLine[]`                    | write a newline                         |

### Numeric and conversion

| Procedure                                    | Result                                 |
|----------------------------------------------|----------------------------------------|
| `ABS[x]`                                      | absolute value (`INTEGER` or `REAL`)   |
| `MIN[…]`, `MAX[…]`                            | least / greatest of the arguments      |
| `Real[n]`, `Float[n]`                         | integer → real                         |
| `Round[r]`, `Floor[r]`, `Trunc[r]`            | real → integer                         |
| `Sqrt[r]`                                      | square root                            |
| `ORD[x]`                                       | character or enumeration → ordinal     |
| `CHAR[n]`, `VAL[n]`                            | ordinal → character                    |
| `LENGTH[x]`, `Length[x]`, `SIZE[x]`           | length of a `STRING` or `ARRAY`        |

---

## 10. Errors

The interpreter reports two classes of error, both with a source line:

- **Parse errors** — malformed syntax, e.g. a missing `ENDLOOP`.
- **Runtime errors** — undefined identifier, type mismatch (`expected
  BOOLEAN`), array index out of bounds, division by zero, wrong argument
  count.

```
Primes.mesa: runtime error at line 14: array index 51 out of bounds
```

There is no `SIGNAL` / `ERROR` exception mechanism in this dialect; a runtime
error stops the program.

---

## 11. Grammar summary

Informal EBNF; `{ }` is repetition, `[ ]` is optional, `|` is alternative.

```
module      = ident ":" ("PROGRAM" | "DEFINITIONS" | "MODULE")
              { any-token-until "=" } "=" block [ "." ] .

block       = ("BEGIN" seq "END") | ("{" seq "}") .
seq         = { item ";" } [ item ] .
item        = decl | statement .

decl        = idlist ":" ( "TYPE" ("="|"<-") type
                         | proctype "=" block
                         | type [ ("="|"<-") expr ] ) .
idlist      = ident { "," ident } .

type        = "ARRAY" [ interval ] "OF" type
            | "RECORD" "[" fieldlist "]"
            | ("PROCEDURE"|"PROC") [ "[" fieldlist "]" ] [ "RETURNS" "[" fieldlist "]" ]
            | "{" ident { "," ident } "}"
            | interval
            | ident [ interval ] .
fieldlist   = { (idlist ":" type ["<-" expr]) | type } [ "," ] ... .
interval    = ("[" | "(") expr ".." expr ("]" | ")") .

statement   = assignment | call | "IF" expr "THEN" body ["ELSE" body]
            | "SELECT" expr "FROM" { guards "=>" statement ";" }
                       "ENDCASE" [ "=>" statement ]
            | loop | "RETURN" [ "[" [exprlist] "]" ]
            | "EXIT" | "LOOP" | "NULL" | block .
guards      = expr { "," expr } .
assignment  = expr "<-" expr .

loop        = ( "FOR" ident [":" type] ("IN" interval | "<-" expr "," expr)
              | "THROUGH" interval | "WHILE" expr | "UNTIL" expr | )
              [ "WHILE" expr | "UNTIL" expr ]
              "DO" seq "ENDLOOP" .

expr        = "IF" expr "THEN" expr "ELSE" expr | orExpr .
orExpr      = andExpr { "OR" andExpr } .
andExpr     = relExpr { "AND" relExpr } .
relExpr     = addExpr { ("="|"#"|"<"|"<="|">"|">=") addExpr } .
addExpr     = mulExpr { ("+"|"-") mulExpr } .
mulExpr     = unary { ("*"|"/"|"MOD") unary } .
unary       = ("NOT"|"-"|"@") unary | postfix .
postfix     = primary { "[" [exprlist] "]" | "." ident | "^" } .
primary     = int | real | char | string | ident | "NIL"
            | "NEW" type | "(" expr ")" | "[" [aggregate] "]" .
aggregate   = aggelem { "," aggelem } .
aggelem     = [ ident ":" ] expr .
```

---

## 12. Differences from historical Mesa

This dialect is a teaching interpreter for the *language surface*, not a Mesa
system. It intentionally omits:

- **Separate compilation and binding** — no `DEFINITIONS`/implementation
  split, `IMPORTS`/`EXPORTS`, or interface records beyond the built-in `IO`.
- **Static typing and range checks** — types guide defaults and dispatch, but
  values are checked dynamically; subranges and `CARDINAL` are not enforced.
- **Concurrency** — no processes, monitors, `WAIT`/`NOTIFY`, or `FORK`.
- **Exceptions** — no `SIGNAL`, `ERROR`, `RESUME`, or `catch` phrases.
- **Storage and pointers** — `@` and `^` are accepted but act as identity;
  there is no `NEW`-into-a-zone, reference counting, or `LOOPHOLE`.
- **Variant records, `WITH … SELECT`, `machine-dependent` records**, and
  bit-level layout.
- The historical `--…--` bracketed inline comment (see [§2](#2-lexical-structure)).

Everything documented in sections 1–11 is implemented and exercised by the
programs in `samples/` and the test suite (`go test ./...`).
```
