# Module 3, Lesson 5: `break`, `continue`, Labels, `goto`, and Unreachable Code

This is the **final lesson of Module 3: Control Flow**!

---

### A. Lesson Identification
- **Module Number:** `03` (Control Flow)
- **Lesson Number:** `MOD-03-LES-05`
- **Topic:** Jump Statements: Labeled `break` and `continue`, The Switch-Inside-Loop Trap, `goto` Constraints, and Unreachable Code Invariants
- **Difficulty Level:** Foundational
- **Prerequisites:** `MOD-03-LES-01` through `MOD-03-LES-04`
- **Learning Objectives:**
  1. Break out of deeply nested loops using **labeled `break`** (avoiding clumsy boolean flag checks).
  2. Avoid the classic **switch-inside-loop trap**: understand why a bare `break` inside a switch only breaks the switch, and how a label breaks the enclosing loop.
  3. Understand labeled `continue` semantics.
  4. Understand `goto` restrictions: why Go strictly forbids jumping over variable declarations.
  5. Understand compiler rules for unreachable code and terminating statements.

---

### B. Real-World Problem
In systems engineering, control flow frequently involves nested structures:
- Searching for a transaction in a matrix of multi-account ledgers.
- Running an event loop that reads commands and processes them inside a `switch`.
- Parsing low-level network packets or token streams.

In these scenarios, developers face two classic bugs:
1. **The Switch Inside a Loop Trap:** If you put a `switch` inside a `for` loop, calling `break` inside a `case` **only breaks out of the switch, NOT the loop**! The loop continues running, creating unexpected infinite loops or missed termination conditions.
2. **Exiting Deeply Nested Loops:** In Python, breaking out of a nested loop requires setting helper boolean flags (`found = True; break`) and checking them in every enclosing loop.

Go provides a clean, native mechanism to solve both problems: **Labeled Statements**.

---

### C. Why the Concept Exists
1. **Explicit Multi-Level Exits:** Labels allow you to specify exactly *which* loop you want to terminate or advance.
2. **Elimination of Flag Clutter:** You never need temporary variables like `var breakAll = true` to escape a double loop.
3. **Safe Control Jumps:** While Go supports `goto`, its compiler enforces strict scoping constraints that prevent uninitialized variable access.

---

### D. Mental Model: Labeled Statements

```text
OuterLoop:
    for r := range matrix {
        for c := range matrix[r] {
            if matrix[r][c] == target {
                break OuterLoop // Terminates BOTH loops at once!
            }
        }
    }
// Execution jumps HERE immediately!
```

#### The Switch-in-Loop Trap:
```text
Loop:
    for {
        switch cmd {
        case "STOP":
            break      // ❌ TRAP: Breaks only the SWITCH! The loop keeps running!
            break Loop //  CORRECT: Breaks out of the FOR loop!
        }
    }
```

---

### E. Syntax and Language Rules

#### 1. Labeled `break`
A label is an identifier followed by a colon placed immediately before a `for`, `switch`, or `select` statement:
```go
Search:
    for row := range grid {
        for col := range grid[row] {
            if found {
                break Search // Breaks the labeled loop
            }
        }
    }
```

#### 2. Labeled `continue`
Immediately advances the labeled loop to its next iteration:
```go
RowLoop:
    for r := 0; r < 5; r++ {
        for c := 0; c < 5; c++ {
            if skipRow {
                continue RowLoop // Skips remaining columns; advances row!
            }
        }
    }
```

#### 3. The `goto` Statement & Strict Scope Invariant
A `goto` statement transfers control unconditionally to a labeled statement within the **same function**.

⚠️ **The Strict Invariant:** A `goto` **CANNOT jump over a variable declaration**:
```go
    goto Skip
    // ❌ COMPILE ERROR: goto Skip jumps over declaration of x
    x := 42 
Skip:
    fmt.Println("At target")
```
**Why does Go forbid this?**  
Because jumping over `x := 42` would leave `x` in an uninitialized state for any code following `Skip:`. Go's safety model strictly prohibits uninitialized variables.

#### 4. Unreachable Code
If a statement is placed immediately after a **terminating statement** (`return`, `panic`, an infinite loop with no `break`, or `goto`), the compiler halts with an error:
```go
func test() int {
    return 10
    // ❌ COMPILE ERROR: unreachable code
    fmt.Println("Never reached!") 
}
```

---

### F. Minimal Runnable Example

We have placed this demonstration in `lessons/03-control-flow/lesson-05-labels-goto/main.go`:

