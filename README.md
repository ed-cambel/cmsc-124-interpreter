# Arkana

## Creators

- Edriellen Mey Cambel (@ed-cambel)
- Rose Antonette Kaindoy (@rskaindoy)

## Overview

This project involves designing and implementing an interpreter for a programming language developed as part of the CMSC 124 course. Arkana is a statically typed scripting language with a witch theme, built for writing divination programs such as tarot readings. It is for hobbyists, who want to create programs in a magic-filled, whimsical way. Writing a program feels like casting spells, with the use of `spell` for its function declaration. It also has `grain`, `dram`, `rune`, `omen`, and `scroll` for the data types, which act as the 'ingredients' for the spell. The native functions center around tarot and horoscopes, tools used for divination and insight.

## Host language and build

- Host language: Go 1.27.0
- Module: `arkana`
- Version metadata: `go.mod`
- Build: `./build.sh`
- No external dependencies needed

## Running it

| Command                   | What it does                                                                                                |
| ------------------------- | ----------------------------------------------------------------------------------------------------------- |
| `./run <file>`            | Executes a program. Only reveal statements produce output.                                                  |
| `./run --tokenize <file>` | Scans a source file and prints its token stream.                                                            |
| `./run --parse <file>`    | Parses a source file as semicolon-terminated expressions and prints one tree per expression in prefix form. |
| `./run --eval <file>`     | Evaluates each expression and prints its value.                                                             |
| `./run`                   | Starts the REPL. Executes statements and keeps state.                                                       |

Exit codes: 0 when program runs successfully, 65 when a lexical or syntax error is encountered, 70 when a runtime error occurs.

## File extension

`.arc`

## Lexical structure

### Keywords

| Keyword  | Purpose                                                                 |
| -------- | ----------------------------------------------------------------------- |
| `grain`  | Integer data type                                                       |
| `dram`   | Floating-point data type                                                |
| `scroll` | String data type                                                        |
| `rune`   | Character data type                                                     |
| `omen`   | Boolean data type                                                       |
| `boon`   | Boolean value `true`                                                    |
| `bane`   | Boolean value `false`                                                   |
| `nil`    | No-value literal                                                        |
| `seal`   | Constant declaration                                                    |
| `when`   | Runs a statement if the condition is truthy                             |
| `lest`   | Runs the alternative statement of a `when` when its condition is falsey |
| `augur`  | Evaluates target variable or expression for matching                    |
| `sign`   | Defines literal value to match against target variable                  |
| `fate`   | Fallback block when no cases match                                      |
| `ritual` | Repeats a statement while its condition is truthy (while and for forms) |
| `skip`   | Skips to the next iteration of loop                                     |
| `dispel` | Terminates loop                                                         |
| `reveal` | Evaluates an expression and prints the value                            |
| `spell`  | Declares a function                                                     |
| `yield`  | Returns a value from a function (`nil` if none is given)                |

### Operators

| Operator | Category   | Operands | Associativity | Precedence |
| -------- | ---------- | -------- | ------------- | ---------- |
| `->`     | assignment | binary   | right         | 1          |
| `\|\|`   | logical    | binary   | left          | 2          |
| `&&`     | logical    | binary   | left          | 3          |
| `==`     | comparison | binary   | left          | 4          |
| `!=`     | comparison | binary   | left          | 4          |
| `>`      | comparison | binary   | left          | 5          |
| `<`      | comparison | binary   | left          | 5          |
| `>=`     | comparison | binary   | left          | 5          |
| `<=`     | comparison | binary   | left          | 5          |
| `+`      | arithmetic | binary   | left          | 6          |
| `-`      | arithmetic | binary   | left          | 6          |
| `*`      | arithmetic | binary   | left          | 7          |
| `/`      | arithmetic | binary   | left          | 7          |
| `%`      | arithmetic | binary   | left          | 7          |
| `-`      | arithmetic | unary    | right         | 8          |
| `!`      | logical    | unary    | right         | 8          |

### Literals

| Kind    | Syntax                                          | Produces                        |
| ------- | ----------------------------------------------- | ------------------------------- |
| Number  | `67`, `3.14`, `.5`                              | Integer or floating-point value |
| String  | `hello\n\tworld`, `quote: \"arkana\"` `yes\\no` | String value                    |
| Boolean | `boon`, `bane`                                  | `true` or `false`               |
| Nil     | `nil`                                           | No value                        |

