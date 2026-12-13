# Module 2, Lesson 2: Variable Declarations — `var`, `:=`, Scope, Shadowing, and Zero Values

---

### A. Lesson Identification
- **Module Number:** `02` (Variables, Constants and Primitive Data Types)
- **Lesson Number:** `MOD-02-LES-02`
- **Topic:** Variable Declarations: `var` vs. Short Declaration (`:=`), Zero Value Guarantee, Scope Blocks, Variable Shadowing, and Multiple Assignment
- **Difficulty Level:** Foundational
- **Prerequisites:** `MOD-02-LES-01`
- **Learning Objectives:**
  1. Master the 4 variable declaration forms and know when to use `var` vs. `:=`.
  2. Understand Go's **Zero Value Guarantee** (why uninitialized memory bugs cannot exist in safe Go).
  3. Master scope blocks `{ ... }` and diagnose/avoid the variable **shadowing trap**.
  4. Perform atomic multiple assignments and variable swaps without temporary variables.
  5. Understand the re-declaration rule for `:=`.

---

### B. Real-World Problem
In C and C++, allocating an uninitialized variable (`int x;`) leaves whatever random garbage bits were sitting at that memory location. Reading it leads to catastrophic security bugs and undefined behavior.

In Java, local variables must be assigned before use, but object fields default to `null`, creating frequent `NullPointerException` crashes in production.

In Python, variables are dynamically created upon assignment. Referencing a variable inside a function before assigning to it results in runtime `UnboundLocalError`.

Go solves this by enforcing the **Zero Value Guarantee** and deterministic lexical scoping.

---

### C. Why the Concept Exists
1. **Safety by Default:** In Go, memory is always initialized to predictable zero values upon allocation. You can safely read any variable immediately after declaring it.
2. **Explicit vs. Inferred:** Go gives you `var` for package-level declarations or explicit zero-value setup, and `:=` for concise, local function variables.
3. **Lexical Scope Protection:** Curly braces `{ ... }` define hard scope boundaries, preventing variable leakage.

---

### D. Mental Model: Declaration Forms & Zero Values

```text
┌─────────────────────────────────────────────────────────────┐
│                 Go Variable Declarations                    │
└──────────────────────────────┬──────────────────────────────┘
                               │
       ┌───────────────────────┴───────────────────────┐
       ▼                                               ▼
[ var keyword ]                              [ Short Declaration := ]
- Valid everywhere (package + function)      - Valid ONLY inside functions
- Used for zero-value setup:                 - Used for concise local assignment:
    var count int  // count = 0                  port := 8080
- Used for explicit types:                   - Inferred type from right side
    var rate float64 = 0.5
```

#### The Zero Value Matrix:
| Type Category | Type Example | Zero Value Guarantee |
|---|---|---|
| **Integer** | `int`, `int64`, `byte` | `0` |
| **Float** | `float64`, `float32` | `0.0` |
| **Boolean** | `bool` | `false` |
| **String** | `string` | `""` (empty string, length 0) |
| **Reference / Pointer** | `*T`, `[]T`, `map[K]V` | `nil` |

---

### E. Syntax and Language Rules

#### 1. Declaration Forms
```go
// Form 1: Zero-value initialized (idiomatic when value is populated later)
var total int // total is guaranteed to be 0

// Form 2: Explicit type & value
var port int = 8080

// Form 3: Factored block (idiomatic at package level)
var (
    Host = "localhost"
    Port = 5432
)

// Form 4: Short declaration (local to functions only)
service := "OrderService" // Inferred as string
```

#### 2. Short Re-declaration Rule (`:=`)
You can reuse an existing variable with `:=` **only if at least one new variable is declared in the same statement**:
```go
name, age := "Alice", 30

// VALID: 'name' is reassigned, but 'city' is newly declared!
name, city := "Bob", "London"

// ❌ COMPILE ERROR: no new variables on left side of :=
name, age := "Charlie", 35 
```

#### 3. Atomic Multiple Assignment
Go allows multi-value assignment in a single line, evaluated from left to right:
```go
// Atomic swap without a temporary variable!
x, y = y, x
```

#### 4. The Shadowing Trap
A variable declared inside an inner block `{ ... }` with the same name as an outer variable **shadows** (masks) the outer variable:
```go
var status = "pending"

{
    // ❌ SHADOWING BUG: ':=' declares a NEW local 'status' inside this block!
    status := "completed" 
    fmt.Println(status) // prints "completed"
}

// Outer 'status' was NEVER modified!
fmt.Println(status) // prints "pending"!
```

**The Fix:** Use plain assignment `=` instead of `:=` to update the existing variable:
```go
{
    status = "completed" // Modifies the outer variable!
}
```

---

### F. Minimal Runnable Example

We have placed this demonstration in `lessons/02-language-fundamentals/lesson-02-variables/main.go`:

