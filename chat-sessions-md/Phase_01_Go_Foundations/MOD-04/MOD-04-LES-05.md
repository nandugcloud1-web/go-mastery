# Phase 1: Go Foundations
## Module 4: Functions and Functional Concepts
### Lesson 5: First-Class Functions, Closures, and Captured State

---

### A. Lesson Identification
- **Identifier:** `MOD-04-LES-05`
- **Topic:** First-Class Functions, Anonymous Functions, Closures, and Compiler Escape Analysis
- **Difficulty:** Intermediate
- **Prerequisites:** `MOD-04-LES-01` through `MOD-04-LES-04`
- **Learning Objectives:**
  1. Understand functions as first-class values and define custom function types (`type Op func(int) int`).
  2. Write anonymous function literals and Immediately Invoked Function Expressions (IIFEs).
  3. Master closures: how functions close over and encapsulate outer lexical variables.
  4. Understand compiler escape analysis: why captured variables are moved to the heap.
  5. Share captured mutable state across multiple closure instances.

---

### B. Real-World Engineering Problem

In production systems, you frequently need swappable, configurable units of business logic:
- **Middleware & Decorators:** Wrapping HTTP handlers with authentication, rate-limiting, or logging without modifying handler code.
- **Data Filtering & Transformation:** Applying arbitrary filtering conditions or transformations across collections without duplicating loop mechanics.
- **Stateful Generators & Rate Limiters:** Creating stateful worker functions that encapsulate private counters, tokens, or configuration without polluting package-level global state.

In traditional Java (prior to Java 8), achieving this required creating full class instances implementing single-method interfaces (`Runnable`, `Comparator`, Strategy Pattern).

In Go, **functions are first-class values**. You can pass them as arguments, return them from other functions, assign them to variables, and bind them to private lexical state.

---

### C. Why the Concept Exists in Go

1. **Lightweight Behavior Abstraction:** Functions can be passed directly without the ceremony of defining single-method interfaces or classes.
2. **Encapsulation Without Global Variables:** A closure can hold private state (e.g., an ID sequence generator or rate-limit bucket) that nobody outside the closure can tamper with.
3. **Safe Memory Management:** The Go compiler's escape analysis automatically detects when a closure outlives its enclosing function and promotes the captured variables to the heap.

---

### D. Mental Model

Think of a closure as a function bundled together with a backpack containing the variables it needs from its surrounding scope:

```text
makeCounter(initial = 0)
   |
   +---> Allocates 'count' on Heap (survives makeCounter exit)
   |
   +---> Returns anonymous func() int
            +------------------------------+
            | Code: count++; return count  |
            | Pointer -> [count on heap]   |  <-- Backpack!
            +------------------------------+
```

When you call `counter()`, it reaches into its backpack, reads and increments the heap-allocated `count`, and returns the new value.

---

### E. Core Concepts & Mechanics

#### 1. Functions as Values and Defined Types
Every function signature forms a distinct type: `func(int) int`. You can create named type aliases for clarity:

```go
type Transformer func(int) int

func Apply(val int, op Transformer) int {
    return op(val)
}
```

#### 2. Anonymous Functions & IIFEs
Functions can be declared inline without an identifier:
```go
// Assigned to variable:
double := func(x int) int { return x * 2 }

// Immediately Invoked Function Expression (IIFE):
func(msg string) {
    fmt.Println(msg)
}("System booting...")
```

#### 3. Closures: Capturing Outer State
When an inner function references a variable declared in an enclosing scope:
```go
func MakeCounter(initial int) func() int {
    count := initial // Local variable

    return func() int {
        count++ // Mutates outer variable directly!
        return count
    }
}
```
Each call to `MakeCounter` creates an **isolated** instance:
```go
c1 := MakeCounter(0)
c2 := MakeCounter(100)
c1() // 1
c1() // 2
c2() // 101 (independent from c1)
```

#### 4. Shared State Across Multiple Closures
Multiple closures created in the same scope share the **exact same** captured variable:
```go
func MakeAccount(initial int) (deposit func(int) int, withdraw func(int) int) {
    balance := initial

    deposit = func(amount int) int { balance += amount; return balance }
    withdraw = func(amount int) int { balance -= amount; return balance }

    return deposit, withdraw
}
```
Calling `deposit(500)` updates `balance`, and the subsequent `withdraw(200)` reads the updated `balance`.

