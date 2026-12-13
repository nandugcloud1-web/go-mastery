# Module 3, Lesson 3: All Forms of `for` Loops — The Unified Looping Construct

---

### A. Lesson Identification
- **Module Number:** `03` (Control Flow)
- **Lesson Number:** `MOD-03-LES-03`
- **Topic:** All Forms of `for` Loops: The 3-Component Loop, Single-Condition (While-Style) Loop, Infinite Loops, Multiple Variables in Headers, and `break`/`continue`
- **Difficulty Level:** Foundational
- **Prerequisites:** `MOD-03-LES-01` & `MOD-03-LES-02`
- **Learning Objectives:**
  1. Understand why Go has **only ONE looping keyword: `for`** (no `while`, no `do-while`).
  2. Master the classic 3-component loop: `for init; condition; post { ... }`.
  3. Master the single-condition loop (Go's `while` equivalent): `for condition { ... }`.
  4. Master the infinite loop: `for { ... }` with `break` and `continue`.
  5. Use multiple variables in the loop header via multi-variable assignments (`left, right = left+1, right-1`).

---

### B. Real-World Problem
Repetition is essential across software engineering: polling a network socket, reading streaming bytes from disk, retrying a transient database timeout with exponential backoff, or walking through arrays:

- **In Java & C/C++:** Languages provide three separate looping constructs: `for (int i = 0; i < n; i++)`, `while (condition)`, and `do { ... } while (condition)`. Having three constructs introduces boilerplate and syntax variations for identical looping logic.
- **In Python:** Developers use `for item in iterable:` and `while condition:`. Infinite loops require writing `while True:`.

Go adheres to its core philosophy of **radical simplicity and orthogonality**:
> **There is only ONE looping keyword in Go: `for`.**

Go has no `while` keyword and no `do-while` keyword. Every repetition pattern in computer science—from basic counter loops to while loops, retry loops, and infinite event loops—is expressed using variations of `for`.

---

### C. Why the Concept Exists
1. **One Way to Do Things:** By unifying all looping under `for`, you never have to choose between `while`, `do-while`, or `for`.
2. **Flexible Syntax:** Omit what you don't need:
   - Need a counter? Include `init`, `condition`, and `post`.
   - Need a while loop? Omit `init` and `post`.
   - Need an infinite loop? Omit everything.
3. **No Redundant Keywords:** Fewer keywords (25 total) means a cleaner language grammar and faster compilation.

---

### D. Mental Model: The Three Forms of `for`

```text
┌─────────────────────────────────────────────────────────────┐
│                   The Universal 'for'                       │
└──────────────────────────────┬──────────────────────────────┘
                               │
       ┌───────────────────────┼───────────────────────┐
       ▼                       ▼                       ▼
[ 3-Component Form ]  [ Single-Condition Form ] [ Infinite Form ]
for init; cond; post   for condition {          for {
  // Classic counter     // Go's 'while' loop     // Infinite loop
  for i:=0; i<5; i++     for n > 0 { n /= 2 }     for { if done { break } }
```

---

### E. Syntax and Language Rules

#### 1. The Classic 3-Component Loop
```go
for i := 0; i < 5; i++ {
    fmt.Println(i)
}
```
- **Init statement (`i := 0`):** Runs once before the first iteration. Variable `i` is scoped strictly to the loop block.
- **Condition (`i < 5`):** Evaluated before *every* iteration. If `false`, the loop terminates.
- **Post statement (`i++`):** Runs at the end of each iteration, before the condition is re-checked.

#### 2. The Single-Condition Loop (Go's `while`)
When you only need a condition, simply omit the `init`, `post`, and semicolons:
```go
// Equivalent to Java's 'while (n > 0)' or Python's 'while n > 0:'
for n > 0 {
    fmt.Println(n)
    n /= 2
}
```

#### 3. The Infinite Loop
When building servers, event loops, or retry handlers, omit all three components:
```go
// Equivalent to Java's 'while (true)' or Python's 'while True:'
for {
    msg := pollQueue()
    if msg == "QUIT" {
        break // Exits the loop!
    }
    process(msg)
}
```

#### 4. Loop Control: `break` and `continue`
- **`continue`**: Skips the rest of the current iteration and jumps to the post statement (`i++`) or re-evaluates the condition.
- **`break`**: Terminates the innermost loop immediately.

#### 5. Multiple Variables in Loop Headers
Go allows declaring multiple variables in `init` and updating them in `post` via multiple assignment:
```go
// Two-pointer traversal:
for left, right := 0, 10; left < right; left, right = left+1, right-1 {
    fmt.Printf("left: %d, right: %d\n", left, right)
}
```
⚠️ **Important Rule:** You **cannot** write `left++, right--` in the post statement because `++` is a statement in Go, not an expression! You must write `left, right = left+1, right-1`.

---

### F. Minimal Runnable Example

We have placed this demonstration in `lessons/03-control-flow/lesson-03-for-loops/main.go`:

```go
package main

import "fmt"

func main() {
	// 1. Classic 3-component:
	for i := 1; i <= 3; i++ {
		fmt.Printf("3-component i = %d\n", i)
	}

	// 2. Single-condition (while-style):
	countdown := 3
	for countdown > 0 {
		fmt.Printf("Countdown: %d\n", countdown)
		countdown--
	}

	// 3. Infinite loop with break and continue:
	count := 0
	for {
		count++
		if count%2 != 0 {
			continue // Skip odd numbers
		}
		fmt.Printf("Even count: %d\n", count)
		if count >= 6 {
			break // Stop
		}
	}
}
```

#### Run with:
```powershell
go run .\lessons\03-control-flow\lesson-03-for-loops\main.go
```

---

### G. Java and Python Comparison

| Feature | Go | Java | Python |
|---|---|---|---|
| **Loop keywords** | **`for` only** (1 keyword) | `for`, `while`, `do-while` (3 keywords) | `for`, `while` (2 keywords) |
| **`while` equivalent** | `for condition { ... }` | `while (condition) { ... }` | `while condition:` |
| **Infinite loop** | `for { ... }` | `while (true) { ... }` | `while True:` |
| **Parentheses around header** | **Forbidden** (`for i < 5`) | Mandatory (`for (int i = 0; i < 5; i++)`) | Optional (`while (i < 5):`) |
| **Braces `{ ... }`** | **Mandatory** | Optional for 1-line loops | Indentation-based |

---

### H. Hands-On Exercises

Your exercise workspace has been created at:
- **Exercise Spec:** `exercises/03-control-flow/lesson-03-for-loops/exercise.md`
- **Starter File:** `exercises/03-control-flow/lesson-03-for-loops/main.go`

#### Exercise 1: Classic 3-Component Loop (Multiplication Table)
In `exercises/03-control-flow/lesson-03-for-loops/main.go`, implement `PrintMultiplicationTable(n int, upTo int)`:
- Using a 3-component loop (`for i := 1; i <= upTo; i++`), print each line: `fmt.Printf("%d x %d = %d\n", n, i, n*i)`.
- Test with `PrintMultiplicationTable(7, 5)` (prints 7x1 through 7x5).

#### Exercise 2: Single-Condition While Loop (Collatz Conjecture Steps)
Implement `CountCollatzSteps(n int)` using a single-condition loop `for n > 1`:
- While `n > 1`:
  - If `n` is even (`n%2 == 0`): `n = n / 2`
  - If `n` is odd: `n = 3*n + 1`
  - Increment a `steps` counter.
- Print the total steps. Test with `n = 6` (takes 8 steps) and `n = 1` (takes 0 steps).

#### Exercise 3: Infinite Loop with Exponential Backoff Simulator
Implement `SimulateRetry(maxRetries int)`:
- Start `attempt := 0` and `delayMs := 100`.
- Use an infinite loop `for { ... }`:
  - Increment `attempt++`.
  - Print `fmt.Printf("Attempt %d: waiting %dms...\n", attempt, delayMs)`.
  - Double the delay: `delayMs *= 2`.
  - If `attempt == 3`: print `"Success: Connected on attempt 3!"` and `break`.
  - If `attempt >= maxRetries`: print `"Failure: Exceeded maximum retries."` and `break`.
- Test with `SimulateRetry(5)` (succeeds) and `SimulateRetry(2)` (fails).

#### Exercise 4: Code Reading (Post Statement Invariant)
Look at this loop header. Will it compile? If not, what exact compilation error occurs, and why?
```go
for i, j := 0, 10; i < j; i++, j-- {
    fmt.Println(i, j)
}
```

---

### I. Knowledge Verification
1. **Language Simplicity:** Why did Go omit the `while` and `do-while` keywords found in Java, C, and Python? How do you write a `while` loop in Go?
2. **Loop Scoping:** If you write `for i := 0; i < 5; i++ { ... }`, can you access `i` after the closing brace `}` of the loop?
3. **Infinite Loops:** How do you write an infinite loop in Go? What two statements are typically used to exit or skip iterations in an infinite loop?

---

### J. Summary
- **Key Takeaways:** `for` is the only looping keyword in Go. It supports 3-component (`for init; cond; post`), single-condition (`for cond`), and infinite (`for { }`) forms. `break` exits; `continue` skips to the next iteration.
- **Rule of Thumb:** Use `for condition` whenever you would have reached for `while` in Java or Python.
- **What Comes Next:** `MOD-03-LES-04`: Iteration with `range` — slices, maps, strings, integer ranges (Go 1.22+), and modern loop-variable semantics.

---

**Next step:** Implement the exercises in `exercises/03-control-flow/lesson-03-for-loops/main.go`, test them with `go run`, and reply with your answers to the Knowledge Verification and code-reading questions!