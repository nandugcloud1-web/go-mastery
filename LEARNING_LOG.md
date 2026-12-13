# Go Language Mastery — Learning Log & Experiments

This file records technical discoveries, compiler behavior observations, benchmark findings, and runtime experiments conducted throughout the course.

---

## Workspace Initialization Log

- **Date:** 2026-11-22
- **Go Version:** `go1.27.2 windows/amd64`
- **Compiler Architecture:** `windows/amd64`
- **CGO Status:** `CGO_ENABLED=0` (pure Go compilation)
- **Toolchain Setting:** `GOTOOLCHAIN=auto`
- **Action:** Created root module `go-mastery` and initialized structured course files (`README.md`, `CURRICULUM.md`, `PROGRESS.md`, `SPEC_COVERAGE.md`, `REVISION_NOTES.md`).
- **Initial Verification:** Toolchain verified with `go version` and `go env`.

---

## Lesson 1 Log: MOD-01-LES-01

- **Date:** 2026-11-22
- **Topic:** Why Go exists, design philosophy, Java & Python comparisons.
- **Executed Code:** [exercises/01-environment/lesson-01-why-go/main.go](C:/Users/HCR867/Documents/Learn/go-mastery/exercises/01-environment/lesson-01-why-go/main.go)
- **Observations:**
  - `runtime.GOMAXPROCS(0)` correctly queried process parallelism (22 on host).
  - Clean compilation and execution confirmed.
  - Semicolon insertion rule and brace placement analyzed.

---

## Lesson 2 Log: MOD-01-LES-02

- **Date:** 2026-11-22
- **Topic:** Toolchain architecture, compilation, linking, GOROOT, GOPATH, and GOCACHE.
- **Executed Code:** [lessons/01-environment/lesson-02-toolchain/main.go](C:/Users/HCR867/Documents/Learn/go-mastery/lessons/01-environment/lesson-02-toolchain/main.go)
- **Observations:**
  - `go run` produces binaries in `AppData\Local\Temp\go-build...`.
  - `go build` produces standalone `.exe` directly in the project directory.
  - Build caching (`GOCACHE`) verified: repeated builds bypass recompilation via content hash matching.

---

## Lesson 3 Log: MOD-01-LES-03

- **Date:** 2026-11-22
- **Topic:** Anatomy of a Go Program: packages, imports, init(), main(), os.Args, fmt verbs.
- **Executed Code:** [exercises/01-environment/lesson-03-anatomy/main.go](C:/Users/HCR867/Documents/Learn/go-mastery/exercises/01-environment/lesson-03-anatomy/main.go)
- **Observations:**
  - `init()` executed before `main()` regardless of position in file.
  - `os.Args` bounds checking (`len(os.Args) > 1`) verified safe execution.
  - Semicolon insertion and unused import constraints re-verified in exercise debugging.

---

## Lesson 4 Log: MOD-01-LES-04

- **Date:** 2026-11-22
- **Topic:** Developer Tooling: go doc, gofmt, go vet, and compilation ldflags.
- **Executed Code:** [exercises/01-environment/lesson-04-tooling/main.go](C:/Users/HCR867/Documents/Learn/go-mastery/exercises/01-environment/lesson-04-tooling/main.go)
- **Observations:**
  - `gofmt -w` automatically repaired inconsistent whitespace and indentation in-place.
  - `go vet` flagged integer/string `%s` formatting defect before runtime.
  - `-ldflags="-X main.Version=..."` dynamically injected build metadata without editing source code.

---

## Lesson 5 Log: MOD-01-LES-05

- **Date:** 2026-11-23
- **Topic:** Go Modules and Dependencies: go.mod, go.sum, Minimal Version Selection (MVS), and package boundaries.
- **Executed Code:** [exercises/01-environment/lesson-05-modules/main.go](C:/Users/HCR867/Documents/Learn/go-mastery/exercises/01-environment/lesson-05-modules/main.go)
- **Observations:**
  - Running a bare file vs. package path demonstrated module context embedding via `runtime/debug.ReadBuildInfo()`.
  - MVS deterministic selection mechanics verified.
  - `go mod tidy` checked: root manifest clean and standardized.

---

## Milestone 1 Log: MOD-01-PROJ

- **Date:** 2026-11-23
- **Project:** Portable System Information CLI (`sysinfo`).
- **Executed Code:** [projects/01-sysinfo-cli/main.go](C:/Users/HCR867/Documents/Learn/go-mastery/projects/01-sysinfo-cli/main.go)
- **Observations:**
  - Full CLI flag parsing (`--help`, `--version`, `--summary`) tested and passed.
  - Robust defensive programming: bounds checking on `os.Args` and graceful fallbacks for `os.Hostname()` and `os.Getwd()`.
  - Binary compilation verified with stripped symbols and dynamic build version injection (`v1.0.0`).
  - `go vet` passed with 0 warnings.