### Identifiers

- Start characters: letters (`A-Z`, `a-z`) or `_`
- Continue characters: letters, digits (`0-9`), or `_`
- Case-sensitive: yes
- Identifiers cannot begin with a digit.
- Keywords are lowercase and are recognized only when the complete lexeme exactly matches a reserved keyword.
- No length limit of identifiers.
- Built-in functions are not keywords, but declaring a global with the same name causes an error.

### Comments

- Line / Block comments: enclosed by opening tag (`/>`) and closing tag (`</`)
- Nesting: not supported

## Whitespace and termination

- Whitespace significant: no
- Statement terminator: semicolon (`;`)
- Block delimiters: braces `{}`
- Grouping delimiters: parentheses `()`

## Token output format

```
Token(type=STRING, lexeme="hello", literal=hello, line=1)
```

- type: the token's 'TokenType' as defined constants and printed in string form by `token.go`.
- lexeme: the source text the token was scanned from, including surrounding text (e.g. a string's lexeme includes quotation marks: `"hello"`, a number's lexeme is just its digits: `123`).
- literal: the token's represented value; strings and numbers are considered literals, operators and punctuation have no value and are considered \<nil>\.
- line: the source line the token started on.

## Grammar

```
program     → declaration* EOF
declaration → varDecl | statement
varDecl     → type IDENTIFIER ( "->" expression )? ";" | "seal" IDENTIFIER "->" expression ";"
type        → "grain" | "dram" | "scroll" | "rune" | "omen"
statement   → revStmt | exprStmt | blockStmt | whenStmt | ritualStmt | spellStmt | yieldStmt
whenStmt    → "when" "(" expression ")" statement ( "lest" statement )?
ritualStmt  → "ritual" "(" expression ")" statement
            | "ritual" "(" ( varDecl | exprStmt | ";" )
              expression? ";"
              expression? ")" statement
blockStmt   → "{" declaration* "}"
revStmt     → "reveal" expression ";"
yieldStmt   → "yield" expression? ";"
exprStmt    → expression ";"
spellStmt   → "spell" IDENTIFIER "(" parameters? ")" blockStmt
parameters  → paramType IDENTIFIER ( "," paramType IDENTIFIER )*
paramType   → "grain" | "dram" | "scroll" | "omen" | "spell" 

expression → assignment
assignment → IDENTIFIER "->" assignment | or
or         → and ( "||" and )*
and        → equality ( "&&" equality )*
equality   → comparison ( ( "==" | "!=" ) comparison )*
comparison → term ( ( ">" | ">=" | "<" | "<=" ) term )*
term       → factor ( ( "+" | "-" ) factor )*
factor     → unary ( ( "*" | "/" | "%" ) unary )*
unary      → ( "!" | "-" ) unary | primary
primary    → NUMBER | STRING | "boon" | "bane" | "nil" | IDENTIFIER | "(" expression ")"

```

## Parse output format

```
(+ 1 2)
```

- Groupings print as: `(group ...)` e.g. `(* (group (+ 2 3)) 4)`
- Numbers print as: whole numbers plainly `4`, numbers with a decimal point keep it `3.12`

## Semantics

### Values and types

| Keyword         | Go type   | Notes                                                                     |
| --------------- | --------- | ------------------------------------------------------------------------- |
| `grain`         | `int`     | -                                                                         |
| `dram`          | `float64` | -                                                                         |
| `scroll`        | `string`  | -                                                                         |
| `omen`          | `bool`    | Holds `boon` (true) or `bane` (false)                                     |
| `nil`           | `nil`     | Fits any declared type.                                                   |
| `rune`          | n/a       | No literal yet, so variables can only hold `nil`.                         |

#### Typing rules

- Fixed type: a variable’s type is set at declaration and cannot change.
- `nil`: assignable to a variable of any type.
- Promotion: `grain → dram` is allowed and converts the value
  - Example: `dram d -> 3`; holds `3.0`.
- Mismatch: `dram → grain` and every other type mismatch is a runtime error (exit 70).

### Value printing

- Numbers: trailing `.0` will be kept as is (e.g `2.0 + 3.0` prints `5.0`);
- Nil: `nil`
- Strings: without quotes (e.g. `“hello world”` prints `hello world`)
- Bools: `boon` / `bane`
- Non-terminating decimals: printed with up to 15 to 17 significant digits, as held by a `float64` (`1 / 3` prints `0.3333333333333333`)
- Overflow: a result outside the 64-bit int range is a runtime error. `9223372036854775807 + 1` fails with `Integer overflow.`

