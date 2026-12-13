# Complete Go Course Curriculum

This curriculum outlines the full pathway to Go mastery, divided into 9 phases and 30 structured modules. Every lesson has a stable identifier (e.g., `MOD-01-LES-01`).

---

## Phase 1 — Go Foundations

### Module 1: Introduction, Environment and Go Philosophy (`MOD-01`)
- **`MOD-01-LES-01`**: Why Go was created, design philosophy, and comparisons with Java and Python.
- **`MOD-01-LES-02`**: Go toolchain architecture: compilation, linking, static binaries, GOROOT, GOPATH, GOCACHE.
- **`MOD-01-LES-03`**: Anatomy of a Go program: `package main`, imports, `func main()`, and execution lifecycle.
- **`MOD-01-LES-04`**: Essential Go CLI tooling: `go run`, `go build`, `go install`, `go env`, `go doc`, `gofmt`.
- **`MOD-01-LES-05`**: Modules and dependencies: `go mod init`, `go.mod`, semantic versioning basics.
- **`MOD-01-PROJ`**: Milestone 1: Portable System Information CLI tool.

### Module 2: Variables, Constants and Primitive Data Types (`MOD-02`)
- **`MOD-02-LES-01`**: Lexical structure, identifiers, comments, and semicolon insertion rules.
- **`MOD-02-LES-02`**: Variable declarations: `var`, short declaration (`:=`), scope, shadowing, and zero values.
- **`MOD-02-LES-03`**: Constants, untyped constants, high-precision constant arithmetic, and `iota`.
- **`MOD-02-LES-04`**: Numeric types: signed/unsigned integers, architecture-dependent `int`/`uint`, floats, overflow.
- **`MOD-02-LES-05`**: Characters and memory primitives: `byte`, `rune`, `uintptr`, and conversions.
- **`MOD-02-LES-06`**: Defined types vs. type aliases (`type Meter float64` vs. `type ID = string`).
- **`MOD-02-LES-07`**: Operators, precedence, associativity, and built-in functions.
- **`MOD-02-PROJ`**: Milestone 2: Financial Calculation and Transaction Validation Engine.

### Module 3: Control Flow (`MOD-03`)
- **`MOD-03-LES-01`**: Branching with `if`/`else` and if-with-initialization statements.
- **`MOD-03-LES-02`**: Expression switches, tagless switches, type switches introduction, and `fallthrough`.
- **`MOD-03-LES-03`**: Looping fundamentals: single-condition, classic 3-component, and infinite loops.
- **`MOD-03-LES-04`**: Iteration with `range`: slices, maps, integers, and modern loop-variable semantics.
- **`MOD-03-LES-05`**: Jump statements: `break`, `continue`, labeled breaks, `goto`, and unreachable code rules.

### Module 4: Functions and Functional Concepts (`MOD-04`)
- **`MOD-04-LES-01`**: Function declarations, signatures, parameters, and multiple return values.
- **`MOD-04-LES-02`**: Named return values, naked returns, and variable shadowing pitfalls.
- **`MOD-04-LES-03`**: Value semantics: pass-by-value, memory copying, and parameter evaluation.
- **`MOD-04-LES-04`**: Variadic functions: slice conversion and passing slice parameters.
- **`MOD-04-LES-05`**: First-class functions, anonymous functions, closures, and captured state.
- **`MOD-04-LES-06`**: Defer fundamentals: LIFO execution order and immediate argument evaluation.

---

## Phase 2 — Data Structures, Memory and Types

### Module 5: Arrays, Slices and Collection Semantics (`MOD-05`)
- **`MOD-05-LES-01`**: Arrays: fixed-size type identity, memory layout, and value semantics.
- **`MOD-05-LES-02`**: Slice anatomy: slice header (`Data`, `Len`, `Cap`) and backing arrays.
- **`MOD-05-LES-03`**: Dynamic growth: `append`, capacity expansion mechanics, and reallocations.
- **`MOD-05-LES-04`**: Slicing operations, subslice memory retention, full slice expressions (`a[low:high:max]`).
- **`MOD-05-LES-05`**: Slice manipulation: `copy`, `clear`, pre-allocation, and the standard `slices` package.

