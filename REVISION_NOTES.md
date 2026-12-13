# Go Language Mastery — Revision Notes

Concise, high-density reference notes synthesized from verified concepts and completed lessons.

---

## Phase 1: Go Foundations

### Module 1: Introduction, Environment and Go Philosophy

#### `MOD-01-LES-01`: Why Go Exists & Design Philosophy
- **Core Pillars:** Fast compilation, radical syntactic simplicity (25 keywords), production efficiency, native concurrency (M:N scheduler).
- **Execution Model:** Direct Ahead-of-Time (AOT) compilation to standalone native machine binary (no external VM or interpreter required).
- **Memory Model vs. Java/Python:**
  - Goroutine starting stack: ~2 KB (dynamic growth/shrinkage) vs. ~1 MB fixed default OS thread stack in Java/C.
  - 100k goroutines require ~200 MB RAM; 100k OS threads require ~100 GB RAM.
- **Syntactic Rules & Semicolon Insertion:**
  - Lexer automatically inserts semicolons at end of lines based on grammar.
  - Opening brace `{` MUST stay on the same line as declaration (`func main() {`).
  - Unused package imports and unused local variables are compile-time errors.
- **Idiomatic Error Handling:** Errors are values (`val, err := Func()`), not exceptions. Use guard clauses to keep the "happy path" left-aligned (avoid unnecessary `else` blocks).

#### `MOD-01-LES-02`: Go Toolchain Architecture
- **Environment Variables:**
  - `GOROOT`: The Go SDK location containing the standard library source and compiler binaries (analogous to `JAVA_HOME`).
  - `GOPATH`: Central Go workspace containing `pkg/mod` (`GOMODCACHE` for downloaded remote modules) and `bin` (`GOBIN` for installed binaries).
  - `GOCACHE`: Local build cache storing intermediate object files (`.a`). If input hashes match, incremental builds are instantaneous.
- **Execution Lifecycles:**
  - `go run`: Compiles to a temporary directory (`AppData\Local\Temp`), executes immediately, and cleans up on exit. Ideal for local scripting.
  - `go build`: Produces a standalone, statically linked machine executable in the target directory. Ideal for deployments.
  - `go install`: Compiles and copies the binary directly into `$GOBIN` for system-wide execution.
- **Modern Go vs. Old GOPATH:** Code lives anywhere with a `go.mod` file. No need to work inside `$GOPATH/src`.

#### `MOD-01-LES-03`: Anatomy of a Go Program
- **Source Layout:** 1) `package <name>`, 2) `import (...)`, 3) Package-level state, 4) Functions and types.
- **`package main` & `func main()`:** Marks a standalone executable. `main()` takes no parameters and returns no values. Exit codes set via `os.Exit(code)`.
- **Initialization Lifecycle:**
  1. Package constants and variables initialized in dependency order.
  2. All `init()` functions execute sequentially in definition order.
  3. `main.main()` is invoked on the main goroutine.
  4. Process terminates immediately when `main()` exits.
- **Command-Line Arguments (`os.Args`):**
  - `os.Args[0]` is the program binary name/path.
  - `os.Args[1:]` are user-provided arguments. Always check `len(os.Args)` to prevent index out of range panics.
- **Formatted Printing (`fmt.Printf`):**
  - `%s`: string, `%d`: base-10 integer, `%f` / `%.2f`: float, `%v`: default representation, `%T`: type representation.
  - Semicolon insertion rule requires opening `{` on the same line as statements.

#### `MOD-01-LES-04`: Essential Go CLI Tooling
- **`go doc`:** Terminal documentation engine. Extracts comments directly from source code ASTs in GOROOT and GOPATH without requiring an internet connection or browser.
- **`gofmt`:** Canonical in-place code formatter (`gofmt -w .`). Uses tabs for indentation, spaces for alignment. Eliminates all styling debates and establishes universal codebase consistency.
- **`go vet`:** Built-in static analysis tool (`go vet ./...`). Analyzes code for semantic defects that compile successfully but are probable bugs (e.g. format verb mismatches like `%s` with an integer, unreachable code, flawed mutex copies).
- **Linker Flags (`-ldflags`):**
  - Compile-time variable injection: `-ldflags="-X <package>.<variable>=<value>"`.
  - Binary size optimization: `-ldflags="-s -w"` strips symbol tables (`-s`) and DWARF debug info (`-w`), reducing binary size by ~25-35%.

