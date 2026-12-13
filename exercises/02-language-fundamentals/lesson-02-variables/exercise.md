# Exercises: Module 2, Lesson 2 (Variable Declarations, Zero Values & Shadowing)

These exercises test your mastery of Go's variable declaration forms (`var` vs `:=`), the zero value guarantee, variable shadowing, and atomic multiple assignment.

---

## Exercise 1: Zero Value Verification & Atomic Swap

### Objective
Practice zero-value declarations, short declarations, and atomic value swapping in [exercises/02-language-fundamentals/lesson-02-variables/main.go](C:/Users/HCR867/Documents/Learn/go-mastery/exercises/02-language-fundamentals/lesson-02-variables/main.go).

### Requirements
1. Declare four uninitialized variables using `var`:
   - `serverPort int`
   - `latency float64`
   - `isOnline bool`
   - `clusterName string`
2. Print their default zero values using `fmt.Printf`. (Use `%q` for `clusterName` to visibly print the empty string `""`).
3. Declare two integer variables using short declaration: `alpha, beta := 500, 1000`.
4. Perform an **atomic swap** (`alpha, beta = beta, alpha`) in a single line without using any temporary variable.
5. Print `alpha` and `beta` before and after the swap.

---

## Exercise 2: Diagnose and Fix the Shadowing Bug

### Objective
Identify and repair a classic variable shadowing defect.

### Problem
In the starter file [exercises/02-language-fundamentals/lesson-02-variables/main.go](C:/Users/HCR867/Documents/Learn/go-mastery/exercises/02-language-fundamentals/lesson-02-variables/main.go), look at this broken logic:

```go
var status = "pending"

{
    // The developer intended to update 'status' to "completed",
    // but made a shadowing mistake:
    status := "completed"
    fmt.Println("Inside block status:", status)
}

// Expected: "completed"
// Actual output: "pending"!
fmt.Println("Final status:", status)
```

### Task
Modify the code inside the block so that `final status` correctly prints `"completed"` instead of `"pending"`. Explain what symbol you changed and why.

---

## Exercise 3: Short Re-declaration Rules (Code Reading)

Examine the following code lines. Which specific line causes a compilation error, and why?

```go
1:  user := "Alice"
2:  age := 25
3:  user, city := "Bob", "New York"
4:  user, age := "Charlie", 30
```
- Line 3: Does it compile? Why?
- Line 4: Does it compile? Why?
