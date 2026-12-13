# Module 3, Lesson 2: Switch Statements — Expression Switches, Tagless Switches, and Fallthrough

---

### A. Lesson Identification
- **Module Number:** `03` (Control Flow)
- **Lesson Number:** `MOD-03-LES-02`
- **Topic:** Switch Statements: Expression Switches, Automatic Break Behavior, Comma-Separated Multi-Cases, Tagless Switches (`switch true`), Switch-with-Initialization, and `fallthrough`
- **Difficulty Level:** Foundational
- **Prerequisites:** `MOD-03-LES-01`
- **Learning Objectives:**
  1. Understand why Go switches **break automatically** (eliminating the fallthrough bugs of Java and C).
  2. Use comma-separated case lists (`case 1, 2, 3:`) for multi-value matching.
  3. Master **tagless switches** as an idiomatic replacement for complex `if-else-if` chains.
  4. Use switch-with-initialization statements to keep variables scoped.
  5. Understand the mechanics and dangers of the explicit `fallthrough` keyword.

---

### B. Real-World Problem
In backend systems and API routing, code frequently branches based on HTTP methods, status codes, file extensions, or system load thresholds:

- **In Java & C/C++:** The traditional `switch` has a dangerous default: **fallthrough by default**. If a developer forgets a `break;` statement, execution silently bleeds into subsequent cases. This design has caused high-profile security vulnerabilities (such as unintended privilege escalations). Older Java versions also restricted switches to constants or primitives only.
- **In Python:** Python historically had no `switch` statement, forcing developers to write long, repetitive `if ... elif ... elif ... else` ladders or dictionary lookup tables.

Go completely redesigned `switch` to make it safe, flexible, and expressive:
- **Cases break automatically:** Execution terminates after the matched case. You never have to write `break` at the end of a case.
- **Multiple matches per case:** Comma-separated values are native: `case 200, 201, 204:`.
- **Dynamic case expressions:** Case values don't need to be constants; they can be variables or function calls.
- **Tagless switches:** Omitting the expression turns the switch into a clean series of arbitrary boolean checks.

---

### C. Why the Concept Exists
1. **Safety by Default:** You will never have a bug in Go caused by forgetting a `break;`.
2. **Readability:** Grouping related values on one line (`case "GET", "HEAD":`) reduces visual clutter.
3. **Tagless Elegance:** When you have 4 or 5 different boolean conditions to evaluate, a tagless switch is cleaner and more readable than an `if-else-if` chain.

---

### D. Mental Model: The Two Switch Forms

```text
┌─────────────────────────────────────────────────────────────┐
│                 Go Switch Architecture                      │
└──────────────────────────────┬──────────────────────────────┘
                               │
       ┌───────────────────────┴───────────────────────┐
       ▼                                               ▼
[ Expression Switch ]                         [ Tagless Switch ]
switch method {                               switch {
case "GET", "HEAD":                           case cpu > 90:
    // Value matching                             // Boolean condition
case "POST":                                  case mem > 80:
    // ...                                        // Boolean condition
}                                             }
(Compares expression against values)          (Equivalent to 'switch true')
```

---

### E. Syntax and Language Rules

#### 1. Expression Switch & Automatic Break
```go
switch day {
case "Monday", "Tuesday", "Wednesday", "Thursday", "Friday":
    fmt.Println("Weekday")
case "Saturday", "Sunday":
    fmt.Println("Weekend")
default:
    fmt.Println("Unknown")
}
```
- Cases are evaluated top-to-bottom. The first match executes its body, and the switch terminates.
- **No `break;` needed.**

#### 2. Tagless Switch (`switch true`)
If you omit the expression, Go treats it as `switch true`:
```go
score := 85

switch {
case score >= 90:
    fmt.Println("Grade A")
case score >= 80:
    fmt.Println("Grade B")
case score >= 70:
    fmt.Println("Grade C")
default:
    fmt.Println("Grade F")
}
```
Each `case` evaluates a `bool` expression. The first one that evaluates to `true` wins.

#### 3. Switch with Initialization
Just like `if`, you can declare a variable inside the switch statement:
```go
switch hour := time.Now().Hour(); {
case hour < 12:
    fmt.Println("Morning")
case hour < 18:
    fmt.Println("Afternoon")
default:
    fmt.Println("Evening")
}
// 'hour' is destroyed here!
```

#### 4. The Explicit `fallthrough` Keyword
If you explicitly want execution to continue into the next case, you must write `fallthrough`:
```go
switch step {
case 1:
    fmt.Println("Step 1")
    fallthrough
case 2:
    fmt.Println("Step 2")
}
```
⚠️ **Critical Rule:** `fallthrough` transfers control to the next case **WITHOUT testing that case's condition**! For this reason, `fallthrough` is rarely used in production Go. Prefer comma-separated lists (`case 1, 2:`) instead.

---

