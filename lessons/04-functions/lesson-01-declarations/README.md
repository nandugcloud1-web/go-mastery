# Module 4, Lesson 1: Function Declarations, Parameters, and Multiple Return Values

- **Identifier:** `MOD-04-LES-01`
- **Difficulty:** Foundational
- **Prerequisites:** `MOD-01` through `MOD-03`
- **Estimated Study Time:** 25-30 minutes

---

## 1. Real-World Engineering Problem

In systems programming (payment processing, network parsers, database access, storage engines), an operation frequently produces more than one output:
- Dividing integers produces both a **quotient** and a **remainder**.
- Querying a key produces the **value** and a **found boolean flag** (`ok`).
- Calculating an invoice item produces a **subtotal**, a **tax amount**, and a **grand total**.

In languages like **Java**, methods can return only one value:
- Engineers are forced to create intermediate wrapper classes (`Pair<A, B>`, `Tuple`, `Result`), which allocate heap objects and increase garbage collection pressure.
- Alternatively, engineers pass mutable objects or arrays into the method to receive output, mutating caller state and introducing subtle bugs.

In **Python**, functions return multiple values as a tuple (`return a, b`):
- Tuples are dynamically typed and unpack at runtime.
- If a caller writes `res = divide(10, 2)` forgetting to unpack, `res` silently becomes a tuple `(5, 0)`, deferring type and logic errors downstream.

**Go solves this cleanly at the language and compiler level with native multiple return values.**

---

## 2. Function Declaration Syntax

A Go function declaration has the following formal structure:

```go
func FunctionName(param1 Type1, param2 Type2) (return1 Type3, return2 Type4) {
    // Function body
    return val1, val2
}
```

### Parameter Type Collapsing (Grouping)
When two or more consecutive parameters share the same type, you only need to write the type once for the last parameter:

```go
// Long form:
func Add(a int, b int, name string) int

// Idiomatic, collapsed form:
func Add(a, b int, name string) int
```

### Single Return vs. Multiple Returns Parentheses Rule
- If a function returns **only one value**, parentheses around the return type are optional and conventionally omitted:
  ```go
  func Square(x int) int { return x * x }
  ```
- If a function returns **two or more values**, parentheses are **mandatory**:
  ```go
  // Compile error if parentheses are omitted!
  func Divide(dividend, divisor int) (int, int, bool) {
      if divisor == 0 {
          return 0, 0, false
      }
      return dividend / divisor, dividend % divisor, true
  }
  ```

---

## 3. Receiving Multiple Return Values

At the call site, multiple return values are unpacked simultaneously into distinct variables:

```go
q, r, ok := Divide(17, 5)
```

### Discarding Values with the Blank Identifier (`_`)
If you only care about specific return values, use the blank identifier `_` to discard the unwanted ones without compiler errors:

```go
// Only keep quotient; discard remainder and ok flag:
q, _, _ := Divide(100, 7)
```

### Critical Rule: No First-Class Tuples in Go
Go does **not** have a generic tuple type. You **cannot** do:
```go
result := Divide(10, 2) // COMPILE ERROR: multiple-value Divide() in single-value context
```
Multiple return values can only be:
1. Unpacked into separate variables at assignment (`q, r, ok := ...`).
2. Passed directly as arguments to another function whose input parameters match the return types exactly (e.g. `fmt.Println(Divide(10, 2))`).

---

## 4. Fundamental Go Invariants: What Go Intentionally Excludes

To maintain clarity, fast compilation, and simple code navigation, Go explicitly prohibits three common OOP/scripting features:

| Excluded Feature | How Other Languages Do It | Go's Philosophy & Replacement |
|---|---|---|
| **Function Overloading** | Java: `add(int, int)` and `add(int, int, int)` | **Prohibited.** Every function must have a distinct, self-describing name (e.g., `Add` vs. `AddThree`). Readers always know exactly which function is being invoked without IDE type-resolution. |
| **Default Parameter Values** | Python: `def connect(timeout=30)` | **Prohibited.** Callers must explicitly supply all parameters, or use configuration structs / functional options (covered in later modules). |
| **Named / Keyword Arguments**| Python: `connect(port=80, host="a")` | **Prohibited.** Arguments are strictly positional. |

---

## 5. Runtime & Compiler Internals: Register-Based ABI

Historically (Go 1.0 to Go 1.16), Go used a **stack-based calling convention** (ABI0): all arguments and return values were copied into stack memory on function entry and exit.

Since **Go 1.17+**, Go features an internal **register-based calling convention** (ABIInternal) on AMD64, ARM64, and other 64-bit architectures:
- Up to **9 integer/pointer registers** (`AX`, `BX`, `CX`, `DI`, `SI`, `R8`, `R9`, `R10`, `R11` on x86-64) and **15 floating-point registers** (`X0`-`X14`) are used directly to pass arguments and receive return values.
- **Zero Heap Allocations:** Returning `(int, int, bool)` places the values directly into registers `AX`, `BX`, and `CX`. No heap allocation, no pointer chasing, and zero garbage collection overhead.
- This makes returning multiple values just as fast (and often faster) than returning a pointer to a struct.

---

## 6. Java and Python Comparison

### Java:
```java
// Requires an auxiliary class or Record
public record DivResult(int quotient, int remainder, boolean ok) {}

public DivResult divide(int dividend, int divisor) {
    if (divisor == 0) return new DivResult(0, 0, false);
    return new DivResult(dividend / divisor, dividend % divisor, true);
}
```
*Trade-off:* Requires class boilerplate or creates heap garbage for every call.

### Python:
```python
def divide(dividend, divisor):
    if divisor == 0:
        return 0, 0, False
    return dividend // divisor, dividend % divisor, True

# Caller:
q, r, ok = divide(17, 5) # unpacked tuple
```
*Trade-off:* Dynamically typed; caller can accidentally assign `res = divide(...)` without unpacking, causing runtime type bugs.

### Go:
```go
func Divide(dividend, divisor int) (int, int, bool) {
    if divisor == 0 {
        return 0, 0, false
    }
    return dividend / divisor, dividend % divisor, true
}

// Caller:
q, r, ok := Divide(17, 5)
```
*Advantage:* Statically typed, zero allocations, checked at compile time.