#### `MOD-01-LES-05`: Modules and Dependencies
- **Go Module:** A collection of packages with a root `go.mod`. The module path serves as the root prefix for all internal package imports.
- **`go.mod` vs `go.sum`:**
  - `go.mod`: Human-readable dependency declarations and targeted Go language version.
  - `go.sum`: Cryptographic SHA-256 hash database verifying downloaded dependencies against tampering. Never edit manually.
- **Minimal Version Selection (MVS):** Go selects the *minimum* version that satisfies all requirement constraints, guaranteeing deterministic, reproducible builds without unexpected breaking changes.
- **Hygiene (`go mod tidy`):** Automatically adds required imports to `go.mod`, removes unused dependencies, and prunes checksums.

#### `MOD-01-PROJ`: Milestone 1 — System Information CLI
- **Synthesis:** Demonstrates integration of `init()` pre-checks, defensive argument parsing (`os.Args`), formatted standard I/O (`fmt.Printf`), robust standard library error handling (`if err != nil`), idiomatic function exit with `return` and non-zero exit with `os.Exit(1)`, and compile-time version injection via `-ldflags`.

---

### Module 2: Variables, Constants and Primitive Data Types

#### `MOD-02-LES-01`: Lexical Structure, Identifiers, and Literals
- **The 25 Keywords:** Radical simplicity. No `class`, `public`/`private`, `try`/`catch`, `extends`, `while`, or `throw`.
- **Visibility by Capitalization:**
  - Starts with Uppercase (`A-Z`): Exported (Public to external packages).
  - Starts with lowercase (`a-z` or `_`): Unexported (Private to current package).
- **Numeric Literals & Digit Separators:** Underscores (`1_000_000`) improve human readability and are completely stripped by the lexer with zero binary/runtime impact. Supports `0b` (binary), `0o` (octal), `0x` (hex).
- **String Literals:**
  - Interpreted (`"..."`): Processes escape characters (`\n`, `\t`).
  - Raw (`` `...` ``): Backticks preserve newlines, spaces, and backslashes verbatim. Ideal for regex, SQL, and Windows paths without escape sequences.
- **Semicolon Insertion & Trailing Commas:** A semicolon is automatically injected after identifiers, literals, `return`, `++`, `)`, `]`, and `}`. Multiline slice/struct literals require a trailing comma before the newline/closing brace to prevent illegal semicolon insertion.

#### `MOD-02-LES-02`: Variable Declarations, Zero Values, and Shadowing
- **Declaration Forms:**
  - `var name Type`: Package-level or local zero-value declaration.
  - `name := value`: Short declaration, valid *only* inside functions.
  - Factored `var (...)`: Idiomatic for grouped package-level state.
- **Zero Value Guarantee:** Variables are always safe upon allocation (int: `0`, float: `0.0`, bool: `false`, string: `""`, pointer/interface/slice/map: `nil`). Uninitialized memory bugs cannot exist.
- **Atomic Multiple Assignment:** `a, b = b, a` swaps values in a single statement without temporary variables.
- **Re-declaration with `:=`:** Allowed only if at least one variable on the left side is newly declared in the current scope.
- **Variable Shadowing Trap:** Using `:=` inside an inner block `{ ... }` creates a new variable that shadows the outer one with the same name. To update an outer variable, use `=` instead of `:=`.
- **Blank Identifier (`_`):** Write-only anonymous placeholder to discard unwanted return values without triggering "unused variable" compile errors.

#### `MOD-02-LES-03`: Constants and the iota Enumerator
- **Compile-Time Exclusivity:** Constants exist strictly at compile time; they have zero runtime memory allocation and are inlined directly into machine instructions.
- **Untyped Constants:** Numeric constants are untyped by default with at least 256 bits of precision. They can be assigned directly to different numeric types (`int32`, `int64`, `float64`) without explicit type conversions.
- **The `iota` Predeclared Identifier:**
  - Resets to `0` whenever `const` appears.
  - Increments by `1` per line in a `const` block.
  - Successive lines implicitly repeat the previous line's expression if omitted.
  - Idiom: Use `_ = iota` or `Unknown = iota` so `0` represents an uninitialized or sentinel state rather than a valid domain value.
- **Constant Restrictions:** Function calls (e.g. `os.Getpid()`, `time.Now()`) cannot be assigned to constants because they cannot be resolved at compile time.