```go
package main

import "fmt"

func main() {
	// 1. Zero Value Guarantee
	var count int
	var rate float64
	var active bool
	var label string

	fmt.Printf("Zero Values: int=%d, float=%.2f, bool=%t, string=%q\n", 
		count, rate, active, label)

	// 2. Atomic Swap
	x, y := 10, 20
	fmt.Printf("Before Swap: x=%d, y=%d\n", x, y)
	x, y = y, x
	fmt.Printf("After Swap:  x=%d, y=%d\n", x, y)

	// 3. Short Re-declaration
	x, z := 99, 100 // x is reassigned, z is new
	fmt.Printf("Re-declared: x=%d, z=%d\n", x, z)

	// 4. Shadowing
	val := "outer"
	{
		val := "inner" // Shadows 'val'
		fmt.Printf("Inside Block:  %s\n", val)
	}
	fmt.Printf("Outside Block: %s\n", val)
}
```

#### Run with:
```powershell
go run .\lessons\02-language-fundamentals\lesson-02-variables\main.go
```

#### Output:
```text
Zero Values: int=0, float=0.00, bool=false, string=""
Before Swap: x=10, y=20
After Swap:  x=20, y=10
Re-declared: x=99, z=100
Inside Block:  inner
Outside Block: outer
```

---

### G. Internal Execution: Stack Allocation & Memory Zeroing
When Go allocates a local variable on the stack:
1. The compiler adjusts the stack pointer to reserve space for the variable.
2. The runtime zeroes out the memory block (e.g. 8 bytes of zeroes for a 64-bit `int`).
3. For strings, Go allocates a 16-byte string header: `Data pointer = nil`, `Len = 0`. An uninitialized string is safely empty `""`, not a null pointer crash.

---

### H. Practical Implementation: Preventing the `err` Shadowing Bug
In real-world Go backend services, developers frequently encounter this bug:

```go
package main

import (
	"fmt"
	"os"
)

func main() {
	var host string
	var err error

	// If we wrote 'host, err := os.Hostname()', 'host' would be shadowed 
	// inside the block if it were nested!
	// Plain '=' ensures we assign to the outer variables:
	host, err = os.Hostname()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("Host: %s\n", host)
}
```

---

### I. Java and Python Comparison

| Feature | Go | Java | Python |
|---|---|---|---|
| **Zero values** | Guaranteed for all types (`0`, `false`, `""`) | Primitives default to 0; object fields to `null` | No zero values; raises `NameError` if unassigned |
| **Local declaration** | `x := 10` (inferred) or `var x int` | `var x = 10;` (Java 10+) or `int x = 10;` | `x = 10` (no keyword) |
| **Package-level declaration** | Must use `var` (`:=` prohibited) | Fields inside a class | Module-level assignment |
| **Atomic swap** | `a, b = b, a` | Requires temp variable: `int t = a; a = b; b = t;` | `a, b = b, a` |

---

### J. Hands-On Exercises

Your exercise workspace has been created at:
- **Exercise Spec:** `exercises/02-language-fundamentals/lesson-02-variables/exercise.md`
- **Starter File:** `exercises/02-language-fundamentals/lesson-02-variables/main.go`

#### Exercise 1: Zero Value Verification & Atomic Swap
In `exercises/02-language-fundamentals/lesson-02-variables/main.go`:
1. Declare four uninitialized variables using `var`: `serverPort int`, `latency float64`, `isOnline bool`, `clusterName string`.
2. Print their default zero values using `fmt.Printf` (use `%q` for string to display `""`).
3. Declare `alpha, beta := 500, 1000`.
4. Perform an **atomic swap** (`alpha, beta = beta, alpha`) in a single line and print before and after.

#### Exercise 2: Diagnose and Fix the Shadowing Bug
In the starter file:
```go
var status = "pending"
{
    status := "completed" // <-- BUG: Shadows outer status!
    fmt.Println("Inside block status:", status)
}
fmt.Println("Final status:", status) // Currently prints "pending"!
```
Fix the line inside the block so that `Final status` prints `"completed"`.

#### Exercise 3: Short Re-declaration Rules (Code Reading)
Examine these lines. Which line causes a compile error, and why?
```go
1: user := "Alice"
2: age := 25
3: user, city := "Bob", "New York"
4: user, age := "Charlie", 30
```

---

### K. Knowledge Verification
1. **`var` vs. `:=`:** Where in a Go program is the short declaration `:=` **prohibited**, and why?
2. **Zero Value Guarantee:** If you declare `var count int` and never assign a number to it, what value does it have? How does this prevent bugs common in C?
3. **The Blank Identifier (`_`):** What is the purpose of the blank identifier `_` during variable assignment?

---

### L. Summary
- **Key Takeaways:** `:=` is for local function variables; `var` is for zero values or package-level variables. Memory is guaranteed zeroed out. Re-declaration with `:=` requires at least one new variable. Avoid variable shadowing.
- **Rule of Thumb:** Use `:=` inside functions when initializing with a value; use `var x Type` when you want the zero value.
- **What Comes Next:** `MOD-02-LES-03`: Constants, Untyped Constants, Constant Expressions, and `iota`.

---

**Next step:** Implement the exercises in `exercises/02-language-fundamentals/lesson-02-variables/main.go`, test them with `go run`, and reply with your findings and answers to the Knowledge Verification and code-reading questions!