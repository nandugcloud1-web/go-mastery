# Phase 1: Go Foundations
## Module 4: Functions and Functional Concepts
### Lesson 1: Function Declarations, Parameters, and Multiple Return Values

---

### A. Lesson Identification
- **Identifier:** `MOD-04-LES-01`
- **Topic:** Function Declarations, Signatures, Parameters, and Multiple Return Values
- **Difficulty:** Foundational
- **Prerequisites:** Modules 1 through 3 (`MOD-01` through `MOD-03`)
- **Learning Objectives:**
  1. Master the function declaration syntax and signature structure in Go.
  2. Use parameter type grouping / collapsing (`func f(a, b int)`).
  3. Understand native multiple return values and how to unpack or discard them (`_`).
  4. Understand why Go intentionally excludes function overloading, default arguments, and named parameters.
  5. Understand the internal calling convention (Go 1.17+ register-based ABIInternal vs. legacy ABI0 stack frames).

---

### B. Real-World Engineering Problem

In systems engineering (network protocols, ledger balances, database engines, parsers), operations often yield multiple results naturally:
- Integer division yields both a **quotient** and a **remainder**.
- A map or cache lookup yields the **stored value** and a **status flag** indicating whether the key actually existed.
- An e-commerce line-item calculation yields the **subtotal**, the **tax computed**, and the **grand total**.

In **Java**, methods are restricted to a single return value. To return multiple values, engineers must:
- Allocate intermediate wrapper classes (`Pair<A, B>`, `Tuple`, `Optional`, custom POJOs), creating unnecessary heap allocations and garbage collection (GC) pressure.
- Or pass mutable container objects as parameters to be modified in-place, which violates clean data flow and introduces concurrency bugs.

In **Python**, returning multiple values (`return q, r`) returns a dynamically-typed `tuple`. If a developer writes `res = divide(10, 2)` forgetting to unpack, `res` silently holds `(5, 0)`. The code continues running until an unexpected `TypeError` detonates later at runtime.

---

### C. Why the Concept Exists in Go

Go was designed from the ground up for high-throughput network services and concurrent systems. The language designers wanted:
1. **Zero-Allocation Multiple Returns:** Returning status and data simultaneously without heap allocation.
2. **First-Class Error/Status Signaling:** The idiom `(value, ok)` and `(value, error)` is foundational to Go's explicit error philosophy (which we will build toward in Module 13).
3. **Transparent Call Sites:** By omitting function overloading, default parameter values, and named arguments, reading a Go function call requires zero IDE symbol lookup or guesswork. You always know exactly what function is running and what it requires.

---

### D. Mental Model

Think of a Go function signature as a strict hardware-friendly contract:

```text
func Name(input1, input2 Type) (output1, output2 Type)
```

- **Parameters In:** Strictly positional, strongly typed, and evaluated before function execution.
- **Results Out:** Multiple values are placed directly into CPU registers by the runtime and unpacked simultaneously at the call site into distinct variables.
- **No Tuples:** Go does **not** have a general tuple data type. Multiple returns cannot be stored as a single composite variable—they can only be unpacked into separate variables or forwarded directly to another function expecting those exact types.

---

### E. Core Concepts & Mechanics

#### 1. Function Syntax & Parameter Grouping
When consecutive parameters share the same type, you only need to declare the type once at the end of the group:

```go
// Verbose:
func Add(a int, b int, name string) int

// Idiomatic (type grouping):
func Add(a, b int, name string) int
```

#### 2. Multiple Return Values Syntax
If a function returns a single value, parentheses around the return type are omitted:
```go
func Double(n int) int {
    return n * 2
}
```
If a function returns **two or more values**, the return types **must** be enclosed in parentheses:
```go
func Divide(dividend, divisor int) (int, int, bool) {
    if divisor == 0 {
        return 0, 0, false
    }
    return dividend / divisor, dividend % divisor, true
}
```
*(Omitting parentheses around multiple return types is a compile-time syntax error).*

#### 3. Receiving Return Values & The Blank Identifier (`_`)
At the call site, unpack every returned value:
```go
q, r, ok := Divide(17, 5)
```
If you do not need all return values, explicitly discard the unwanted ones with `_`:
```go
// Keep quotient, discard remainder and ok flag:
q, _, _ := Divide(100, 7)
```

