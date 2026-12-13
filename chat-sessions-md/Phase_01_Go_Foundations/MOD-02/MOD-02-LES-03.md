# Module 2, Lesson 3: Constants, Untyped Constants, Constant Expressions, and `iota`

---

### A. Lesson Identification
- **Module Number:** `02` (Variables, Constants and Primitive Data Types)
- **Lesson Number:** `MOD-02-LES-03`
- **Topic:** Constants: Typed vs. Untyped Constants, Compile-Time Precision, and the `iota` Enumerator
- **Difficulty Level:** Foundational
- **Prerequisites:** `MOD-02-LES-01` & `MOD-02-LES-02`
- **Learning Objectives:**
  1. Understand why Go constants exist **only at compile time** (zero runtime memory overhead).
  2. Master **untyped constants** and understand how they provide type flexibility without breaking Go's strict type system.
  3. Understand compile-time constant arithmetic and arbitrary precision (at least 256 bits).
  4. Master `iota` for generating sequential enumerations and bitmask flags.
  5. Understand compile-time legality: why function calls cannot be assigned to constants.

---

### B. Real-World Problem
In production software, hardcoded "magic numbers" and fragile status values are notoriously dangerous:

- **In Java:** Constants are declared with `public static final int TIMEOUT = 30;`. However, Java constants are strictly typed upon declaration. If a method accepts a `long`, passing an `int` constant requires casting or relying on implicit widening rules. Java also provides full-blown `enum` classes, which are heavyweight heap-allocated objects that add runtime memory overhead.
- **In Python:** Constants do not exist at the language level. Developers write uppercase variable names (`MAX_RETRIES = 5`) as a convention, but any function can accidentally overwrite `MAX_RETRIES = 0` at runtime. Python's `enum.Enum` module introduces substantial dictionary lookup and attribute indirection costs.
- **In C/C++:** Developers traditionally used `#define TIMEOUT 30` (preprocessor text replacement without type checking) or typed `const int` declarations that allocate storage.

Go solves this with **untyped constants** and **`iota` compile-time enumerations**:
- Constants exist **only at compile time**. They occupy zero memory at runtime.
- **Untyped constants** possess arbitrary mathematical precision (at least 256 bits) and adapt seamlessly to different types without explicit casts.
- `iota` provides clean, idiomatic enum-like generation with zero runtime overhead.

---

### C. Why the Concept Exists
1. **Zero Runtime Overhead:** Constants in Go are inlined directly into the machine instructions wherever they are used. They require no heap allocation, no cache misses, and no runtime lookups.
2. **Untyped Flexibility:** Go's type system is famously strict: it refuses to let you add an `int32` to an `int64` without an explicit conversion (`int64(a) + b`). Untyped constants bypass this friction by behaving as "ideal numbers" until assigned to a concrete variable.
3. **Safe Enums with `iota`:** `iota` eliminates manual numbering of status codes, error codes, and bitmask flags.

---

### D. Mental Model: Typed vs. Untyped Constants

```text
┌─────────────────────────────────────────────────────────────┐
│                       Go Constants                          │
└──────────────────────────────┬──────────────────────────────┘
                               │
       ┌───────────────────────┴───────────────────────┐
       ▼                                               ▼
[ Typed Constant ]                            [ Untyped Constant ]
const Buffer int32 = 1024                     const Buffer = 1024
- Bound strictly to int32                     - "Ideal number" with arbitrary precision
- Cannot be assigned to int64 or              - Can be assigned directly to int, int32,
  float64 without explicit conversion:          int64, or float64 WITHOUT conversion!
  var x int64 = int64(Buffer)                   var x int64 = Buffer (valid!)
```

#### The `iota` Enumerator:
`iota` resets to `0` whenever the keyword `const` appears and increments by `1` on each line of the block:
```text
const (
    StatusPending = iota  // 0
    StatusActive          // 1 (repeats: = iota)
    StatusClosed          // 2
)
```

---

### E. Syntax and Language Rules

#### 1. Untyped Constants
```go
const MaxRetries = 5 // Untyped integer constant

var a int = MaxRetries       // OK!
var b int64 = MaxRetries     // OK! No int64(MaxRetries) needed
var c float64 = MaxRetries   // OK! No float64(MaxRetries) needed
```

#### 2. Default Types of Untyped Constants
If an untyped constant is used where a type must be inferred, it adopts its default type:
- Untyped integer literal (`100`) -> `int`
- Untyped float literal (`3.14`) -> `float64`
- Untyped string literal (`"hello"`) -> `string`
- Untyped boolean literal (`true`) -> `bool`

#### 3. High-Precision Compile-Time Math (256-Bit Precision)
The Go Language Specification requires that constant expressions be evaluated with at least 256 bits of precision:
```go
// 1 << 100 (2^100) overflows any 64-bit integer!
const Huge = 1 << 100

// As long as the FINAL result fits in a normal type, it's 100% legal:
const Scaled = Huge >> 95 // 1 << 5 = 32

var x int = Scaled // x is 32 (fits easily into int)
```

#### 4. The `iota` Patterns
- **Standard Enumeration:**
  ```go
  const (
      StatusPending = iota // 0
      StatusActive         // 1
      StatusClosed         // 2
  )
  ```
- **Skipping the Zero Value with `_`:**
  In Go, `0` is the zero value of an integer. You often want `0` to mean "Unknown" or invalid rather than a valid state:
  ```go
  const (
      _ = iota       // 0 is discarded
      RoleUser       // 1
      RoleAdmin      // 2
      RoleSuperuser  // 3
  )
  ```
