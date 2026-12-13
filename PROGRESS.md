# Go Language Mastery — Progress Tracker

- **Active Go Version:** `go1.27.2 windows/amd64`
- **Module Language Version:** `go 1.27.2`
- **Current Status:** In progress
- **Current Module:** `Module 7: Maps`
- **Current Lesson:** `MOD-07-LES-04: Map concurrency restrictions, read/write race detection, and the maps package`
- **Next Recommended Action:** Study MOD-07-LES-04 or resolve skipped exercises via REVISIT_EXERCISE.

---

## Status Legend

- **Not started**: Topic has not been reached.
- **In progress**: Currently studying or working through exercises.
- **Practiced**: Completed exercises; awaiting formal review/verification.
- **Needs revision**: Concepts or exercises need revisiting.
- **Skipped**: Lesson theory covered; exercises and knowledge verification deferred via `SKIP_NEXT` (`0 / n` completed).
- **Mastered**: Independently verified through code review, Socratic inquiry, and tests.

---

## Progress Overview

| Phase | Modules | Status | Mastery |
|---|---|---|---|
| **Phase 1: Go Foundations** | Mod 1 – 4 | Completed (Backlog) | 19 Mastered / 6 Skipped |
| **Phase 2: Data Structures, Memory and Types** | Mod 5 – 12 | In progress | 0 Mastered / 12 Skipped / 37 Lessons |
| **Phase 3: Error Handling and Software Organization** | Mod 13 – 14 | Not started | 0 / 9 Lessons |
| **Phase 4: Standard Library Mastery** | Mod 15 – 17 | Not started | 0 / 11 Lessons |
| **Phase 5: Concurrency and Parallelism** | Mod 18 – 23 | Not started | 0 / 23 Lessons |
| **Phase 6: Testing, Debugging and Engineering Tools** | Mod 24 – 25 | Not started | 0 / 10 Lessons |
| **Phase 7: Advanced Go Internals and Performance** | Mod 26 – 28 | Not started | 0 / 13 Lessons |
| **Phase 8: Production Go Engineering** | Mod 29A – 29G | Not started | 0 / 7 Submodules |
| **Phase 9: Capstone and Mastery Verification** | Mod 30 | Not started | 0 / 2 Milestones |

---

## Module 1 Detail Tracker

| Lesson ID | Topic | Status | Exercises Completed | Notes / Observations |
|---|---|---|---|---|
| `MOD-01-LES-01` | Why Go exists, design philosophy, Java & Python comparisons | **Mastered** | 2 / 2 | Exercises 1 & 2 completed, concepts verified. |
| `MOD-01-LES-02` | Go toolchain architecture, compilation, linking, GOROOT/GOPATH | **Mastered** | 3 / 3 | Drills 1-3 verified; environment & cache mechanics mastered. |
| `MOD-01-LES-03` | Anatomy of a Go program: `package main`, imports, `func main()` | **Mastered** | 3 / 3 | Args inspection, lifecycle order, and formatting verified. |
| `MOD-01-LES-04` | Essential Go CLI tooling: `run`, `build`, `install`, `doc`, `fmt` | **Mastered** | 3 / 3 | go doc, gofmt in-place, and go vet verification complete. |
| `MOD-01-LES-05` | Modules and dependencies: `go mod init`, `go.mod` | **Mastered** | 3 / 3 | Module boundaries, checksums, and MVS verified. |
| `MOD-01-PROJ` | Milestone 1: Portable System Information CLI tool | **Mastered** | 1 / 1 | Completed: robust CLI with help, version, and full summary. |

---

## Module 2 Detail Tracker