### Module 6: Strings, Unicode and Byte Processing (`MOD-06`)
- **`MOD-06-LES-01`**: String immutability, header structure, UTF-8 encoding, and UTF-8 validation.
- **`MOD-06-LES-02`**: Bytes vs. runes vs. grapheme clusters; indexing vs. ranging over strings.
- **`MOD-06-LES-03`**: String/byte-slice conversions, allocation costs, and zero-allocation techniques.
- **`MOD-06-LES-04`**: String processing with `strings`, `bytes`, `strconv`, and `strings.Builder`.

### Module 7: Maps (`MOD-07`)
- **`MOD-07-LES-01`**: Map declaration, initialization, nil maps, and key comparability constraints.
- **`MOD-07-LES-02`**: Lookup, assignment, deletion, and the comma-ok idiom.
- **`MOD-07-LES-03`**: Iteration non-determinism, runtime hash tables, buckets, and evacuation.
- **`MOD-07-LES-04`**: Map concurrency restrictions, read/write race detection, and the `maps` package.

### Module 8: Structs and Composite Data Modeling (`MOD-08`)
- **`MOD-08-LES-01`**: Struct declarations, field initialization, zero values, and struct comparability.
- **`MOD-08-LES-02`**: Anonymous structs, nested structs, and field visibility rules.
- **`MOD-08-LES-03`**: Struct embedding, field promotion, shadowing, and composition vs. inheritance.
- **`MOD-08-LES-04`**: Struct memory layout, field alignment, padding, and optimization for space.
- **`MOD-08-LES-05`**: Struct tags: syntax, reflect parsing, and metadata conventions.

### Module 9: Pointers and Memory Semantics (`MOD-09`)
- **`MOD-09-LES-01`**: Pointer types, address-of (`&`), dereference (`*`), and nil pointers.
- **`MOD-09-LES-02`**: Stack vs. heap: activation frames, stack growth, and escape analysis fundamentals.
- **`MOD-09-LES-03`**: Value semantics vs. pointer semantics: mutation, ownership, and copying costs.
- **`MOD-09-LES-04`**: Memory safety: why Go prohibits pointer arithmetic (`unsafe.Pointer` boundary).

### Module 10: Methods and Object-Oriented Modeling (`MOD-10`)
- **`MOD-10-LES-01`**: Method declarations, value receivers vs. pointer receivers.
- **`MOD-10-LES-02`**: Receiver consistency, method sets, and automatic address-taking/dereferencing.
- **`MOD-10-LES-03`**: Method values, method expressions, and methods on non-struct defined types.
- **`MOD-10-LES-04`**: Composition in action: embedded types and promoted method dispatch.
- **`MOD-10-PROJ`**: Milestone 3: Banking Domain Core Model.

### Module 11: Interfaces and Polymorphism (`MOD-11`)
- **`MOD-11-LES-01`**: Implicit interface satisfaction and structural subtyping.
- **`MOD-11-LES-02`**: Interface values: pair of type descriptor (`_type`/`itab`) and data pointer.
- **`MOD-11-LES-03`**: The nil interface vs. interface holding a typed nil pitfall.
- **`MOD-11-LES-04`**: Type assertions, comma-ok idiom, and type switches.
- **`MOD-11-LES-05`**: Interface design guidelines: single-method interfaces, compile-time satisfaction checks.

