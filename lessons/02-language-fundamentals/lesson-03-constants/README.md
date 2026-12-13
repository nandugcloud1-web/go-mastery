# Module 2, Lesson 3: Constants, Untyped Constants, Constant Expressions, and iota

- **Identifier:** `MOD-02-LES-03`
- **Difficulty:** Foundational
- **Prerequisites:** `MOD-02-LES-01` & `MOD-02-LES-02`
- **Estimated Study Time:** 25-30 minutes

---

## 1. Real-World Engineering Problem

In production software, hardcoded "magic numbers" and fragile status values are notoriously dangerous:

- In **Java**: Constants are declared with `public static final int TIMEOUT = 30;`. However, Java constants are strictly typed upon declaration. If a method accepts a `long`, passing an `int` constant requires casting or relying on implicit widening conversions. Java also provides full-blown `enum` classes, which are heavyweight heap-allocated objects that add runtime memory overhead.
- In **Python**: Constants do not exist at the language level. Developers write uppercase variable names (`MAX_RETRIES = 5`) as a convention, but any function can accidentally overwrite `MAX_RETRIES = 0` at runtime. Python's `enum.Enum` module introduces substantial dictionary lookup and attribute indirection costs.
- In **C/C++**: Developers traditionally used `#define TIMEOUT 30` (preprocessor text replacement without type checking) or typed `const int` declarations that allocate storage.

Go solves this with **untyped constants** and **`iota` compile-time enumerations**:
- Constants exist **only at compile time**. They occupy zero memory at runtime.
- **Untyped constants** possess arbitrary mathematical precision (at least 256 bits) and adapt seamlessly to different types without explicit casts.
- `iota` provides clean, idiomatic enum-like generation with zero runtime overhead.

---

## 2. Typed vs. Untyped Constants

In Go, a constant can be declared with or without an explicit type:

```go
const TypedPort int = 8080    // Typed: strictly bound to the 'int' type
const UntypedPort = 8080      // Untyped: an ideal numeric constant
```

### The Magic of Untyped Constants
Go is famously strict about types: it refuses to let you add an `int32` to an `int64` without an explicit conversion (`int64(a) + b`).

However, **untyped constants bypass this friction**:
```go
const Timeout = 30 // Untyped integer constant

var a int32 = Timeout   // Allowed!
var b int64 = Timeout   // Allowed!
var c float64 = Timeout // Allowed!
```
Because `Timeout` is untyped, the compiler treats it as an "ideal number". It only adopts a concrete type when assigned to a variable or used in an expression where a type is required.

If you don't give it a type, an untyped constant uses its **default type**:
- Integer constants default to `int`
- Floating-point constants default to `float64`
- String constants default to `string`
- Boolean constants default to `bool`

---

## 3. High-Precision Compile-Time Arithmetic

The Go Language Specification mandates that constant mathematics be evaluated at compile time with **at least 256 bits of precision**:

```go
// This massive number (2^100) overflows any 64-bit integer!
const Huge = 1 << 100

// As long as the FINAL result fits in a normal type when assigned to a variable,
// intermediate calculations with huge numbers are 100% valid:
const Scaled = Huge >> 95 // 1 << 5 = 32

var x int = Scaled // x is 32 (fits easily into int)
```
If you attempt to assign `Huge` directly to a variable (`var y int = Huge`), the compiler halts with:
`constant 1267650600228229401496703205376 overflows int`.

---

## 4. The `iota` Enumerator

Go does not have an `enum` keyword. Instead, it provides the predeclared identifier `iota` for generating sequential constants:

```go
const (
    StatusPending   = iota // 0
    StatusActive           // 1 (repeats the expression: = iota)
    StatusSuspended        // 2
    StatusClosed           // 3
)
```

### The Rules of `iota`:
1. `iota` resets to `0` whenever the keyword `const` appears.
2. It increments by `1` on each line of the `const` block.
3. If an expression is omitted on subsequent lines, it implicitly repeats the previous line's expression.

### Advanced `iota` Patterns

#### Pattern 1: Skipping the Zero Value with `_`
In Go, the zero value of an integer is `0`. Often, you want `0` to represent an "Unknown" or invalid status rather than a valid state:
```go
const (
    _ = iota       // 0 is skipped and discarded
    RoleUser       // 1
    RoleAdmin      // 2
    RoleSuperuser  // 3
)
```

#### Pattern 2: Multipliers & Bitshifts (Memory Units)
```go
const (
    _           = 1 << (10 * iota) // 1 << 0 (discarded)
    KiB int64   = 1 << (10 * iota) // 1 << 10 = 1024
    MiB                            // 1 << 20 = 1048576
    GiB                            // 1 << 30 = 1073741824
    TiB                            // 1 << 40 = 1099511627776
)
```
Notice how `MiB`, `GiB`, and `TiB` implicitly repeat the expression `1 << (10 * iota)` while `iota` increments to 2, 3, and 4!

---

## 5. Constant Restrictions: What CANNOT be a Constant?

In Java, `final Date now = new Date();` is a constant reference created at runtime.  
In Go, **constants can ONLY be evaluated at compile time**.

You **cannot** assign the result of a function call to a constant, even if it feels constant:
```go
// ❌ COMPILE ERROR: os.Getpid() (value of type int) is not constant
const PID = os.Getpid()

// ❌ COMPILE ERROR: math.Sin(1.0) is a function call, not a constant expression
const Val = math.Sin(1.0)
```
Constants can only consist of:
- Primitive literals (numbers, strings, booleans, runes).
- Compile-time operators (`+`, `-`, `*`, `/`, `<<`, `>>`, `&`, `|`, `^`).
- Certain built-in functions: `len()` (on strings and arrays), `cap()`, `real()`, `imag()`, `complex()`.

---

## 6. Java and Python Comparison

| Feature | Go | Java | Python |
|---|---|---|---|
| **Constant declaration** | `const Max = 100` | `public static final int MAX = 100;` | `MAX = 100` (convention only, can be mutated) |
| **Untyped flexibility** | Yes; untyped constants adapt to any compatible type | No; strictly bound to declared type upon definition | N/A (dynamic typing) |
| **Precision** | Arbitrary precision (256-bit+) in compiler | Bound to primitive sizes (e.g. 64-bit for `long`) | N/A |
| **Enums** | Compile-time integers with `iota` (zero memory) | `enum Level { LOW, HIGH }` (heap-allocated classes) | `enum.Enum` (module class, runtime dict lookups) |
| **Runtime assignment** | Prohibited; must be evaluatable at compile time | Allowed: `final int pid = getPid();` | Allowed: `PID = get_pid()` |
