# Phase 1: Go Foundations
## Module 4: Functions and Functional Concepts
### Lesson 3: Pass-by-Value Semantics and Memory Copying

---

### A. Lesson Identification
- **Identifier:** `MOD-04-LES-03`
- **Topic:** Pass-by-Value Semantics, Memory Copying, and Argument Evaluation Order
- **Difficulty:** Foundational
- **Prerequisites:** `MOD-04-LES-01`, `MOD-04-LES-02`
- **Learning Objectives:**
  1. Internalize the foundational Go axiom: **Go is strictly pass-by-value (call-by-value)** with zero pass-by-reference.
  2. Understand what happens in memory and CPU registers when arguments are passed to functions.
  3. Master the deterministic left-to-right argument evaluation order guaranteed by the Go Language Specification.
  4. Learn the idiomatic functional state-update pattern (returning new values rather than expecting in-place mutation).

---

### B. Real-World Engineering Problem

In languages with pass-by-reference (such as C++ `void mutate(int& x)` or C# `void Mutate(ref int x)`), calling `process(data)` can silently mutate `data` in the caller's stack frame. 

This creates serious engineering problems:
1. **Unpredictable Call Sites:** Looking at `calculate(order)` does not tell you if `order` is being read or secretly rewritten.
2. **Concurrency Hazards:** In concurrent programs, if multiple threads or goroutines share access to memory passed by reference without explicit synchronization, data races and corrupt state inevitably follow.

**Go solves this by enforcing an uncompromising invariant: Every single function argument is passed by value.**

---

### C. Why the Concept Exists in Go

1. **Memory Isolation:** A function should not be able to inadvertently corrupt memory in its caller's activation frame.
2. **Predictable Code Auditing:** When you see a function call `result := Compute(a, b)`, you are guaranteed that `a` and `b` in the current scope have not changed.
3. **No Undefined Evaluation Order:** In C/C++, compilers can evaluate function arguments in any arbitrary order (left-to-right, right-to-left, or interleaved). Go strictly mandates that all arguments are evaluated from **left to right** before the function is called.

---

### D. Mental Model

Think of passing arguments to a Go function like taking a photocopy of a document:

```text
Caller Frame (main):                  Callee Frame (tryToModify):
+---------------------+               +---------------------+
| original = 42       | --- COPY ---> | n = 42              |
+---------------------+               | n += 100  (n = 142) |
                                      +---------------------+
                                            |
                                      Function exits; callee frame discarded.
Caller Frame (main):
+---------------------+
| original = 42       | (Untouched!)
+---------------------+
```

- When you pass `original` to `tryToModify(n)`, Go creates an exact copy of the bits representing `42`.
- `tryToModify` operates exclusively on its own local copy `n`.
- When `tryToModify` exits, its frame/registers are discarded. `original` in `main` is completely untouched.

---

### E. Core Concepts & Mechanics

#### 1. The Call-by-Value Invariant
In Go, there is **no syntax** to declare a parameter as a pass-by-reference variable.
```go
func Reset(x int) {
    x = 0 // Modifies only the local parameter 'x'
}

func main() {
    val := 100
    Reset(val)
    fmt.Println(val) // Output: 100 (Unchanged!)
}
```

#### 2. The Idiomatic State-Update Pattern
Because Go does not mutate parameters in-place, the standard way to update state is to **return the newly computed value and reassign it at the call site**:

```go
func Deposit(balance, amount int) int {
    return balance + amount
}

func main() {
    wallet := 500
    // Explicit re-assignment at the call site:
    wallet = Deposit(wallet, 250) // wallet is now 750
}
```
*Why this is great engineering:* The call site `wallet = Deposit(wallet, 250)` explicitly announces to anyone reading the code that `wallet` is changing state.

#### 3. Strict Left-to-Right Parameter Evaluation
The Go specification states:
> *"Function and method calls are evaluated in order: first the function value and then all arguments are evaluated from left to right."*

```go
func Compute(a, b, c int) int { return a + b + c }

// Execution order:
// 1. step1() executes first
// 2. step2() executes second
// 3. step3() executes third
// 4. Compute is entered with the evaluated results
result := Compute(step1(), step2(), step3())
```

---

### F. Minimal Runnable Example

The runnable demonstration is in `lessons/04-functions/lesson-03-pass-by-value/main.go`:

```go
package main

import "fmt"

func tryToModify(n int) {
	n += 100
	fmt.Printf("  [Inside tryToModify] Parameter n modified to: %d\n", n)
}

func correctModify(n int) int {
	return n + 100
}

func evalOrder(step string, val int) int {
	fmt.Printf("  Evaluating %s (val = %d)\n", step, val)
	return val
}

func printThree(a, b, c int) {
	fmt.Printf("  Inside printThree: a=%d, b=%d, c=%d\n", a, b, c)
}

func main() {
	original := 42
	fmt.Printf("Before tryToModify: original = %d\n", original)
	tryToModify(original)
	fmt.Printf("After tryToModify:  original = %d (UNMODIFIED!)\n\n", original)

	// Idiomatic pattern: reassign returned value
	original = correctModify(original)
	fmt.Printf("After correctModify: original = %d\n\n", original)

	fmt.Println("Evaluating arguments left-to-right:")
	printThree(
		evalOrder("First", 10),
		evalOrder("Second", 20),
		evalOrder("Third", 30),
	)
}
```

Run command:
```bash
go run lessons/04-functions/lesson-03-pass-by-value/main.go
```

Output:
```text
=== Demo 1: Pass-by-Value Isolation ===
Before tryToModify: original = 42
  [Inside tryToModify] Parameter n modified to: 142
After tryToModify:  original = 42 (UNMODIFIED!)

After correctModify re-assignment: original = 142

=== Demo 2: Argument Evaluation Order ===
Evaluating arguments left-to-right:
  Evaluating First (val = 10)
  Evaluating Second (val = 20)
  Evaluating Third (val = 30)
  Inside printThree: a=10, b=20, c=30
```

---

### G. Internal Execution: Registers and Memory Copying

1. **Primitive Values:** Passing an `int`, `float64`, or `bool` copies the raw binary bits directly into CPU registers (`AX`, `BX`, etc. under ABIInternal). This copy takes 0–1 CPU cycles.
2. **Strings:** A string in Go is a small 2-word header (16 bytes on 64-bit systems: a pointer to backing byte storage + integer length). Passing a string copies only this 16-byte header, not the underlying text! Because string backing data is immutable, this is safe and fast.
3. **Defined Types:** A defined type like `type Cents int64` has the exact same memory representation as its underlying type (`int64`). It is copied as an 8-byte scalar value.

---

### H. Practical Implementation: Account State Machine

```go
type AccountState int

const (
	StateInactive AccountState = iota
	StateActive
	StateSuspended
	StateClosed
)

func Transition(current AccountState, action string) (AccountState, bool) {
	switch action {
	case "ACTIVATE":
		if current == StateInactive {
			return StateActive, true
		}
	case "SUSPEND":
		if current == StateActive {
			return StateSuspended, true
		}
	case "CLOSE":
		if current == StateActive || current == StateSuspended {
			return StateClosed, true
		}
	}
	return current, false // Invalid transition: return existing state unchanged
}
```
Notice how `Transition` cannot mutate `current` in the caller. The caller must explicitly write `state, ok = Transition(state, "ACTIVATE")`. State transitions become explicit and auditable.

---

### I. Incorrect versus Correct Implementation

#### 1. Expecting parameter mutation
```go
// INCORRECT: Expecting parameter to update caller
func ApplyDiscount(price int, discountPct int) {
    price = price - (price * discountPct / 100) // Dead mutation!
}

// CORRECT: Return the computed value
func ApplyDiscount(price int, discountPct int) int {
    return price - (price * discountPct / 100)
}
```

#### 2. Hidden mutation vs. Explicit return
```go
// NON-IDIOMATIC (confusing flow):
func UpdateScore(playerScore int, delta int) { ... }

// IDIOMATIC GO:
score = UpdateScore(score, 50)
```

---

### J. Java and Python Comparison

| Characteristic | Go | Java | Python |
|---|---|---|---|
| **Language Semantic** | Strict **Pass-by-Value** | **Pass-by-Value** (Primitives copied; object references copied) | **Call-by-Object-Sharing** (References passed by value) |
| **Pass-by-Reference** | **Does not exist** | **Does not exist** | **Does not exist** |
| **Mutating Primitives in Function** | Impossible (affects copy only) | Impossible (affects copy only) | Impossible (integers/floats are immutable) |
| **Mutating Containers / Objects** | Not possible with primitives; structs/arrays copied by value (unless using explicit pointers/slices) | Mutating object fields modifies caller's object | Mutating `list` or `dict` in-place modifies caller's object |
| **Evaluation Order** | Strictly **Left-to-Right** | Strictly Left-to-Right | Strictly Left-to-Right |

---

### K. Engineering Decisions

1. **Favor Immutability and Pure Functions:** When a function takes inputs, computes, and returns results without touching outside state, it has zero side effects. It is completely safe to call across multiple concurrent goroutines.
2. **Explicit Assignment:** Writing `balance = DeductFee(balance, fee)` is self-documenting. Any reviewer knows immediately that `balance` is changing.
3. **Pointers are for Module 9:** In Module 9, we will introduce explicit pointers (`*int`, `&x`). Even then, Go remains pass-by-value: the *pointer address itself* is copied by value!

---

### L. Hands-on Exercises

Implement your solutions in `exercises/04-functions/lesson-03-pass-by-value/main.go`. Detailed specifications are in `exercises/04-functions/lesson-03-pass-by-value/exercise.md`.

#### Exercise 1 (Beginner): Value Isolation Drill
- Implement `TryDeposit(balance, amount int)` that increments `balance` inside the function and prints it.
- In `main()`, prove that `currentBalance := 1000` is unchanged after `TryDeposit`.
- Implement `Deposit(balance, amount int) int` that returns `balance + amount`.
- Reassign `currentBalance = Deposit(currentBalance, 500)` and verify the updated balance (`1500`).

#### Exercise 2 (Intermediate): Account State Transition Engine
- Define `type AccountState int` using `iota` (`StateInactive`, `StateActive`, `StateSuspended`, `StateClosed`).
- Implement `Transition(current AccountState, action string) (AccountState, bool)` supporting `"ACTIVATE"`, `"SUSPEND"`, `"REINSTATE"`, and `"CLOSE"`.
- In `main()`, walk through valid state changes and an invalid transition, reassigning `state, ok = Transition(state, action)`.

#### Exercise 3 (Advanced): Strict Argument Evaluation Order
- Implement `traceArg(label string, value int) int` that prints its evaluation.
- Implement `ExecuteOrder(first, second, third int) int` that sums them.
- Call `ExecuteOrder(traceArg("Arg1", 11), traceArg("Arg2", 12), traceArg("Arg3", 13))` and verify the strict left-to-right execution order.

---

### M. Knowledge Verification

1. **Why is it technically incorrect to say that Go supports "pass-by-reference"? How does Go's model differ from C++ references (`int& x`)?**
2. **If a Go function declares `func Update(s string)`, what actually gets copied in memory when passing a string argument into `Update`? Does the underlying text get duplicated in memory?**
3. **In the expression `f(stepA(), stepB(), stepC())`, does Go guarantee which helper function runs first, second, and third? How does this compare to C/C++?**

---

### N. Summary

- **Axiom:** Go is strictly pass-by-value.
- **Isolation:** Modifying a parameter inside a function alters only the local copy.
- **State updates:** Idiomatic Go updates state by returning new values and reassigning at the call site.
- **Evaluation:** Arguments are evaluated strictly left-to-right before function entry.

---

You can now:
1. Implement the exercises in `exercises/04-functions/lesson-03-pass-by-value/main.go` and answer the quiz questions, then reply **`REVIEW MY CODE`**.
2. Or use **`SKIP_NEXT`** to fast-track to `MOD-04-LES-04` (Variadic functions).
3. Or use **`REVISIT_EXERCISE`** to return to earlier skipped exercises (`MOD-04-LES-01` or `MOD-04-LES-02`)!