---

### F. Minimal Runnable Example

The runnable demonstration is in `lessons/04-functions/lesson-05-closures/main.go`:

```go
package main

import "fmt"

func makeCounter(initial int) func() int {
	count := initial
	return func() int {
		count++
		return count
	}
}

func makeAccount(initialBalance int) (func(int) int, func(int) (int, bool)) {
	balance := initialBalance

	deposit := func(amount int) int {
		balance += amount
		return balance
	}

	withdraw := func(amount int) (int, bool) {
		if amount > balance {
			return balance, false
		}
		balance -= amount
		return balance, true
	}

	return deposit, withdraw
}

func main() {
	// Independent closures
	cA := makeCounter(0)
	cB := makeCounter(100)
	fmt.Printf("cA: %d, cA: %d\n", cA(), cA()) // 1, 2
	fmt.Printf("cB: %d\n", cB())               // 101

	// Shared state closures
	deposit, withdraw := makeAccount(1000)
	fmt.Printf("Deposited 500 -> Balance: %d\n", deposit(500)) // 1500
	bal, ok := withdraw(300)
	fmt.Printf("Withdrew 300  -> Balance: %d (ok: %t)\n", bal, ok) // 1200, true
}
```

Run command:
```bash
go run lessons/04-functions/lesson-05-closures/main.go
```

Output:
```text
=== Demo 1: First-Class Functions as Variables ===
applyOperation(21, double) = 42
applyOperation(100, +50) = 150

=== Demo 2: Immediately Invoked Function Expression (IIFE) ===
Initialized temporary context for: Go 1.27

=== Demo 3: Closures and State Encapsulation ===
Counter A: 1
Counter A: 2
Counter B: 101
Counter A: 3
Counter B: 102

=== Demo 4: Shared Captured State across Multiple Closures ===
Deposited $500 -> Balance: $1500
Withdrew  $300 -> Balance: $1200 (success: true)
Withdrew $5000 -> Balance: $1200 (success: false - rejected!)
```

---

### G. Internal Execution: Escape Analysis (`moved to heap`)

When compiling `makeCounter`:
```bash
go build -gcflags="-m" lessons/04-functions/lesson-05-closures/main.go
```

The Go compiler outputs:
```text
main.go:17:2: moved to heap: count
main.go:19:9: func literal escapes to heap
main.go:27:2: moved to heap: balance
```

- **Stack vs Heap:** Normally, local variables live on the stack and are destroyed when the function returns.
- **Escape Analysis:** The compiler detects that `count` is referenced by an anonymous function that escapes the scope of `makeCounter`.
- **Automatic Heap Promotion:** The compiler automatically allocates `count` on the **heap**! No manual `malloc` or memory management is needed.
- **Under the Hood:** A closure value is a 2-word structure: a pointer to the function instructions, and a pointer to the captured heap context.

---

### H. Practical Implementation: Token Bucket Rate Limiter

```go
func MakeTokenBucket(capacity int) (take func() bool, refill func(tokens int)) {
	tokens := capacity

	take = func() bool {
		if tokens > 0 {
			tokens--
			return true
		}
		return false
	}

	refill = func(count int) {
		tokens = min(capacity, tokens+count)
	}

	return take, refill
}
```
*Why this is great engineering:* The variable `tokens` is completely private. No outside code can arbitrarily alter `tokens` except by calling `take()` or `refill()`.

---

### I. Incorrect versus Correct Implementation

#### 1. Trying to reuse unassigned function variables
```go
// INCORRECT: nil function call panics at runtime
var handler func(int) int
handler(42) // RUNTIME PANIC: runtime error: invalid memory address or nil pointer dereference

// CORRECT: Initialize before calling
handler = func(x int) int { return x + 1 }
handler(42)
```