| Lesson ID | Topic | Status | Exercises Completed | Notes / Observations |
|---|---|---|---|---|
| `MOD-02-LES-01` | Lexical structure, identifiers, comments, semicolon rules | **Mastered** | 3 / 3 | 25 keywords, visibility, literals & semicolon rules verified. |
| `MOD-02-LES-02` | Variable declarations: var, short (:=), scope, zero values | **Mastered** | 3 / 3 | Zero values, atomic swap, and shadowing fix verified. |
| `MOD-02-LES-03` | Constants, untyped constants, constant arithmetic, iota | **Mastered** | 3 / 3 | Untyped flexibility, iota enums, and compile-time rules verified. |
| `MOD-02-LES-04` | Numeric types: int, uint, floats, overflow, underflow | **Mastered** | 4 / 4 | Explicit conversions, runtime wraparound, and float vs. cents verified. |
| `MOD-02-LES-05` | Characters & memory: byte, rune, uintptr, type conversion | **Mastered** | 3 / 3 | Bytes, Unicode runes, len() vs RuneCount verified. |
| `MOD-02-LES-06` | Defined types vs. type aliases (type Meter float64) | **Mastered** | 3 / 3 | Defined types vs. type aliases (=) verified. |
| `MOD-02-LES-07` | Operators, precedence, associativity, built-in functions | **Mastered** | 4 / 4 | Precedence, statements (++), bit-clear (&^=), min/max verified. |
| `MOD-02-PROJ` | Milestone 2: Financial calculation and validation engine | **Mastered** | 1 / 1 | Completed: robust fintech engine with bitmasks and exact cents math. |

---

## Module 3 Detail Tracker

| Lesson ID | Topic | Status | Exercises Completed | Notes / Observations |
|---|---|---|---|---|
| `MOD-03-LES-01` | if, else and initialization statements | **Mastered** | 3 / 3 | Guard clauses, scope restriction, line-of-sight. |
| `MOD-03-LES-02` | Expression switches and tagless switches | **Mastered** | 3 / 3 | Multi-value cases, tagless conditionals, fallthrough. |
| `MOD-03-LES-03` | All forms of for loops | **Mastered** | 4 / 4 | 3-component, while-style, infinite, and control flags. |
| `MOD-03-LES-04` | range semantics and iteration | **Mastered** | 4 / 4 | Value copying, Go 1.22+ loop vars, integer range. |
| `MOD-03-LES-05` | break, continue, labels, goto, and unreachable code | **Mastered** | 3 / 3 | Labeled control flow, goto rules, unreachable code. |

---

## Module 4 Detail Tracker

| Lesson ID | Topic | Status | Exercises Completed | Notes / Observations |
|---|---|---|---|---|
| `MOD-04-LES-01` | Function declarations, parameters, multiple return values | **Skipped** | 0 / 3 | Skipped by command (pending exercise & verification). |
| `MOD-04-LES-02` | Named return values, naked returns, variable shadowing | **Skipped** | 0 / 3 | Skipped by command (pending exercise & verification). |
| `MOD-04-LES-03` | Pass-by-value semantics and memory copying | **Skipped** | 0 / 3 | Skipped by command (pending exercise & verification). |
| `MOD-04-LES-04` | Variadic functions and slice conversion | **Skipped** | 0 / 3 | Skipped by command (pending exercise & verification). |
| `MOD-04-LES-05` | First-class functions, closures, and captured state | **Skipped** | 0 / 3 | Skipped by command (pending exercise & verification). |
| `MOD-04-LES-06` | Defer fundamentals, execution order, argument evaluation | **Skipped** | 0 / 3 | Skipped by command (pending exercise & verification). |

---

## Module 5 Detail Tracker