```go
package main

import "fmt"

func main() {
	// 1. Labeled Break in 2D Search:
	matrix := [][]int{
		{1, 2, 3},
		{4, 5, 6},
		{7, 8, 9},
	}

OuterLoop:
	for r, row := range matrix {
		for c, val := range row {
			if val == 7 {
				fmt.Printf("Found %d at [%d][%d]! Exiting all loops.\n", val, r, c)
				break OuterLoop // Exits both loops!
			}
		}
	}

	// 2. Labeled Break from inside a Switch:
	commands := []string{"start", "status", "stop", "restart"}

CommandLoop:
	for _, cmd := range commands {
		switch cmd {
		case "start":
			fmt.Println("Starting service...")
		case "stop":
			fmt.Println("Stop received. Exiting loop.")
			break CommandLoop // Exits the 'for' loop, not just the switch!
		}
	}
}
```

#### Run with:
```powershell
go run .\lessons\03-control-flow\lesson-05-labels-goto\main.go
```

#### Output:
```text
Found 7 at [2][0]! Exiting all loops.
Starting service...
Stop received. Exiting loop.
```

---

### G. Java and Python Comparison

| Feature | Go | Java | Python |
|---|---|---|---|
| **Labeled `break`** | `break Label` (exits labeled `for`/`switch`) | `break label;` (exits labeled block) | Does not exist (requires boolean flags) |
| **Labeled `continue`** | `continue Label` | `continue label;` | Does not exist |
| **`goto` keyword** | Supported with strict scope rules | Reserved keyword, but not implemented | Does not exist |
| **Breaking loop from switch**| Requires labeled `break` | Requires labeled `break` | N/A |
| **Unreachable code** | Strict compile-time error | Strict compile-time error | Allowed at runtime |

---

### H. Hands-On Exercises

Your exercise workspace has been created at:
- **Exercise Spec:** `exercises/03-control-flow/lesson-05-labels-goto/exercise.md`
- **Starter File:** `exercises/03-control-flow/lesson-05-labels-goto/main.go`

#### Exercise 1: Breaking Nested Loops with Labels (Matrix Search)
In `exercises/03-control-flow/lesson-05-labels-goto/main.go`, implement `FindInMatrix(matrix [][]int, target int)`:
- Label the outer loop: `Search:`
- When `matrix[r][c] == target`:
  - Print `fmt.Printf("Found %d at [%d][%d]! Aborting search.\n", target, r, c)`
  - Use `break Search` to exit both loops immediately.
- Test with target `55`. Verify that items after `55` are never visited!

#### Exercise 2: The Switch-in-Loop Trap
Implement `ProcessStream(events []string)`:
- Loop over `events`. Label the loop `Stream:`
- Inside, write a `switch event`:
  - `case "DATA":` print `"Processing data packet"`
  - `case "PING":` print `"Keepalive ping received"`
  - `case "ERROR":` print `"Fatal stream error! Exiting loop."` and break out of the `Stream:` loop using `break Stream`.
- Test with: `[]string{"DATA", "PING", "DATA", "ERROR", "DATA", "PING"}`.
- Verify that the loop terminates immediately on `"ERROR"`.

#### Exercise 3: Code Reading (`goto` Over Variable Declaration)
Look at this code. Will it compile? If not, what exact error occurs, and why?
```go
package main

import "fmt"

func main() {
    flag := true
    if flag {
        goto Jump
    }

    message := "Hello from behind the jump"

Jump:
    fmt.Println("At Jump target")
}
```

---

### I. Knowledge Verification
1. **The Switch Trap:** If you have a `for` loop that contains a `switch`, what happens if you write a bare `break` inside one of the `case` statements? How do you break the outer loop instead?
2. **`goto` Scoping:** Why does the Go compiler strictly prohibit a `goto` statement from jumping over a variable declaration (e.g. `goto Target; x := 10; Target:`)?
3. **Labels:** What kinds of statements can be labeled in Go?

---

### J. Summary
- **Key Takeaways:** Labeled `break` and `continue` provide clean, explicit control over nested loops. A bare `break` inside a switch only exits the switch; use a label to break the enclosing loop. `goto` cannot jump over variable declarations.
- **Rule of Thumb:** Use labeled breaks whenever a switch is embedded inside a loop and need to terminate the loop on a specific case.
- **What Comes Next:** Completion of Module 3 and advancing to **Module 4: Functions and Functional Concepts**!

---

**Next step:** Implement the exercises in `exercises/03-control-flow/lesson-05-labels-goto/main.go`, test them with `go run`, and reply with your answers to the Knowledge Verification and code-reading questions!