---

## Lesson 6 Log: MOD-02-LES-01

- **Date:** 2026-11-23
- **Topic:** Lexical Elements, Identifiers, Keywords, Literals, and Semicolon Rules.
- **Executed Code:** [exercises/02-language-fundamentals/lesson-01-lexical-structure/main.go](C:/Users/HCR867/Documents/Learn/go-mastery/exercises/02-language-fundamentals/lesson-01-lexical-structure/main.go)
- **Observations:**
  - Capitalization rule for package visibility verified.
  - Raw strings vs. interpreted strings tested.
  - Semicolon insertion rules and requirement for trailing commas in multiline literals analyzed.

---

## Lesson 7 Log: MOD-02-LES-02

- **Date:** 2026-11-23
- **Topic:** Variable Declarations, Zero Values, Shadowing, and Atomic Swaps.
- **Executed Code:** [exercises/02-language-fundamentals/lesson-02-variables/main.go](C:/Users/HCR867/Documents/Learn/go-mastery/exercises/02-language-fundamentals/lesson-02-variables/main.go)
- **Observations:**
  - Zero value guarantee confirmed for int (0), float64 (0.00), bool (false), and string ("").
  - Atomic swap `alpha, beta = beta, alpha` verified without temporary variables.
  - Variable shadowing defect resolved by replacing `:=` with `=` inside inner block.

---

## Lesson 8 Log: MOD-02-LES-03

- **Date:** 2026-11-23
- **Topic:** Constants, Untyped Constants, Compile-Time Precision, and iota Enums.
- **Executed Code:** [exercises/02-language-fundamentals/lesson-03-constants/main.go](C:/Users/HCR867/Documents/Learn/go-mastery/exercises/02-language-fundamentals/lesson-03-constants/main.go)
- **Observations:**
  - Untyped numeric constant `5000` assigned directly to `int32`, `int64`, and `float64` without explicit conversion.
  - `iota` enum verified: sequential constants starting at `0` for `LogLevelUnknown`.
  - Compile-time constraint verified: runtime function calls are invalid in constant declarations.

---

## Lesson 9 Log: MOD-02-LES-04

- **Date:** 2026-11-24
- **Topic:** Numeric Types, Explicit Conversions, Runtime Wraparound, and Float Imprecision.
- **Executed Code:** [exercises/02-language-fundamentals/lesson-04-numeric-types/main.go](C:/Users/HCR867/Documents/Learn/go-mastery/exercises/02-language-fundamentals/lesson-04-numeric-types/main.go)
- **Observations:**
  - `totalProcessed - int64(batchSize)` confirmed explicit conversion requirement.
  - Two's complement wraparound verified: `uint8(255) + 1 = 0`, `int16(32767) + 1 = -32768`.
  - IEEE 754 imprecision observed: `0.1 + 0.2 = 0.30000000000000004` (false); integer cents addition `10 + 20 == 30` (true).

---

## Lesson 10 Log: MOD-02-LES-05

- **Date:** 2026-11-24
- **Topic:** Characters, Runes, UTF-8 Encoding, and Memory Primitives.
- **Executed Code:** [exercises/02-language-fundamentals/lesson-05-characters-memory/main.go](C:/Users/HCR867/Documents/Learn/go-mastery/exercises/02-language-fundamentals/lesson-05-characters-memory/main.go)
- **Observations:**
  - `byte` verified as 1 byte (`'Z'` = 90); `rune` verified as 4 bytes (`'🎯'` = 127919).
  - Multi-byte UTF-8 string length tested: `len("Go 🚀 语言")` = 14 bytes, while `utf8.RuneCountInString("Go 🚀 语言")` = 7 Unicode characters.
  - Character literal (`'A'`) vs. string literal (`"A"`) type distinction confirmed.

---

## Lesson 11 Log: MOD-02-LES-06

- **Date:** 2026-11-24
- **Topic:** Defined Types vs. Type Aliases, Underlying Types, and Domain Safety.
- **Executed Code:** [exercises/02-language-fundamentals/lesson-06-defined-types/main.go](C:/Users/HCR867/Documents/Learn/go-mastery/exercises/02-language-fundamentals/lesson-06-defined-types/main.go)
- **Observations:**
  - Defined types `type USD int64` and `type EUR int64` prevented accidental currency addition at compile time.
  - Conversion between defined types sharing underlying `int64` verified: `USD(invoiceEUR * 110 / 100)`.
  - Type alias syntax confirmed: `type OrderID = string` (with `=`) is a synonym interchangeable with `string`, whereas `type OrderID string` (without `=`) creates a distinct defined type.