#### 4. The 3 Deliberate Go Exclusions
1. **NO Function Overloading:** You cannot have `func Log(msg string)` and `func Log(msg string, code int)`. Every function in a package must have a unique name (e.g. `Log` and `LogWithCode`). This ensures instant compiler speed and unambiguous reading.
2. **NO Default Parameter Values:** You cannot write `func Connect(port int = 8080)`. Callers must explicitly pass all arguments.
3. **NO Named/Keyword Arguments:** You cannot call `Connect(port: 8080)`. All arguments are strictly positional.

---

### F. Minimal Runnable Example

The runnable demonstration is located at `lessons/04-functions/lesson-01-declarations/main.go`:

```go
package main

import "fmt"

func divide(dividend, divisor int) (int, int, bool) {
	if divisor == 0 {
		return 0, 0, false
	}
	quotient := dividend / divisor
	remainder := dividend % divisor
	return quotient, remainder, true
}

func main() {
	q, r, ok := divide(17, 5)
	if ok {
		fmt.Printf("17 / 5 => Quotient: %d, Remainder: %d\n", q, r)
	}

	// Discard remainder using '_'
	quotientOnly, _, _ := divide(100, 7)
	fmt.Printf("100 / 7 (quotient only): %d\n", quotientOnly)
}
```

Run command:
```bash
go run lessons/04-functions/lesson-01-declarations/main.go
```

Output:
```text
=== Demo 1: Single Return & Grouped Parameters ===
15 + 27 = 42

=== Demo 2: Multiple Return Values (Quotient, Remainder, OK) ===
17 / 5 => Quotient: 3, Remainder: 2 (success: true)
10 / 0 => Failed as expected (division by zero prevented)
100 / 7 (quotient only, remainder discarded): 14
```

---

### G. Internal Execution: Register-Based Calling Convention (ABIInternal)

- **Go 1.0 – 1.16 (ABI0):** Historically, Go used a pure stack-based calling convention. Every parameter and return value had to be pushed and popped from stack memory frames on function invocation.
- **Go 1.17+ (ABIInternal):** On 64-bit architectures (AMD64, ARM64), Go uses a **register-based ABI**:
  - Up to **9 integer/pointer registers** (`AX`, `BX`, `CX`, `DI`, `SI`, `R8`, `R9`, `R10`, `R11` on x86-64) and **15 floating-point registers** (`X0`–`X14`) are used to pass arguments AND receive return values.
  - When `divide(17, 5)` returns `(3, 2, true)`, the runtime places `3` into register `AX`, `2` into `BX`, and `1` (true) into `CX`.
  - **Result:** Multiple return values in Go do **not allocate memory on the heap**. They have zero garbage collection impact and are executed directly at raw CPU register speed.

---

### H. Practical Implementation: E-Commerce Pricing Engine

```go
func calculatePricing(unitPriceCents, quantity, discountBps int) (int, int, int) {
	subtotal := unitPriceCents * quantity
	discount := (subtotal * discountBps) / 10000
	total := subtotal - discount
	return subtotal, discount, total
}
```
Notice how returning `(subtotal, discount, total)` communicates the full financial breakdown atomically to the caller without needing a dedicated heap-allocated struct.

---

### I. Incorrect versus Correct Implementation

#### 1. Missing parentheses around multiple returns
```go
// INCORRECT: Syntax error at compile time
func Divide(a, b int) int, int, bool { ... }

// CORRECT: Mandatory parentheses
func Divide(a, b int) (int, int, bool) { ... }
```

#### 2. Treating multiple returns as a tuple variable
```go
// INCORRECT: Go has no generic tuple type
res := Divide(10, 2) 
// Compiler error: multiple-value Divide() in single-value context

// CORRECT: Unpack into distinct variables
q, r, ok := Divide(10, 2)
```

#### 3. Using sentinel values (magic numbers) instead of status booleans
```go
// NON-IDIOMATIC: Returning -1 to indicate error
func Divide(a, b int) int {
    if b == 0 { return -1 } // Ambiguous! What if the real answer is -1?
    return a / b
}

// IDIOMATIC GO: Return value and status indicator
func Divide(a, b int) (int, bool) {
    if b == 0 { return 0, false }
    return a / b, true
}
```

---

### J. Java and Python Comparison

