# Exercises: Module 3, Lesson 3 (All Forms of for Loops)

These exercises test your ability to use Go's single looping keyword (`for`) to implement classic counters, while-style loops, retry loops, and multiple loop variables.

---

## Exercise 1: Classic 3-Component Loop (Multiplication Table)

### Objective
Practice the standard 3-component `for init; condition; post` loop in [exercises/03-control-flow/lesson-03-for-loops/main.go](C:/Users/HCR867/Documents/Learn/go-mastery/exercises/03-control-flow/lesson-03-for-loops/main.go).

### Requirements
Write a function `PrintMultiplicationTable(n int, upTo int)`:
- Using a 3-component loop (`for i := 1; i <= upTo; i++`), print each line formatted as:
  `fmt.Printf("%d x %d = %d\n", n, i, n*i)`
- Test with `PrintMultiplicationTable(7, 5)` (prints 7x1 through 7x5).

---

## Exercise 2: Single-Condition While Loop (Collatz Conjecture Steps)

### Objective
Use Go's single-condition `for condition { ... }` (while loop) to calculate the number of steps required for a positive integer to reach 1 in the Collatz sequence.

### Algorithm Rules
While `n > 1`:
- If `n` is even (`n%2 == 0`): `n = n / 2`
- If `n` is odd: `n = 3*n + 1`
- Increment a `steps` counter.

### Requirements
Write a function `CountCollatzSteps(n int)` that calculates and prints the number of steps to reach 1 using a single-condition `for n > 1` loop:
- Test with `CountCollatzSteps(6)` (6 -> 3 -> 10 -> 5 -> 16 -> 8 -> 4 -> 2 -> 1, takes 8 steps).
- Test with `CountCollatzSteps(1)` (takes 0 steps).

---

## Exercise 3: Infinite Loop with Exponential Backoff Simulator

### Objective
Implement a retry loop using Go's infinite `for { ... }` with `break` and `continue`.

### Requirements
Write a function `SimulateRetry(maxRetries int)`:
1. Initialize `attempt := 0` and `delayMs := 100`.
2. Start an infinite loop `for { ... }`:
   - Increment `attempt++`.
   - Print `fmt.Printf("Attempt %d: waiting %dms...\n", attempt, delayMs)`.
   - Double the delay: `delayMs *= 2`.
   - If `attempt == 3`: simulate success! Print `"Success: Connected on attempt 3!"` and `break`.
   - If `attempt >= maxRetries`: print `"Failure: Exceeded maximum retries."` and `break`.
3. Test with:
   - `SimulateRetry(5)` (succeeds on attempt 3)
   - `SimulateRetry(2)` (fails after 2 attempts)

---

## Exercise 4: Code Reading (Post Statement Invariant)

Look at the following loop header. Will it compile? If not, what exact compilation error will occur, and why?

```go
package main

import "fmt"

func main() {
    for i, j := 0, 10; i < j; i++, j-- {
        fmt.Println(i, j)
    }
}
```
*Hint:* Remember the rule about `++` and `--` from Module 2, Lesson 7! How must you update multiple variables in a loop header?
