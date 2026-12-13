# Module 3, Lesson 1: Control Flow — `if`, `else`, and Initialization Statements

Welcome to **Phase 1, Module 3: Control Flow**! We will now master how Go controls execution branching, looping, and jumping.

---

### A. Lesson Identification
- **Module Number:** `03` (Control Flow)
- **Lesson Number:** `MOD-03-LES-01`
- **Topic:** Branching: `if`, `else`, Strict `bool` Conditions, Go's Signature **If-With-Initialization** Statement, and the Idiomatic **"Line of Sight"** (Guard Clause) Pattern
- **Difficulty Level:** Foundational
- **Prerequisites:** Modules 1 and 2
- **Learning Objectives:**
  1. Understand why Go conditions **strictly require a boolean type** (no "truthy" or "falsy" values).
  2. Master Go's unique **if-with-initialization** statement: `if init; condition { ... }`.
  3. Understand variable scope boundaries in `if-with-init` (preventing variable leakage).
  4. Master the **"Line of Sight" / Guard Clause** principle: how avoiding `else` blocks creates clean, maintainable Go code.
  5. Understand short-circuit boolean evaluation (`&&` and `||`).

---

### B. Real-World Problem
In production codebases, conditional branching creates two classic defects:

1. **Variable Scope Leakage:** In Java and Python, if you declare a variable to capture the result of a function call before checking it:
   ```python
   result = fetch_data()
   if result is not None:
       process(result)
   # 'result' remains in scope for the rest of the 500-line function!
   # Other code can accidentally reuse or mutate stale data.
   ```
2. **The Arrow Anti-Pattern ("Pyramid of Doom"):** When developers write deep nested `if/else` ladders:
   ```java
   if (isAuthenticated) {
       if (hasPermission) {
           if (isAccountActive) {
               // Actual business logic indented 4 levels deep!
           } else { throw new InactiveException(); }
       } else { throw new PermissionException(); }
   } else { throw new AuthException(); }
   ```
   Reading and maintaining code indented 4 or 5 levels deep is difficult and prone to missing error cases.

Go solves both problems with two foundational language designs:
- **`if` with an initialization statement (`if init; condition { ... }`)**: Restricts variable scope strictly to the decision block.
- **The "Line of Sight" principle**: Idiomatic Go avoids `else` blocks and uses guard clauses to keep the successful business logic left-aligned.

---

### C. Why the Concept Exists
1. **Scope Hygeine:** Variables declared during an `if` check (such as error objects or lookup results) should not pollute the enclosing function once the check is complete.
2. **Readability Over Nesting:** Code should read linearly from top to bottom. Successful logic should not be pushed inward by multiple layers of indentation.
3. **No Coercion Bugs:** Requiring strict `bool` conditions ensures that numbers like `0` or strings like `""` can never accidentally evaluate as booleans.

---

### D. Mental Model: If-With-Initialization & Line of Sight

```text
┌─────────────────────────────────────────────────────────────┐
│                 if-with-initialization                      │
│                                                             │
│       if   [ init statement ]  ;  [ condition ]  {          │
│                statements                                   │
│       }                                                     │
└─────────────────────────────────────────────────────────────┘
```

#### Scope Boundary:
```text
func Run() {
    // outer scope
    if data, err := Fetch(); err != nil {
        // 'data' and 'err' exist HERE
    } else {
        // 'data' and 'err' exist HERE
    }
    // 'data' and 'err' are DESTROYED here! They do NOT leak.
}
```

#### Line of Sight (Guard Clause Pattern):
```text
NON-IDIOMATIC (Nested Arrow):         IDIOMATIC GO (Left-Aligned Guard):
func Process() {                      func Process() {
    if valid {                            if !valid {
        if active {                           return // early exit!
            // Work indented!             }
        }                                 if !active {
    }                                         return // early exit!
}                                         }
                                          // Happy path stays left-aligned!
                                          DoWork()
                                      }
```

---

### E. Syntax and Language Rules

#### 1. Strict Boolean Requirement
In Go, conditions **must be of type `bool`**:
```go
count := 0

// ❌ COMPILE ERROR: non-boolean condition (type int) used as if condition
if count { ... } 

//  CORRECT: Explicit comparison
if count != 0 { ... }
```

#### 2. Mandatory Braces `{ ... }` and No Parentheses
- Unlike Java or C, parentheses around the condition are **not used**: `if x > 0` (writing `if (x > 0)` is unidiomatic and `gofmt` will strip the parentheses).
- Opening `{` and closing `}` braces are **always mandatory**, even for a single-line statement:
  ```go
  // ❌ COMPILE ERROR:
  if x > 0 
      return true

  //  CORRECT:
  if x > 0 {
      return true
  }
  ```

#### 3. If-With-Initialization Syntax
```go
if hostname, err := os.Hostname(); err != nil {
    fmt.Printf("Error: %v\n", err)
} else {
    fmt.Printf("Hostname: %s\n", hostname)
}
// 'hostname' does NOT exist here!
```

#### 4. Short-Circuit Evaluation (`&&` and `||`)
Go evaluates conditions strictly from left to right and stops as soon as the outcome is certain:
```go
// Safe: (10 / divisor) is NEVER executed if divisor == 0:
if divisor != 0 && (10 / divisor) > 2 {
    fmt.Println("Safe calculation")
}
```