### Truthiness

- Only `bane`, `nil`, and the number `0` are false. Everything else is true, including `""`.
- `!` applies to any type: `!nil` is `boon`, `!bane` is `boon`, `!boon` is `bane`, `!0` is `boon`.
- `&&` / `||` short-circuit and return the deciding operand.

### Operator semantics

- Evaluation order: left operand, then right
- Arithmetic: `- * / %` and unary `-` accept numbers only. Operands are checked before the operation (`checkNumberOperand` for unary, `checkNumberOperands` for binary)
  - `int op int` stays an int for `+ - * %`
  - `int / int` is promoted to a float, (e.g. `5 / 2` is `2.5`); integer division is not implemented yet.
  - `int op float` converts the int to a float (e.g. `1 + 2.5` is `3.5`)
  - `%` takes the sign of the left operand: `5.5 % 2.5` is `0.5` (`5.5 - 2.5*2`), `-5.5 % 2.5` is `-0.5` (`-5.5 - 2.5*(-2)`), `0.5 % 2` is `0.5`.
- `+` on strings: string + string concatenates; mixed types result in an error (e.g. "a" + 1 is an error)
- Comparison: `< <= > >=` accept numbers only and return a boolean. Strings are not comparable.
- Equality across types: values of different types are not equal, (e.g. `1 == "1"` is `bane`). Values are compared by value, not by reference.
  - `1 == 1.0` is `boon`, and `nil == nil` is `boon`.
  - `nil == bane` is `bane`.
  - `0.1 + 0.2 == 0.3` is `bane`. Floats are compared by exact value, and `0.1 + 0.2` could be stored as `0.30000000000000004`, which is not numerically equal to `0.3`.
  - `-0` and `0` are equal

### Scope and bindings

- Paradigm: imperative; bindings are mutable except `seal`.
- Scope: lexical. `{ }` opens a nested scope. Lookup walks outward from the innermost scope and the innermost match wins.
- Declaration: creates a binding in the current scope only and never searches outward. It is legal at top level and inside blocks.
  - `seal` requires an initializer (`seal x;` is a syntax error, exit 65). Its type is inferred and fixed. Reassigning it is a runtime error (exit 70).
- Assignment: updates the nearest binding and never creates one. It is an expression and yields the assigned value. An invalid target is a syntax error (exit 65).
- Redeclaration in the same scope: runtime error (exit 70)
- Uninitialized variable holds: yes (ex. `grain x;` has a value `nil`)
- Shadowing: an inner declaration hides the outer one without changing it. The outer binding is visible again when the block ends.
- Initializer: evaluated before the binding is defined, so an inner `grain x -> x;` reads the outer `x`.
- Undefined name: runtime error (exit 70) on both read and assign.
- Binding time:
  - The type is bound at declaration and can’t change.
  - The value is bound at initialization and rebound on assignment (except `seal`).
  - A name becomes visible after its declaration finishes executing.
- Storage lifetime:
  - Globals have static storage (program lifetime).
  - Block locals are stack-dynamic: storage begins when the declaration executes and ends when the block exits.
  - There is no explicit heap-dynamic storage. The Go map behind the environment doesn’t change what the language promises.

### Control flow and functions

- Conditionals: `when (cond) stmt` runs `stmt` if `cond` is truthy; `lest` supplies the alternative. No `lest` means nothing runs when falsey. `lest when (...)` chains as else-if.
- Logical operators return: the deciding operand. `&&` returns the left if falsey, else the right. `||` returns the left if truthy, else the right. The right side runs only when needed.
- Dangling else binds to: the nearest `when`
- Closure capture of a loop variable: A ritual body block gets fresh locals on every iteration. In the for form, the loop variable is declared once, so all iterations share a single binding, and a spell that captures it sees its latest value.
- Function with no return statement produces: `nil`
- Arity mismatch: runtime error `Expected N arguments but got M.` (exit 70)
- Recursion: a function can call itself, and mutual recursion works because both names exist in the global environment by the time anything is called.
- Maximum call depth: 1000 active calls. Exceeding it is a runtime error (exit 70) at the call's line, `Stack overflow: exceeded the maximum call depth of 1000.`, instead of crashing the host.

## Native functions