| Lesson ID | Topic | Status | Exercises Completed | Notes / Observations |
|---|---|---|---|---|
| `MOD-05-LES-01` | Arrays: fixed-size type identity, memory layout, value semantics | **Skipped** | 0 / 3 | Skipped by command (pending exercise & verification). |
| `MOD-05-LES-02` | Slice anatomy: slice header (Data, Len, Cap) and backing arrays | **Skipped** | 0 / 3 | Skipped by command (pending exercise & verification). |
| `MOD-05-LES-03` | Dynamic growth: append, capacity expansion mechanics, reallocations | **Skipped** | 0 / 3 | Built-in append, growth algorithm, reallocation, detachment trap. |
| `MOD-05-LES-04` | Slicing operations, subslice memory retention, full slice expressions | **Skipped** | 0 / 3 | Slicing expressions, memory retention leak, full slice expressions [low:high:max]. |
| `MOD-05-LES-05` | Slice manipulation: copy, clear, pre-allocation, slices package | **Skipped** | 0 / 3 | Built-in copy/clear, pre-allocation patterns, standard slices package. |

---

## Module 6 Detail Tracker

| Lesson ID | Topic | Status | Exercises Completed | Notes / Observations |
|---|---|---|---|---|
| `MOD-06-LES-01` | String immutability, header structure, UTF-8 encoding, UTF-8 validation | **Skipped** | 0 / 3 | String immutability, header (16B), UTF-8 bytes vs runes, validation. |
| `MOD-06-LES-02` | Bytes vs. runes vs. grapheme clusters; indexing vs. ranging over strings | **Skipped** | 0 / 3 | Bytes vs runes vs graphemes, indexing vs range. |
| `MOD-06-LES-03` | String/byte-slice conversions, allocation costs, zero-allocation techniques | **Skipped** | 0 / 3 | String/[]byte conversions, allocation costs, unsafe.String. |
| `MOD-06-LES-04` | String processing with strings, bytes, strconv, and strings.Builder | **Skipped** | 0 / 3 | Strings, bytes, strconv, strings.Builder. |

---

## Module 7 Detail Tracker

| Lesson ID | Topic | Status | Exercises Completed | Notes / Observations |
|---|---|---|---|---|
| `MOD-07-LES-01` | Map declaration, initialization, nil maps, key comparability | **Skipped** | 0 / 3 | Hmap pointer, nil map vs empty map, comparability rules. |
| `MOD-07-LES-02` | Lookup, assignment, deletion, and the comma-ok idiom | **Skipped** | 0 / 3 | Comma-ok idiom, struct non-addressability, delete/clear. |
| `MOD-07-LES-03` | Iteration non-determinism, runtime hash tables, buckets, evacuation | **Skipped** | 0 / 3 | Randomized iteration, buckets, evacuation, memory leaks. |
| `MOD-07-LES-04` | Map concurrency restrictions, read/write race detection, maps package | **In progress** | 0 / 3 | Active lesson; concurrent map panic, sync.RWMutex, standard maps package. |

---

## Practical Milestones

- [x] Milestone 1: System-information CLI (`MOD-01-PROJ`)
- [x] Milestone 2: Financial calculation and expense tracker (`MOD-02-PROJ`)
- [ ] Milestone 3: Banking domain core model (`MOD-10-PROJ`)
- [ ] Milestone 4: Generic collection, cache and iterator library (`MOD-12-PROJ`)
- [ ] Milestone 5: Streaming file processor and compression pipeline (`MOD-16-PROJ`)
- [ ] Milestone 6: Concurrent URL health checker (`MOD-18-PROJ`)
- [ ] Milestone 7: Concurrent web crawler and download manager (`MOD-22-PROJ`)
- [ ] Milestone 8: Thread-safe job scheduler (`MOD-20-PROJ`)
- [ ] Milestone 9: TCP chat client/server (`MOD-29A-PROJ`)
- [ ] Milestone 10: REST API with PostgreSQL (`MOD-29B-PROJ`)
- [ ] Milestone 11: Performance optimization laboratory (`MOD-28-PROJ`)
- [ ] Milestone 12: Production-grade asynchronous job processing platform (`MOD-30-CAP`)

---

## Knowledge Gaps & Revision Register

*No knowledge gaps identified yet. Active learning commences with `MOD-01-LES-01`.*