---

### F. Minimal Runnable Example

We have placed this demonstration in `lessons/03-control-flow/lesson-01-if-init/main.go`:

```go
package main

import (
	"fmt"
	"os"
)

func main() {
	// 1. Strict Boolean Check
	count := 5
	if count > 0 {
		fmt.Printf("1. Count (%d) is positive\n", count)
	}

	// 2. If-With-Initialization
	if hostname, err := os.Hostname(); err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("2. Hostname resolved to: %s\n", hostname)
	}

	// 3. Short-Circuiting
	divisor := 0
	if divisor != 0 && (10/divisor) > 1 {
		fmt.Println("Division succeeded")
	} else {
		fmt.Println("3. Short-circuit prevented division by zero!")
	}

	// 4. Line of Sight / Guard Clause Pattern
	processTransaction(0)  // Aborted by guard
	processTransaction(50) // Processed cleanly
}

func processTransaction(amount int) {
	// Early return guard:
	if amount <= 0 {
		fmt.Printf("   [GUARD] Invalid amount: %d (aborted)\n", amount)
		return
	}

	// Happy path stays completely left-aligned:
	fmt.Printf("   [SUCCESS] Transaction of $%d processed.\n", amount)
}
```

#### Run with:
```powershell
go run .\lessons\03-control-flow\lesson-01-if-init\main.go
```

#### Output:
```text
1. Count (5) is positive
2. Hostname resolved to: HCR867-ZB14G11
3. Short-circuit prevented division by zero!
   [GUARD] Invalid amount: 0 (aborted)
   [SUCCESS] Transaction of $50 processed.
```

---

### G. Java and Python Comparison

| Feature | Go | Java | Python |
|---|---|---|---|
| **`if` with initialization** | Built-in: `if x := fn(); x > 0` | None (pattern matching has limited scope) | Assignment expression (walrus operator `if (x := fn()):`) |
| **Truthy / Falsy values** | None; conditions must be `bool` | None; conditions must be `boolean` | Extensive (`0`, `""`, `[]`, `None` are falsy) |
| **Parentheses around condition**| **Forbidden / unidiomatic** (`if x > 0`) | Mandatory (`if (x > 0)`) | Optional (`if x > 0:`) |
| **Braces `{ ... }`** | **Mandatory**, even for 1-line statements | Optional for 1-line statements | Indentation-based |
| **Happy path style** | Left-aligned guard clauses (avoid `else`) | Often deep nested `if/else` hierarchies | Guard clauses or `try/except` |

---

### H. Hands-On Exercises

Your exercise workspace has been created at:
- **Exercise Spec:** `exercises/03-control-flow/lesson-01-if-init/exercise.md`
- **Starter File:** `exercises/03-control-flow/lesson-01-if-init/main.go`

#### Exercise 1: Scoped If-With-Initialization
In `main()` of `exercises/03-control-flow/lesson-01-if-init/main.go`:
Call `os.Getwd()` directly inside an `if-with-initialization` statement:
```go
if dir, err := os.Getwd(); err != nil {
    fmt.Println("Error:", err)
} else {
    fmt.Println("Working Directory:", dir)
}
```
Notice that `dir` is scoped to this block and does not leak outside.

#### Exercise 2: Refactoring Nested If/Else into Left-Aligned Guards
In the starter file, refactor the `ValidateOrder` function to eliminate nested `if/else` ladders by using **early returns / guard clauses**:
- If `items <= 0`: print `"Order rejected: cart cannot be empty."` and `return`.
- If `totalCents < 1000`: print `"Order rejected: minimum order is $10.00."` and `return`.
- If `isVIP`: print `"VIP order accepted with express shipping."` and `return`.
- Otherwise: print `"Standard order accepted."`.

Notice how the refactored code has zero nested levels!

#### Exercise 3: Code Reading (The Non-Boolean Condition Trap)
Examine this snippet. Will it compile? If not, what exact compilation errors will occur, and why?
```go
func main() {
    name := ""
    if name {
        fmt.Println("Name exists")
    }

    count := 10
    if count {
        fmt.Println("Count is non-zero")
    }
}
```

---

### I. Knowledge Verification
1. **Scope Boundary:** If you declare a variable inside an `if-with-init` statement (`if x := compute(); x > 10 { ... } else { ... }`), is `x` accessible inside the `else` block? Is it accessible *after* the `else` block?
2. **Line of Sight:** Why does idiomatic Go avoid `else` blocks in favor of guard clauses and early returns?
3. **Condition Typing:** In Python, developers often write `if len(items):`. What happens if you write `if len(items)` in Go?

---

### J. Summary
- **Key Takeaways:** Go conditions must be strict `bool`. The `if init; condition { ... }` construct prevents variable leakage. Guard clauses keep code left-aligned and un-nested. Parentheses around conditions are omitted, but braces are mandatory.
- **Rule of Thumb:** Align the happy path to the left margin; handle errors and edge cases early with guard returns.
- **What Comes Next:** `MOD-03-LES-02`: Switch Statements — Expression switches, tagless switches, multiple cases, and `fallthrough`.

---

**Next step:** Implement the exercises in `exercises/03-control-flow/lesson-01-if-init/main.go`, run them with `go run`, and reply with your answers to the Knowledge Verification and code-reading questions!