| Name   | Arguments   | Returns                               | Notes                                                                                             |
| -------- | ----------- | ------------------------------------------- | --------------------------------------------------------------------------------------------------- |
| `oracle` | 1, `scroll` | one of 20 8-ball replies in scroll (string) | Random; the reply doesn't depend on the question. A non-scroll or blank question is a runtime error |
| `draw`   | 1, `grain`  | `n` number of cards drawn from deck         | Can only accept `grain (int)` between 1 and 22, no other data types allowed                         |
| `scry`   | 1, `scroll` | description of card in scroll (string)      | Only accepts `scroll` as arguments, input must be an exact match of card, lowercase is a mismatch   |

## Errors and diagnostics

Message format:

```
[Line 2] Error: Unexpected character '#'
[Line 1] Error at ';': Expect expression.
[Line 1] Runtime error: Undefined variable 'y'
```

| Failure       | Exit code |
| ------------- | --------- |
| lexical error | 65        |
| syntax error  | 65        |
| runtime error | 70        |

## Testing conventions

| Folder     | Activity  | Mode    | Flag         |
| ---------- | --------- | ------- | ------------ |
| tests/lab1 | Scanner   | sidecar | `--tokenize` |
| tests/lab2 | Parser    | sidecar | `--parse`    |
| tests/lab3 | Evaluator | inline  | `--eval`     |
| tests/lab4 | Context   | inline  | none         |
| tests/lab5 | Functions | inline  | none         |

```
python3 run_tests.py tests/lab1/<file>.arc
python3 run_tests.py tests/lab2/<file>.arc
python3 run_tests.py tests/lab3/<file>.arc
python3 run_tests.py tests/lab4/<file>.arc
python3 run_tests.py tests/lab5/<file>.arc
```

Sample:
```
python3 run_tests.py tests/lab1/invalid.arc
python3 run_tests.py tests/lab2/comments.arc
python3 run_tests.py tests/lab3/grouping.arc
python3 run_tests.py tests/lab4/missing_value.arc
python3 run_tests.py tests/lab5/call_no_args.arc
```

Run locally with:

```bash
curl -sSL https://raw.githubusercontent.com/WhiteLicorice/cmsc-124-harness/v1.1/run_tests.py -o run_tests.py
./build.sh
python3 run_tests.py tests/lab0
python3 run_tests.py tests/lab1
python3 run_tests.py tests/lab2
python3 run_tests.py tests/lab3
python3 run_tests.py tests/lab4
python3 run_tests.py tests/lab5
```

## Sample code

The programs/examples found under the examples folder can be run using the command:

```
./run examples/<file>.arc
./run examples/tarot_reading.arc
```

### Program 1

```
/> A witch brews a potion. Her mana is borrowed inside the spell block. </
seal cauldron -> "Moonbrew";
grain mana -> 10;
dram potency -> 1.5;

reveal cauldron;
reveal mana;

{
  /> a new mana that only exists inside this block </
  grain mana -> 3;
  reveal mana;

  /> no new variable here, so this changes the outer potency </
  potency -> potency * 2;
}

/> the block is over: the outer mana is back, and potency stayed changed </
reveal mana;
reveal potency;
```

#### Output:

```
Moonbrew
10
3
10
3.0
```

### Program 2

```
reveal "\n===== DRAW 1 =====";
reveal draw(1);

reveal "\n===== DRAW 2 =====";
reveal draw(2);

reveal "\n===== DRAW 3 =====";
reveal draw(3);

reveal "\n===== DRAW 5 =====";
reveal draw(5);

reveal "\n===== DRAW 7 =====";
reveal draw(7);

reveal "\n===== DRAW 10 =====";
reveal draw(10);

reveal "\n===== DRAW 12 =====";
reveal draw(12);

reveal scry("The Fool");

/> expected:
The Fool
Upright: innocence, new beginnings, free spirit
Reversed: recklessness, taken advantage of, inconsideration
</
```

#### Output:

```
===== DRAW 1 =====
Strength

===== DRAW 2 =====
Light: Death (reversed)
Shadow: The Hierophant (reversed)

===== DRAW 3 =====
Past: The Hierophant
Present: The Sun (reversed)
Future: The Fool (reversed)

===== DRAW 5 =====
Present: The Magician
Challenge: The Chariot (reversed)
Past: The Moon (reversed)
Future: The Fool (reversed)
Outcome: The Emperor (reversed)

===== DRAW 7 =====
Past: Temperance (reversed)
Present: The Empress (reversed)
Hidden influences: The Fool (reversed)
Obstacles: The Moon (reversed)
Environment: The Star (reversed)
Advice: The Chariot (reversed)
Outcome: Judgement (reversed)

===== DRAW 10 =====
Present: Strength
Challenge: The Fool (reversed)
Foundation: The Empress
Recent past: The Chariot
Crown: The Moon (reversed)
Near future: Judgement (reversed)
Self: The Tower (reversed)
Environment: Justice (reversed)
Hopes and fears: The Devil
Outcome: The Magician

===== DRAW 12 =====
Aries: Judgement (reversed)
Taurus: Wheel of Fortune (reversed)
Gemini: Temperance
Cancer: The Tower
Leo: The Hermit
Virgo: The World
Libra: The Empress
Scorpio: The Magician (reversed)
Sagittarius: The Hanged Man
Capricorn: Death
Aquarius: Strength
Pisces: The Moon (reversed)

The Fool
Upright: innocence, new beginnings, free spirit
Reversed: recklessness, taken advantage of, inconsideration
```

## Design rationale

- Empty or comment-only files are treated as success cases. In the grammar section, `program → declaration* EOF` defines zero or more expressions.
- Semicolon (`;`) as terminator, because it makes the end unambiguous and gives the parser a clear point to resume after a syntax error, while newline rules would need line checks in every binary loop.
- Ints and floats kept as separate kinds, with 2 and 2.0 printing differently.
- Lexical scope since a name resolves by where it is written, not by who called, so you can read a program’s lookups straight from the source.
- Fixed types is observed. A variable declared `grain` can’t silently become a `scroll`, which catches wrong-type assignments at the point they happen. `grain` to `dram` is allowed because it loses nothing and matches the existing int-with-float arithmetic. The cost is an extra check on every declaration and assignment, plus the `nil` exception that makes uninitialized variables work.
- `rune` is declared but can't hold a character yet, because the language has no character literal. Rather than invent one, I left it unfinished.
- Spells are closures: each call to a factory gets its own environment, so two counters from one factory don't share state.
- `draw` returns one joined scroll, because the language has no lists.

## Known limitations

- The REPL parses one line at a time, so a block, `when`, or `ritual` statement must fit on one line.
- `--parse` and `--eval` only accept expressions terminated by `;`.
- `rune` variables can only hold `nil`, since there is no `rune` literal yet.
- `skip`, `dispel`, `augur`, `sign`, and `fate` are reserved but not implemented yet.
- Recursion deeper than 1000 active calls is rejected, even where the Go stack could hold more.

## Changelog

| Activity | What changed in the language                                                                           |
| -------- | ------------------------------------------------------------------------------------------------------ |
| Lab 1    | Established token output format (`TYPE LEXEME LITERAL LINE`)                                           |
| Lab 1    | Changed token output format (`Token(type=TYPE, lexeme=LEXEME, literal=LITERAL, line=LINE)`)            |
| Lab 1    | Added scanner REPL through `./run`                                                                     |
| Lab 2    | Added ; as the expression terminator                                                                   |
| Lab 2    | Edited REPL to now parse and print trees                                                               |
| Lab 3    | Edited REPL to now evaluate                                                                            |
| Lab 4    | Extended grammar to add reveal statements                                                              |
| Lab 4    | ./run <file> now executes programs                                                                     |
| Lab 4    | Added `{ }` blocks with lexical scope and shadowing                                                    |
| Lab 4    | Added identifiers as expressions                                                                       |
| Lab 4    | Added runtime errors for undefined names, redeclaration, type mismatch, and `seal` reassignment        |
| Lab 4    | Added `grain` to `dram` promotion on assignment; any other type mismatch is a runtime error            |
| Lab 4    | Edited REPL to now execute statements, keeps variables across lines, and prints bare expression values |
| Lab 5    | Extended grammar to add when statements                                                                |
| Lab 5    | Added `ritual` while loop: `ritual (condition) statement`                                              |
| Lab 5    | Added `draw` native function: `draw(n)`                                                                |
| Lab 5    | Added `scry` native function: `scry(scroll)`                                                           |
| Lab 5    | Added `oracle` native function: `oracle(scroll)`                                                       |
| Lab 5    | Added the for form of ritual: ritual (init; condition; increment) statement                            |
| Lab 5    | Added omen bool type, so `boon`/`bane` can be stored                                                   |