#### `MOD-02-LES-04`: Primitive Numeric Types & Overflow
- **Integer Taxonomy:**
  - Fixed-size signed: `int8`, `int16`, `int32`, `int64`.
  - Fixed-size unsigned: `uint8` (`byte`), `uint16`, `uint32`, `uint64`.
  - Architecture-dependent: `int` and `uint` (32-bit on 32-bit CPU, 64-bit on 64-bit CPU).
- **Zero Implicit Conversion Rule:** Go *never* implicitly promotes or casts types. Even `int` and `int64` are distinct types on 64-bit machines; explicit conversion (`int64(x)`) is required to guarantee cross-architecture portability (e.g. 32-bit ARM).
- **Overflow Mechanics:**
  - Compile time: Assigning out-of-bounds constants to a typed variable fails compilation immediately.
  - Runtime: Arithmetic wraps around silently using two's complement arithmetic (`uint8(255) + 1 == 0`, `int16(32767) + 1 == -32768`).
- **Floating-Point Imprecision:** IEEE 754 floats cannot precisely represent certain base-10 fractions (e.g. `0.1 + 0.2 != 0.3`). Never use `float32` or `float64` for money; use integer cents/units stored in `int64`.

#### `MOD-02-LES-05`: Characters and Memory Primitives
- **`byte`:** Built-in alias for `uint8` (1 byte). Used for raw binary streams, network packets, and ASCII data.
- **`rune`:** Built-in alias for `int32` (4 bytes). Represents a single 32-bit Unicode code point (can represent any character, kanji, or emoji without surrogate pairs).
- **Literals:**
  - Single quotes (`'A'`, `'🎯'`): Character/rune literal (integer code point).
  - Double quotes (`"A"`): String literal (read-only UTF-8 byte slice).
- **The `len()` Trap:** In Go, `len(string)` returns the total count of **bytes**, not characters. Multi-byte characters take 2-4 bytes in UTF-8 (`'🚀'` takes 4 bytes, `'世'` takes 3 bytes). To count Unicode characters, use `unicode/utf8.RuneCountInString(s)`.
- **`uintptr`:** Unsigned integer sized to hold an uninterpreted memory address (8 bytes on 64-bit systems). Used strictly for low-level systems and unsafe pointer arithmetic.

#### `MOD-02-LES-06`: Defined Types vs. Type Aliases
- **Defined Types (`type Name UnderlyingType`):** Creates a brand-new, distinct type with zero runtime memory overhead. The compiler strictly forbids mixing distinct defined types (e.g. `USD` vs `EUR`) even if they share the exact same underlying type (`int64`), preventing domain unit errors at compile time. Explicit conversion is required.
- **Type Aliases (`type Name = ExistingType`):** Notice the `=` sign. Creates an identical synonym/alias for an existing type without creating a new type. Fully interchangeable with the original type without any conversion (e.g., `byte = uint8`, `rune = int32`, `any = interface{}`). Primarily used for large-scale package refactoring.

#### `MOD-02-LES-07`: Operators, Precedence, and Built-In Functions
- **Operator Precedence (5 Levels):** Level 5 (Highest): `*`, `/`, `%`, `<<`, `>>`, `&`, `&^`. Level 4: `+`, `-`, `|`, `^`. Level 3: `==`, `!=`, `<`, `<=`, `>`, `>=`. Level 2: `&&`. Level 1 (Lowest): `||`.
- **Statements vs Expressions:** `++` and `--` are post-fix statements, *not* expressions. They cannot be assigned to variables (`y = x++` is invalid) or passed into functions (`println(x++)` is invalid). No prefix `++x` exists.
- **Bit Clear Operator (`&^`):** `x &^ y` sets bits in `x` to `0` where corresponding bits in `y` are `1`. Native replacement for `x & (~y)` in C/Java. Compound assignment supported: `x &^= mask`.
- **Division Truncation:** Integer division truncates towards zero (`-9 / 2 == -4`), unlike Python's floor division (`-9 // 2 == -5`).
- **Modern Built-Ins:** `min(...)` and `max(...)` (Go 1.21+) take arbitrary comparable arguments. `len(...)` returns byte count for strings or element count for slices/maps/arrays.

---

### Module 3: Control Flow