| Characteristic | Go | Java | Python |
|---|---|---|---|
| **Multiple Returns** | Native via register-based ABI (zero heap allocations) | Not supported (requires `Record`, `Pair`, or wrapper class) | Returns a dynamically allocated `tuple` |
| **Function Overloading** | **No** (every function name must be unique) | **Yes** (resolved by signature at compile time) | **No** (later `def` silently overwrites earlier `def`) |
| **Default Arguments** | **No** (all arguments are mandatory) | **No** (emulated via method overloading) | **Yes** (`def f(x=10):`, prone to mutable default trap) |
| **Named / Keyword Args**| **No** (strictly positional) | **No** | **Yes** (`f(port=8080)`) |
| **Call Site Checking** | Compile-time arity and type enforcement | Compile-time arity and type enforcement | Runtime `TypeError` if arity mismatches |

---

### K. Engineering Decisions & Guidelines

1. **Keep Multiple Returns to 3 or Fewer:** Returning 2 values (e.g. `(result, error)` or `(result, ok)`) or 3 values (e.g. `(quotient, remainder, ok)`) is idiomatic. Returning 5 or 6 primitive values hurts readability at the call site (`a, b, c, d, e, f := Compute()`). In that case, later modules teach bundling parameters into a struct.
2. **Never Ignore Return Values Silently:** When a function returns a status or boolean flag, always evaluate it before consuming the returned data.
3. **Use Explicit Function Names:** Instead of wishing for overloading, choose clear function names: `NewServer()`, `NewServerWithTimeout(t int)`.

---

### L. Hands-on Exercises

Implement your solutions in `exercises/04-functions/lesson-01-declarations/main.go`. Detailed specifications are in `exercises/04-functions/lesson-01-declarations/exercise.md`.

#### Exercise 1 (Beginner): Safe Division with Status Flag
Implement `SafeDivide(dividend, divisor int) (int, int, bool)`:
- If `divisor == 0`, return `0, 0, false`.
- Otherwise, compute quotient and remainder, and return `quotient, remainder, true`.
- In `main()`, test `(25, 4)` printing both, test `(10, 0)` checking false, and test `(100, 3)` discarding remainder with `_`.

#### Exercise 2 (Intermediate): Invoice Line Item Calculator
Implement `CalculateInvoiceLine(unitPriceCents, quantity, taxRatePercent int) (int, int, int, bool)`:
- Validate: if `unitPriceCents <= 0 || quantity <= 0 || taxRatePercent < 0`, return `0, 0, 0, false`.
- Compute: `subtotal = unitPriceCents * quantity`, `tax = (subtotal * taxRatePercent) / 100`, `total = subtotal + tax`.
- Return `subtotal, tax, total, true`.
- Test in `main()` with valid inputs (`1500` cents, `3` qty, `8`% tax) and invalid inputs.

#### Exercise 3 (Advanced): Four-Score Statistical Summary
Implement `SummarizeScores(s1, s2, s3, s4 int) (int, int, int, int)`:
- Collapse parameter types: `(s1, s2, s3, s4 int)`.
- Use Go's built-in `min` and `max` to find the minimum and maximum scores.
- Compute sum and integer average (`sum / 4`).
- Return `minScore, maxScore, sum, avg`.
- In `main()`, test with `(85, 92, 78, 95)` and print all four values.

---

### M. Knowledge Verification

Before or alongside writing your exercises, answer these 3 conceptual questions:

1. **Why does Go deliberately prohibit function overloading (unlike Java)? What engineering benefit does this design choice provide when maintaining large codebases?**
2. **If function `Foo()` returns `(int, string)`, why does writing `result := Foo()` cause a compilation error in Go, whereas in Python `result = foo()` is valid?**
3. **What is the performance difference between returning multiple values in Go versus returning an object containing multiple fields in Java? (Hint: consider the Go 1.17+ register-based ABI and garbage collection).**

---

### N. Summary

- **Declaration:** `func Name(params) (returns) { ... }`
- **Grouped Parameters:** `func F(a, b, c int)` collapses repetitive types.
- **Multiple Returns:** Placed directly into CPU registers (ABIInternal) without heap allocations.
- **Unpacking:** Must receive each return value individually or discard with `_`.
- **Exclusions:** No overloading, no default arguments, no keyword arguments.

Once you have implemented your code in `exercises/04-functions/lesson-01-declarations/main.go`, reply with your code or answers and say **`REVIEW MY CODE`**! Or, if you want to fast-track forward, use **`SKIP_NEXT`**.