---

## Lesson 12 Log: MOD-02-LES-07

- **Date:** 2026-11-24
- **Topic:** Operators, Precedence, Bitwise Bit Clear (&^), Increment Invariant, and Built-Ins.
- **Executed Code:** [exercises/02-language-fundamentals/lesson-07-operators/main.go](C:/Users/HCR867/Documents/Learn/go-mastery/exercises/02-language-fundamentals/lesson-07-operators/main.go)
- **Observations:**
  - `counter++` and `counter--` verified as standalone statements.
  - Operator precedence validated: `10 + 5*2` evaluates to 20 (multiplication before addition).
  - Bit clear compound assignment `userPerms &^= AdminPermission` cleanly cleared bit 2 (0b0100) from 0b0111 -> 0b0011.
  - Built-in `min` and `max` evaluated without external dependencies.

---

## Lesson 13 Log: MOD-03-LES-01

- **Date:** 2026-11-29
- **Topic:** Control Flow: If, Else, Strict Boolean Conditions, If-With-Initialization, and Line of Sight.
- **Executed Code:** [exercises/03-control-flow/lesson-01-if-init/main.go](C:/Users/HCR867/Documents/Learn/go-mastery/exercises/03-control-flow/lesson-01-if-init/main.go)
- **Observations:**
  - `if dir, err := os.Getwd(); err != nil` confirmed proper variable scoping to the conditional block.
  - Boundary condition bug (`items < 0` vs `items <= 0`) resolved, demonstrating careful edge case checking.
  - Refactoring of nested pyramid logic into early return guard clauses verified.

---

## Lesson 14 Log: MOD-03-LES-02

- **Date:** 2026-11-29
- **Topic:** Control Flow: Expression Switches, Multi-Value Cases, Tagless Switches, and Fallthrough.
- **Executed Code:** [exercises/03-control-flow/lesson-02-switch/main.go](C:/Users/HCR867/Documents/Learn/go-mastery/exercises/03-control-flow/lesson-02-switch/main.go)
- **Observations:**
  - Expression switch with comma-separated matching executed cleanly (`case 200, 201, 204:`).
  - Tagless switch evaluated complex composite boolean expressions in top-down priority order.
  - Automatic break confirmed: no fallthrough occurred without the explicit `fallthrough` keyword.

---

## Lesson 15 Log: MOD-03-LES-03

- **Date:** 2026-11-29
- **Topic:** Control Flow: All Forms of for Loops (3-Component, While-style, Infinite, Header Variables).
- **Executed Code:** [exercises/03-control-flow/lesson-03-for-loops/main.go](C:/Users/HCR867/Documents/Learn/go-mastery/exercises/03-control-flow/lesson-03-for-loops/main.go)
- **Observations:**
  - `for i := 1; i <= upTo; i++` 3-component counter loop verified.
  - `for n != 1` single-condition while loop executed Collatz conjecture algorithm.
  - `for { ... }` infinite loop cleanly exited via break upon reaching target attempt / maxRetries thresholds.
  - Statement invariant re-verified: `i++, j--` in loop header is illegal; multi-assignment `i, j = i+1, j-1` is required.

---

## Lesson 16 Log: MOD-03-LES-04

- **Date:** 2026-11-29
- **Topic:** Control Flow: Range Semantics, Integer Range, Value-Copy Rule, and UTF-8 Byte Offsets.
- **Executed Code:** [exercises/03-control-flow/lesson-04-range/main.go](C:/Users/HCR867/Documents/Learn/go-mastery/exercises/03-control-flow/lesson-04-range/main.go)
- **Observations:**
  - Modern Go 1.22+ `for i := range n` integer range verified with countdown calculation.
  - Value-copy rule confirmed: direct indexing (`prices[i] = ...`) required to mutate slice elements in place.
  - Multi-byte UTF-8 string range verified: byte offset jumps based on character encoding size (ASCII 1 byte vs. 4-byte emoji `'🎯'` at byte offset 3).

---

## Lesson 17 Log: MOD-03-LES-05

- **Date:** 2026-11-29
- **Topic:** Control Flow: Labels, Labeled Break/Continue, Switch Trap, and Goto Scope Constraints.
- **Executed Code:** [exercises/03-control-flow/lesson-05-labels-goto/main.go](C:/Users/HCR867/Documents/Learn/go-mastery/exercises/03-control-flow/lesson-05-labels-goto/main.go)
- **Observations:**
  - Labeled break `break foundTarget` successfully exited 2D matrix search upon finding target 55.
  - Labeled break `break Stream` broke enclosing `for` loop from within a `switch` statement upon receiving "ERROR".
  - Goto scoping rule validated: jumping over variable declarations is forbidden by the compiler.


