#### `MOD-03-LES-01`: If, Else, and Initialization Statements
- **Strict Boolean Requirement:** Conditions must evaluate strictly to type `bool`. No "truthy" or "falsy" values (e.g. `if count` or `if len(items)` will fail to compile; explicit comparisons like `if count > 0` are mandatory).
- **If-with-Initialization (`if init; condition { ... }`):** Declares variables with scope restricted strictly to the `if`, `else if`, and `else` blocks. Variables do not leak into the enclosing function scope.
- **Line of Sight (Guard Clauses):** Idiomatic Go avoids nested `if/else` ladders by checking error/rejection conditions early and returning (`return`), leaving the normal "happy path" un-nested and aligned to the left margin.
- **Short-Circuit Evaluation:** In `A && B`, if `A` is false, `B` is never evaluated. In `A || B`, if `A` is true, `B` is never evaluated. Allows safe defensive checks (e.g. `divisor != 0 && (10/divisor) > 1`).
- **Syntax Rules:** Parentheses around conditions are forbidden/unidiomatic; curly braces `{ ... }` are mandatory even for single-statement bodies.

#### `MOD-03-LES-02`: Switch Statements
- **Automatic Break:** Cases break automatically. No `break;` is needed at the end of each case. Eliminates accidental fallthrough bugs common in C and Java.
- **Multiple Matches:** Match multiple values per case separated by commas: `case 200, 201, 204:`.
- **Tagless Switch:** `switch { case condition1: ... case condition2: ... }` defaults to `switch true`. Clean, idiomatic replacement for long `if-else-if` chains.
- **Switch with Initialization:** `switch x := fn(); x { ... }` scopes variables exclusively to the switch block.
- **Fallthrough Invariant:** `fallthrough` transfers control to the next case *without* checking that case's condition. Rarely used; prefer comma-separated lists.

#### `MOD-03-LES-03`: All Forms of for Loops
- **Only One Looping Keyword:** Go completely omits `while` and `do-while`. `for` is the universal looping construct.
- **Three Core Forms:**
  - 3-Component: `for init; condition; post { ... }` (classic counter loop).
  - Single-condition: `for condition { ... }` (Go's `while` equivalent).
  - Infinite: `for { ... }` (unconditional loop, exited via `break`, `return`, or `panic`).
- **Loop Flow Control:** `break` terminates the innermost loop; `continue` skips the remainder of the iteration and proceeds to post-statement/condition evaluation.
- **Multiple Variables in Header:** Multiple variables are declared via `left, right := 0, n` and updated via atomic multi-assignment `left, right = left+1, right-1`. Post-statements cannot use `left++, right--` because `++` is a statement, not an expression.

#### `MOD-03-LES-04`: Range Semantics and Iteration
- **Integer Ranging (Go 1.22+):** `for i := range n` iterates from `0` up to `n-1` without manual 3-component setup.
- **Value is a Copy Rule:** Ranging over a slice (`for _, v := range slice`) assigns a local copy of each element to `v`. Modifying `v` does NOT modify the slice. To mutate elements in place, index directly: `slice[i] = ...`.
- **String Ranging (Runes vs. Bytes):** Iterating a string with `range` automatically decodes UTF-8 into 32-bit `rune` values. The first variable is the *byte offset*, which skips ahead by 2, 3, or 4 bytes for multi-byte Unicode characters (e.g. kanji, emojis).
- **Blank Identifier (`_`):** Discard unneeded index with `for _, v := range s`, or discard value by omitting the second variable: `for i := range s`.
- **Modern Scoping (Go 1.22+):** Loop variables are freshly allocated per iteration, eliminating the historic closure/goroutine capture bug.

#### `MOD-03-LES-05`: Labels, Goto, and Unreachable Code
- **Labeled Break/Continue:** Prefixing a statement with a label (`Label: for ...`) enables multi-level loop termination via `break Label` or iteration advance via `continue Label`.
- **The Switch-Inside-Loop Trap:** A bare `break` inside a switch case only breaks the switch, *not* the enclosing loop. To break the outer loop from within a switch case, use a labeled break (`break LoopLabel`).
- **Goto Restrictions:** `goto` is restricted to the same function and strictly prohibited from jumping over variable declarations (preventing uninitialized variables).
- **Unreachable Code:** The compiler enforces fatal errors for code positioned after terminating statements (`return`, `panic`, infinite `for`, `goto`).