### F. Minimal Runnable Example

We have placed this demonstration in `lessons/03-control-flow/lesson-02-switch/main.go`:

```go
package main

import (
	"fmt"
	"time"
)

func main() {
	// 1. Expression switch with multiple values:
	day := "Saturday"
	switch day {
	case "Monday", "Tuesday", "Wednesday", "Thursday", "Friday":
		fmt.Println("Weekday")
	case "Saturday", "Sunday":
		fmt.Println("Weekend")
	}

	// 2. Switch with initialization:
	switch hour := time.Now().Hour(); {
	case hour < 12:
		fmt.Printf("Morning (hour %d)\n", hour)
	default:
		fmt.Printf("Afternoon/Evening (hour %d)\n", hour)
	}

	// 3. Tagless switch:
	score := 85
	switch {
	case score >= 90:
		fmt.Println("Grade A")
	case score >= 80:
		fmt.Println("Grade B")
	default:
		fmt.Println("Grade C or below")
	}
}
```

#### Run with:
```powershell
go run .\lessons\03-control-flow\lesson-02-switch\main.go
```

---

### G. Java and Python Comparison

| Feature | Go | Java | Python |
|---|---|---|---|
| **Default break** | **Automatic break** (never falls through) | Fallthrough by default (requires `break;`) | N/A (or `match/case` in 3.10+) |
| **Fallthrough** | Explicit `fallthrough` keyword only | Implicit by default | None |
| **Multiple matches** | Comma-separated: `case 1, 2, 3:` | `case 1, 2 ->` (modern) or stacked labels | Pipe-separated: `case 1 | 2 | 3:` |
| **Tagless switch** | Native: `switch { case x > 0: ... }` | None (must use `if-else-if`) | None (must use `if-elif-else`) |
| **Initialization** | Built-in: `switch init; expr { ... }` | None | None |

---

### H. Hands-On Exercises

Your exercise workspace has been created at:
- **Exercise Spec:** `exercises/03-control-flow/lesson-02-switch/exercise.md`
- **Starter File:** `exercises/03-control-flow/lesson-02-switch/main.go`

#### Exercise 1: HTTP Status Code Categorizer (Expression Switch)
In `exercises/03-control-flow/lesson-02-switch/main.go`, implement `CategorizeHTTPStatus(code int)` using an expression switch:
- `200, 201, 204`: Print `"Success: Request fulfilled"`
- `301, 302, 304`: Print `"Redirection: Resource moved"`
- `400, 401, 403, 404`: Print `"Client Error: Invalid request"`
- `500, 502, 503`: Print `"Server Error: Infrastructure failure"`
- Default: `fmt.Printf("Unknown status code: %d\n", code)`

#### Exercise 2: System Load Evaluator (Tagless Switch)
Implement `EvaluateSystemLoad(cpuPercent float64, memPercent float64)` using a tagless switch (`switch { ... }`):
- If `cpuPercent > 90.0 || memPercent > 90.0`: Print `"CRITICAL: Immediate failover required"`
- If `cpuPercent > 75.0 || memPercent > 75.0`: Print `"WARNING: High resource consumption"`
- If `cpuPercent < 20.0 && memPercent < 20.0`: Print `"IDLE: Underutilized system"`
- Default: Print `"HEALTHY: Normal operational parameters"`

#### Exercise 3: Code Reading (Fallthrough Trap)
Examine this snippet. What exact output does it print?
```go
val := 2
switch val {
case 1:
    fmt.Println("One")
case 2:
    fmt.Println("Two")
    fallthrough
case 3:
    fmt.Println("Three")
case 4:
    fmt.Println("Four")
default:
    fmt.Println("Default")
}
```
1. What will be printed?
2. Does `fallthrough` check if `val == 3` before executing `case 3`?
3. What would happen if `case 3` also had `fallthrough`?

---

### I. Knowledge Verification
1. **Break Behavior:** Why does Go not require a `break;` statement at the end of each `case`?
2. **Tagless Switches:** What does a switch statement evaluate if you provide no expression after the `switch` keyword?
3. **The `fallthrough` Danger:** If case A has `fallthrough`, does Go check the condition of case B before running case B's code?

---

### J. Summary
- **Key Takeaways:** Go cases break automatically. Multiple values are matched using commas. Tagless switches cleanly replace long `if-else-if` chains. `fallthrough` bypasses the next case's condition.
- **Rule of Thumb:** Use tagless switches when you have 3 or more related boolean conditions; use comma-separated cases instead of `fallthrough`.
- **What Comes Next:** `MOD-03-LES-03`: All Forms of `for` Loops — The single looping keyword in Go (single condition, 3-component, and infinite loops).

---

**Next step:** Implement the exercises in `exercises/03-control-flow/lesson-02-switch/main.go`, test them with `go run`, and reply with your answers to the Knowledge Verification and code-reading questions!