- **Bitshift Multipliers (Memory Units):**
  ```go
  const (
      _          = 1 << (10 * iota) // 1 << 0 (discarded)
      KiB int64 = 1 << (10 * iota) // 1 << 10 = 1024
      MiB                          // 1 << 20 = 1048576
      GiB                          // 1 << 30 = 1073741824
  )
  ```

#### 5. Constant Legality Rule
Constants **must be fully evaluatable at compile time**. You **cannot** assign runtime function calls to constants:
```go
// ❌ COMPILE ERROR: os.Getpid() (value of type int) is not constant
const PID = os.Getpid() 
```

---

### F. Minimal Runnable Example

We have placed this demonstration in `lessons/02-language-fundamentals/lesson-03-constants/main.go`:

```go
package main

import "fmt"

const (
	UntypedBuffer = 1024
	TypedBuffer int32 = 1024
)

const (
	StatusPending = iota // 0
	StatusActive         // 1
	StatusClosed         // 2
)

func main() {
	// Untyped constants adapt to any numeric variable:
	var a int = UntypedBuffer
	var b int64 = UntypedBuffer
	var c float64 = UntypedBuffer

	fmt.Printf("int: %d, int64: %d, float64: %.1f\n", a, b, c)

	// Typed constants require explicit conversion:
	var d int64 = int64(TypedBuffer)
	fmt.Printf("Typed converted: %d\n", d)

	// Status enums via iota:
	fmt.Printf("Pending: %d, Active: %d, Closed: %d\n", 
		StatusPending, StatusActive, StatusClosed)
}
```

#### Run with:
```powershell
go run .\lessons\02-language-fundamentals\lesson-03-constants\main.go
```

#### Output:
```text
int: 1024, int64: 1024, float64: 1024.0
Typed converted: 1024
Pending: 0, Active: 1, Closed: 2
```

---

### G. Internal Execution: How the Compiler Handles Constants
1. Constants exist purely as Abstract Syntax Tree (AST) nodes during compilation.
2. The compiler performs constant folding: mathematical operations on constants are calculated directly in the compiler using high-precision big-number packages.
3. In the generated machine code, constant values are baked directly into the instructions as immediate operands (e.g. `MOVQ $1024, AX`).
4. Constants occupy **zero memory in the data segment or heap at runtime**.

---

### H. Java and Python Comparison

| Feature | Go | Java | Python |
|---|---|---|---|
| **Constant Declaration** | `const Max = 100` | `public static final int MAX = 100;` | `MAX = 100` (naming convention only) |
| **Untyped Flexibility** | Yes; untyped constants adapt to any compatible type | No; strictly bound to declared type upon definition | N/A (dynamic typing) |
| **Precision** | Arbitrary precision (256-bit+) in compiler | Bound to primitive sizes (e.g. 64-bit for `long`) | N/A |
| **Enums** | Compile-time integers with `iota` (zero memory) | `enum Level { LOW, HIGH }` (heap-allocated classes) | `enum.Enum` (module class, runtime dict lookups) |
| **Runtime Assignment** | Prohibited; must be evaluatable at compile time | Allowed: `final int pid = getPid();` | Allowed: `PID = get_pid()` |

---

### I. Hands-On Exercises

Your exercise workspace has been created at:
- **Exercise Spec:** `exercises/02-language-fundamentals/lesson-03-constants/exercise.md`
- **Starter File:** `exercises/02-language-fundamentals/lesson-03-constants/main.go`

#### Exercise 1: Untyped Constants & Type Flexibility
In `exercises/02-language-fundamentals/lesson-03-constants/main.go`:
1. Declare an untyped constant `DefaultMaxConnections = 5000`.
2. Assign it directly to three variables without explicit conversion:
   - `var conns32 int32 = DefaultMaxConnections`
   - `var conns64 int64 = DefaultMaxConnections`
   - `var connsFloat float64 = DefaultMaxConnections`
3. Print each variable along with its type using `%v (%T)`.

#### Exercise 2: Application Log Level Enum with `iota`
1. Define a `const (...)` block using `iota`:
   - `LogLevelUnknown = iota` (value 0)
   - `LogLevelDebug` (value 1)
   - `LogLevelInfo` (value 2)
   - `LogLevelWarn` (value 3)
   - `LogLevelError` (value 4)
2. Print all five levels and their integer values.
3. Why is assigning `0` to `LogLevelUnknown` safer than letting `LogLevelDebug` start at `0`? (Hint: Think about zero values!)

#### Exercise 3: Code Reading & Constant Legality
Examine these lines. Which specific line causes a compiler error, and why?
```go
1: const MaxUsers = 100
2: const WelcomeMsg = "Hello, " + "Gopher!"
3: const ProcessID = os.Getpid()
4: const BufferSize = 1024 * 64
```

---

### J. Knowledge Verification
1. **Untyped Constants:** What is the practical advantage of untyped constants in Go compared to Java's `public static final` constants?
2. **`iota` Reset Rule:** When does `iota` reset back to `0`?
3. **Runtime Function Calls:** Why does the Go compiler reject `const Now = time.Now()`?

---

### K. Summary
- **Key Takeaways:** Constants exist only at compile time (zero runtime memory). Untyped constants have arbitrary precision and adapt to any numeric variable. `iota` creates zero-cost enumerations. Constants cannot be assigned runtime function calls.
- **Rule of Thumb:** Use untyped constants for configuration numbers and sizes; use `iota` with an `Unknown = 0` sentinel for enums.
- **What Comes Next:** `MOD-02-LES-04`: Primitive Numeric Types — Signed vs. Unsigned, Architecture-Dependent `int`/`uint`, Floats, Overflow, and Precision.

---

**Next step:** Implement the exercises in `exercises/02-language-fundamentals/lesson-03-constants/main.go`, run them with `go run`, and reply with your answers to the Knowledge Verification and code-reading questions!