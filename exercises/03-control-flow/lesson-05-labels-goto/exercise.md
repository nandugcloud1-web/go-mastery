# Exercises: Module 3, Lesson 5 (Labels, Goto & Unreachable Code)

These exercises test your ability to use labeled `break` and `continue`, avoid the switch-inside-loop trap, and understand `goto` scoping restrictions.

---

## Exercise 1: Breaking Nested Loops with Labels (Matrix Search)

### Objective
Find a target element in a 2D matrix and exit all loops immediately using a labeled `break` in [exercises/03-control-flow/lesson-05-labels-goto/main.go](C:/Users/HCR867/Documents/Learn/go-mastery/exercises/03-control-flow/lesson-05-labels-goto/main.go).

### Requirements
Write a function `FindInMatrix(matrix [][]int, target int)`:
- Use nested `for` loops. Label the outer loop: `Search:`
- When `matrix[r][c] == target`:
  - Print `fmt.Printf("Found %d at [%d][%d]! Aborting search.\n", target, r, c)`
  - Use `break Search` to terminate both loops immediately.
- Test with target `55` on matrix:
  ```go
  matrix := [][]int{
      {10, 20, 30},
      {40, 55, 60},
      {70, 80, 90},
  }
  ```
- Verify that elements after `55` (e.g. `60`, `70`, etc.) are never processed!

---

## Exercise 2: The Switch-in-Loop Trap

### Objective
Break out of an outer `for` loop from inside an embedded `switch` statement.

### Requirements
Write a function `ProcessStream(events []string)`:
- Loop over `events`. Label the loop `Stream:`
- Inside the loop, write a `switch event`:
  - `case "DATA":` print `"Processing data packet"`
  - `case "PING":` print `"Keepalive ping received"`
  - `case "ERROR":` print `"Fatal stream error! Exiting loop."` and break out of the `Stream:` loop using `break Stream`.
- Test with:
  `events := []string{"DATA", "PING", "DATA", "ERROR", "DATA", "PING"}`
- Verify that the loop terminates upon `"ERROR"` and does not process the subsequent `"DATA"` or `"PING"`.

---

## Exercise 3: Code Reading (`goto` Over Variable Declaration)

Look at the following code snippet. Will it compile? If not, what exact error will the Go compiler produce, and why?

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
1. Does it compile?
2. If not, what is the compiler error?
3. Why does the Go compiler forbid `goto` from jumping over variable declarations?