### Module 12: Generics and Advanced Type System (`MOD-12`)
- **`MOD-12-LES-01`**: Type parameters, generic functions, and constraint interfaces (`any`, `comparable`).
- **`MOD-12-LES-02`**: Type sets, union constraints (`|`), and underlying type approximation (`~T`).
- **`MOD-12-LES-03`**: Generic data structures (linked lists, trees, caches) and generic methods.
- **`MOD-12-LES-04`**: Iterators in modern Go: `iter.Seq`, `iter.Seq2`, and range-over-function.
- **`MOD-12-PROJ`**: Milestone 4: Generic Collection, Cache, and Functional Pipeline Library.

---

## Phase 3 — Error Handling and Software Organization

### Module 13: Errors, Defer, Panic and Recover (`MOD-13`)
- **`MOD-13-LES-01`**: The `error` interface, explicit error propagation, and sentinel errors.
- **`MOD-13-LES-02`**: Error wrapping: `%w`, `errors.Is`, `errors.As`, and custom structured error types.
- **`MOD-13-LES-03`**: Multiple error joining: `errors.Join` and error tree navigation.
- **`MOD-13-LES-04`**: Deep dive into `defer`: named returns mutation, resource reclamation patterns.
- **`MOD-13-LES-05`**: `panic` and `recover`: unwinding, boundaries, and why panic is not an exception.

### Module 14: Packages, Modules and Architecture (`MOD-14`)
- **`MOD-14-LES-01`**: Packages, export rules, import declarations, and circular import prohibitions.
- **`MOD-14-LES-02`**: Package initialization order, package-level state, and `init()` mechanics.
- **`MOD-14-LES-03`**: Module management: `go.mod`, `go.sum`, `go mod tidy`, vendoring, and workspaces (`go.work`).
- **`MOD-14-LES-04`**: Project layout standards: `cmd/`, `internal/`, `pkg/`, and build constraints (`//go:build`).

---

## Phase 4 — Standard Library Mastery

### Module 15: Core Standard Library Utilities (`MOD-15`)
- **`MOD-15-LES-01`**: Formatted I/O with `fmt` and string formatting flags.
- **`MOD-15-LES-02`**: Time management: `time.Time`, monotonic vs. wall clocks, durations, and tickers.
- **`MOD-15-LES-03`**: CLI arguments and flags: the `flag` package and environment access.
- **`MOD-15-LES-04`**: Structured logging: `log/slog`, log levels, handlers, and JSON logging.

### Module 16: Input/Output and Operating System Interaction (`MOD-16`)
- **`MOD-16-LES-01`**: The foundation: `io.Reader`, `io.Writer`, `io.Closer`, and `io.Seeker`.
- **`MOD-16-LES-02`**: I/O composition: `io.Copy`, `io.LimitReader`, `io.TeeReader`, `io.MultiWriter`, `io.Pipe`.
- **`MOD-16-LES-03`**: Buffered I/O: `bufio.Reader`, `bufio.Writer`, and `bufio.Scanner`.
- **`MOD-16-LES-04`**: File systems: `os.File`, directory traversals, `io/fs` abstractions, and atomic writes.
- **`MOD-16-PROJ`**: Milestone 5: Streaming File Processor and Compression Pipeline.

### Module 17: Serialization and Data Protocols (`MOD-17`)
- **`MOD-17-LES-01`**: JSON encoding/decoding: tags, `omitempty`, zero values, and unknown field handling.
- **`MOD-17-LES-02`**: Streaming JSON with `json.Decoder` and custom `Marshaler`/`Unmarshaler`.
- **`MOD-17-LES-03`**: CSV, XML, and binary protocols with standard library encoders.

---

## Phase 5 — Concurrency and Parallelism

### Module 18: Goroutines and Concurrency Foundations (`MOD-18`)
- **`MOD-18-LES-01`**: Concurrency vs. parallelism, OS threads vs. goroutines, M:N scheduler model.
- **`MOD-18-LES-02`**: Launching goroutines, main goroutine termination, and non-deterministic scheduling.
- **`MOD-18-LES-03`**: Coordinating goroutines: `sync.WaitGroup` and modern `WaitGroup.Go`.
- **`MOD-18-LES-04`**: Goroutine leaks, closure capture bugs, and goroutine ownership models.
- **`MOD-18-PROJ`**: Milestone 6: Concurrent URL Health Checker.

