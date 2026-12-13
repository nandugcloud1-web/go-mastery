# Module 2, Lesson 2: Variable Declarations — var, short declaration (:=), Scope, Shadowing, and Zero Values

- **Identifier:** `MOD-02-LES-02`
- **Difficulty:** Foundational
- **Prerequisites:** `MOD-02-LES-01`
- **Estimated Study Time:** 25-30 minutes

---

## 1. Real-World Engineering Problem

In systems programming, memory safety and variable lifecycle bugs are common sources of crashes:

- In **C/C++**: Declaring a variable without an explicit value (`int x;`) leaves whatever random garbage bits happened to reside in that memory address. Reading uninitialized memory causes undefined behavior, security vulnerabilities (heartbleed-style data leaks), and intermittent crashes.
- In **Java**: Local variables must be assigned before use or the compiler rejects the code (`variable x might not have been initialized`), but object fields default to `null`, creating constant `NullPointerException` risks.
- In **Python**: Variables are dynamically bound names created upon assignment. Referencing a variable before assignment raises `UnboundLocalError` or `NameError` at runtime.

Go solves this by enforcing the **Zero Value Guarantee** and providing strict lexical scoping rules.

---

## 2. The Zero Value Guarantee

In Go, **memory is always safely initialized**. When a variable is allocated, its memory is zeroed out.

There is no concept of "uninitialized garbage memory" in safe Go:

| Type Category | Type Example | Zero Value |
|---|---|---|
| **Integers** | `int`, `int8`, `int32`, `int64`, `uint`, `byte` | `0` |
| **Floating-Point** | `float32`, `float64` | `0.0` |
| **Booleans** | `bool` | `false` |
| **Strings** | `string` | `""` (empty string, length 0) |
| **Pointers / Interfaces / Maps / Slices** | `*T`, `any`, `map[K]V`, `[]T` | `nil` |
| **Structs** | `struct { ... }` | All fields recursively set to their zero values |

---

## 3. The Declaration Forms: `var` vs. Short Declaration `:=`

Go provides two main ways to declare variables:

### 1. The Standard `var` Declaration
Used when:
- Declaring variables at the **package level** (outside of any function).
- Declaring a variable whose value will be populated later, relying on its **zero value**.
- Being explicit about the type (e.g. `var rate float32 = 0.5`).

```go
// Form 1: Explicit type, initialized to zero value
var count int

// Form 2: Explicit type and initial value
var maxRequests int = 100

// Form 3: Type inferred from right-hand expression
var hostname = "cluster-01"

// Form 4: Grouped (factored) block (idiomatic at package level)
var (
    Timeout = 30
    Debug   = false
)
```

### 2. The Short Declaration `:=`
Used inside **functions only**:
```go
func main() {
    port := 8080          // Inferred as int
    service := "Catalog"  // Inferred as string
}
```
- Combines declaration and assignment in a single concise operator.
- **Rule:** `:=` is **illegal at the package level**. It can only be used inside functions.

---

## 4. Short Re-declaration Rule

Go allows you to reuse an existing variable name with `:=` **only if at least one new variable is being declared simultaneously**:

```go
name, age := "Alice", 30  // Both are new

// VALID: 'name' is reassigned, but 'city' is newly declared!
name, city := "Bob", "London"

// ❌ COMPILE ERROR: no new variables on left side of :=
name, city := "Charlie", "Paris" 
```

---

## 5. Scope, Blocks, and Variable Shadowing

A block is a sequence of declarations and statements within matching curly braces `{ ... }`.

An identifier declared in a block is **only visible within that block and any nested inner blocks**.

### The Shadowing Trap
If you declare a variable in an inner block with the same name as a variable in an outer block, the inner variable **shadows** (hides) the outer one:

```go
var Port = 8080 // Outer (package-level)

func main() {
    Port := 9000 // Shadows the outer Port inside main()!
    fmt.Println(Port) // Prints 9000
}
```

#### The Classic Go Junior Mistake with Shadowing:
```go
var data string

if ready {
    // ❌ BUG: Using ':=' creates a NEW local 'data' variable!
    // The outer 'data' remains empty!
    data, err := FetchData() 
}

// 'data' is STILL empty here because the inner 'data' vanished when the if-block ended!
fmt.Println(data) 
```

####  The Correct Solution:
```go
var data string
var err error

if ready {
    data, err = FetchData() // Plain '=' reassigns the existing outer variables!
}
```

---

## 6. Multiple Assignment and the Blank Identifier `_`

Go natively supports multiple assignments in a single statement:

```go
// 1. Multiple initialization
a, b := 1, 2

// 2. Atomic variable swap (no temp variable needed!)
a, b = b, a

// 3. The Blank Identifier: Ignoring unneeded values
// If a function returns two values (result, err) and you only need result:
result, _ := compute() // Discards the second value
```
The blank identifier `_` acts as a write-only discard bucket. The compiler does not complain about `_` being unused.
