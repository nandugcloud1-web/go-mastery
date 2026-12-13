# Exercises: Module 3, Lesson 1 (If, Else & Initialization Statements)

These exercises test your ability to use Go's strict boolean conditions, if-with-initialization scope rules, and the left-aligned guard clause pattern.

---

## Exercise 1: Scoped If-With-Initialization

### Objective
Write an `if-with-initialization` statement in [exercises/03-control-flow/lesson-01-if-init/main.go](C:/Users/HCR867/Documents/Learn/go-mastery/exercises/03-control-flow/lesson-01-if-init/main.go) that retrieves the current working directory without leaking variables into the outer scope.

### Requirements
1. Use `os.Getwd()` directly inside an `if` initialization statement:
   ```go
   if dir, err := os.Getwd(); err != nil {
       fmt.Println("Error:", err)
   } else {
       fmt.Println("Working Directory:", dir)
   }
   ```
2. Verify that `dir` is inaccessible after the `if/else` block terminates.

---

## Exercise 2: Refactoring Nested If/Else into Left-Aligned Guards

### Objective
Refactor a nested "arrow anti-pattern" into idiomatic, left-aligned Go code with guard clauses.

### Given Code (Nested Anti-Pattern):
```go
func ValidateOrderNested(items int, totalCents int64, isVIP bool) {
    if items > 0 {
        if totalCents >= 1000 {
            if isVIP {
                fmt.Println("VIP order accepted with express shipping.")
            } else {
                fmt.Println("Standard order accepted.")
            }
        } else {
            fmt.Println("Order rejected: minimum order is $10.00.")
        }
    } else {
        fmt.Println("Order rejected: cart cannot be empty.")
    }
}
```

### Requirements
1. Rewrite `ValidateOrder(items int, totalCents int64, isVIP bool)` using **early returns / guard clauses**:
   - Check `items <= 0` first and return early with `"Order rejected: cart cannot be empty."`.
   - Check `totalCents < 1000` second and return early with `"Order rejected: minimum order is $10.00."`.
   - The remaining code should be completely un-nested at the function level!
2. Test your refactored function with:
   - `ValidateOrder(0, 500, false)` -> cart empty rejection
   - `ValidateOrder(2, 800, false)` -> minimum order rejection
   - `ValidateOrder(3, 2500, true)` -> VIP order accepted
   - `ValidateOrder(1, 1500, false)` -> Standard order accepted

---

## Exercise 3: Code Reading (The Non-Boolean Condition Trap)

Examine the following code snippet. Will it compile in Go? If not, what exact compilation errors will occur, and why?

```go
package main

import "fmt"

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
- Line 7: Compiles or Error?
- Line 12: Compiles or Error?
- How does Go's behavior here differ from Python or JavaScript?