### Module 19: Channels and Communication (`MOD-19`)
- **`MOD-19-LES-01`**: Channel types, unbuffered channels, rendezvous synchronization, and blocking semantics.
- **`MOD-19-LES-02`**: Buffered channels, capacity, backpressure, and throughput characteristics.
- **`MOD-19-LES-03`**: Channel lifecycle: closing channels, detecting close (`v, ok := <-ch`), nil channels.
- **`MOD-19-LES-04`**: Multiplexing with `select`: default cases, non-blocking operations, and channel priorities.

### Module 20: Shared-State Synchronization (`MOD-20`)
- **`MOD-20-LES-01`**: Data races vs. race conditions, critical sections, and `sync.Mutex`.
- **`MOD-20-LES-02`**: Read/write concurrency with `sync.RWMutex` and deadlock avoidance.
- **`MOD-20-LES-03`**: Synchronization utilities: `sync.Once`, `sync.Cond`, `sync.Map`, and `sync.Pool`.
- **`MOD-20-LES-04`**: Atomic operations: `sync/atomic`, typed atomics, and lock-free coordination.
- **`MOD-20-PROJ`**: Milestone 8: Thread-Safe Job Scheduler and Worker Engine.

### Module 21: Context and Cancellation (`MOD-21`)
- **`MOD-21-LES-01`**: `context.Context` interface, tree cancellation, and root contexts (`Background`, `TODO`).
- **`MOD-21-LES-02`**: Timeouts and deadlines: `WithTimeout`, `WithDeadline`, and cancellation propagation.
- **`MOD-21-LES-03`**: Context values: `WithValue` safety, key collision prevention, and request tracing.
- **`MOD-21-LES-04`**: Graceful shutdown and OS signal handling (`signal.NotifyContext`).

### Module 22: Advanced Concurrency Patterns (`MOD-22`)
- **`MOD-22-LES-01`**: Worker pools, dynamic task dispatch, and bounded concurrency.
- **`MOD-22-LES-02`**: Pipeline patterns: fan-out, fan-in, generator channels, and cancellation drains.
- **`MOD-22-LES-03`**: Coordination primitives: `golang.org/x/sync/errgroup` and `singleflight`.
- **`MOD-22-PROJ`**: Milestone 7: Concurrent Web Crawler and Asset Downloader.

### Module 23: Go Memory Model and Correctness (`MOD-23`)
- **`MOD-23-LES-01`**: Formal memory model: happens-before and synchronizes-before relationships.
- **`MOD-23-LES-02`**: Channel, mutex, and atomic synchronization guarantees.
- **`MOD-23-LES-03`**: Compiler reordering, CPU memory barriers, and the Go race detector (`-race`).

---

## Phase 6 — Testing, Debugging and Tooling

### Module 24: Testing Mastery (`MOD-24`)
- **`MOD-24-LES-01`**: The `testing` package, `TestMain`, unit tests, and assertions without third-party frameworks.
- **`MOD-24-LES-02`**: Table-driven tests, subtests (`t.Run`), parallel execution (`t.Parallel`), and test cleanup (`t.Cleanup`).
- **`MOD-24-LES-03`**: Test doubles: stubs, fakes, mocks via interfaces, and dependency injection.
- **`MOD-24-LES-04`**: HTTP testing with `net/http/httptest` (mock servers and recorded responses).
- **`MOD-24-LES-05`**: Fuzz testing (`testing.F`) and coverage profiling (`go test -cover`).
- **`MOD-24-LES-06`**: Modern deterministic concurrency testing with `testing/synctest`.