#### 2. Declaring unnecessary global variables instead of closures
```go
// ANTI-PATTERN: Polluting package namespace with mutable global state
var globalSeqID = 0
func NextID() int { globalSeqID++; return globalSeqID }

// IDIOMATIC GO: Encapsulate state inside a closure
func NewIDGenerator() func() int {
    seq := 0
    return func() int { seq++; return seq }
}
```

---

### J. Java and Python Comparison

| Characteristic | Go | Java | Python |
|---|---|---|---|
| **Mutating Captured Variables** | **Fully supported** (moved to heap automatically) | **Prohibited** (must be `final` or effectively final) | Requires explicit `nonlocal` keyword |
| **Memory Allocation** | Automatic escape analysis promotes to heap | Allocated as heap object (`AtomicInteger` or array) | Python references exist as heap objects |
| **Function Types** | Native distinct types: `func(int) int` | Functional Interfaces (`Function<T, R>`) | Dynamic (first-class callable) |
| **Nil Function Call** | Runtime panic | `NullPointerException` | `TypeError: 'NoneType' object is not callable` |

---

### K. Engineering Decisions

1. **Use Closures for Private State Encapsulation:** Encapsulate stateful sequences, generators, or middleware without exposing mutable global variables.
2. **Be Mindful of Allocation Costs in Hot Paths:** Because captured variables escape to the heap, creating closures inside tight microsecond loops triggers garbage collection. Prefer standard functions or structs when micro-optimizing.
3. **Name Public Function Signatures:** Always use `type Predicate func(item int) bool` when designing public library APIs for cleaner `go doc` and readable compiler diagnostics.

---

### L. Hands-on Exercises

Implement your solutions in `exercises/04-functions/lesson-05-closures/main.go`. Detailed specifications are in `exercises/04-functions/lesson-05-closures/exercise.md`.

#### Exercise 1 (Beginner): Higher-Order Predicate Counting
- Define `type FilterPredicate func(val int) bool`.
- Implement `CountMatching(limit int, predicate FilterPredicate) int` that counts how many numbers from `1` to `limit` satisfy the predicate.
- Test in `main()` counting even numbers up to 10 (`5`) and numbers greater than 7 up to 10 (`3`).

#### Exercise 2 (Intermediate): Stateful Accumulator Closure
- Implement `MakeAccumulator(start int) func(delta int) int`.
- Returned closure adds `delta` to its internal `total` and returns the new total.
- Test in `main()` with two independent accumulators (`acc1` starting at 100, `acc2` starting at 0) to prove state isolation.

#### Exercise 3 (Advanced): Shared-State Token Bucket Rate Limiter
- Implement `MakeTokenBucket(capacity int) (take func() bool, refill func(tokens int))`.
- `take()` decrements tokens if available; returns `false` when exhausted.
- `refill()` adds tokens, clamped at `capacity` using `min`.
- Test in `main()` exhausting a bucket of 3 tokens, attempting a 4th take, refilling by 2, and verifying subsequent takes.

---

### M. Knowledge Verification

1. **In Java, why does the compiler reject modifying a local variable inside a lambda unless it is `final` or effectively final? How does Go's compiler solve this problem?**
2. **What does the Go compiler's escape analysis message `"moved to heap: count"` mean? Why does `count` have to be moved to the heap when captured by a closure?**
3. **If two closures are returned by the same function (e.g. `deposit` and `withdraw`), do they each have their own separate copy of `balance`, or do they mutate the same memory? Explain why.**

---

### N. Summary

- **First-class functions:** Functions can be stored in variables, passed, and returned.
- **Function types:** Defined with `type Name func(params) returns`.
- **Closures:** Functions that capture and bind to outer lexical scope variables.
- **Escape analysis:** The compiler moves captured variables from the stack to the heap.
- **What comes next:** `MOD-04-LES-06: Defer fundamentals, execution order, and argument evaluation` (the final lesson of Module 4!).

---

You can now:
1. Implement the exercises in `exercises/04-functions/lesson-05-closures/main.go` and answer the quiz questions, then reply **`REVIEW MY CODE`**.
2. Or use **`SKIP_NEXT`** to fast-track to `MOD-04-LES-06` (Defer fundamentals).
3. Or use **`REVISIT_EXERCISE`** to return to earlier skipped exercises (`MOD-04-LES-01` through `LES-04`)!