### Module 25: Debugging, Profiling and Code Quality (`MOD-25`)
- **`MOD-25-LES-01`**: Static analysis: `go vet`, `staticcheck`, and compiler diagnostic flags.
- **`MOD-25-LES-02`**: Interactive debugging with Delve (`dlv`): breakpoints, thread/goroutine inspection.
- **`MOD-25-LES-03`**: Build tags, conditional compilation, and cross-compiling with `GOOS`/`GOARCH`.
- **`MOD-25-LES-04`**: Vulnerability auditing with `govulncheck`.

---

## Phase 7 — Advanced Go Internals and Performance

### Module 26: Memory Management and Garbage Collection (`MOD-26`)
- **`MOD-26-LES-01`**: Goroutine stack mechanics: initial 2KB allocation, contiguous stack resizing, and stack copying.
- **`MOD-26-LES-02`**: Escape analysis in-depth: compiler `-gcflags="-m"` exploration and heap triggers.
- **`MOD-26-LES-03`**: Garbage Collector: tri-color concurrent mark-sweep, write barriers, and STW phases.
- **`MOD-26-LES-04`**: Tuning the GC: `GOGC`, `GOMEMLIMIT`, allocation mitigation, and `sync.Pool`.

### Module 27: Scheduler and Runtime Internals (`MOD-27`)
- **`MOD-27-LES-01`**: The G-M-P scheduler model: Goroutines, Machines (OS threads), Processors (contexts).
- **`MOD-27-LES-02`**: Work stealing, local/global run queues, sysmon thread, and cooperative/non-cooperative preemption.
- **`MOD-27-LES-03`**: Network poller: epoll/kqueue integration and blocking syscall handling.
- **`MOD-27-LES-04`**: Compiler passes: AST, SSA, inlining, bounds check elimination (BCE).

### Module 28: Profiling, Benchmarking and Low-Level Go (`MOD-28`)
- **`MOD-28-LES-01`**: Benchmarking: `testing.B`, modern `b.Loop()`, allocation metrics (`-benchmem`).
- **`MOD-28-LES-02`**: Profiling with `pprof`: CPU, heap, goroutine, and block profiles.
- **`MOD-28-LES-03`**: Execution tracing with `go tool trace`: scheduler delays and GC pauses.
- **`MOD-28-LES-04`**: Reflection with `reflect`: types, values, kinds, and performance costs.
- **`MOD-28-LES-05`**: Unsafe Go: `unsafe.Pointer`, memory alignment, and cgo boundaries.
- **`MOD-28-PROJ`**: Milestone 11: Performance Optimization Laboratory.

---

## Phase 8 — Production Go Engineering

### Module 29: Production Engineering and Architecture (`MOD-29`)
- **`MOD-29A`**: Networking Fundamentals: raw TCP/UDP, `net.Conn`, framing, and connection pools (Milestone 9: TCP Chat Server).
- **`MOD-29B`**: HTTP & REST APIs: `http.ServeMux` (Go 1.22+ routing), middleware, streaming, and timeouts (Milestone 10: Order REST API).
- **`MOD-29C`**: Database Engineering: `database/sql`, connection pooling, transactions, and PostgreSQL integration.
- **`MOD-29D`**: Software Architecture: Clean/Hexagonal architecture, package boundaries, and functional options.
- **`MOD-29E`**: Production Security: SQLi/XSS prevention, secrets management, TLS, and token authentication.
- **`MOD-29F`**: Distributed Systems: gRPC, protobuf, idempotency, retries with jitter, and circuit breakers.
- **`MOD-29G`**: Observability & Operations: OpenTelemetry, Prometheus metrics, structured logs, and Docker containerization.

---

## Phase 9 — Capstone and Final Verification

### Module 30: Distributed Job Platform (`MOD-30`)
- **`MOD-30-CAP`**: Milestone 12: Production-grade asynchronous job processing platform with REST API, PostgreSQL storage, concurrent worker pool, deduplication, retry policies, metrics, tracing, and Docker orchestration.
- **`MOD-30-FINAL`**: Comprehensive Final Mastery Assessment & Senior Engineer Mock Interview.
