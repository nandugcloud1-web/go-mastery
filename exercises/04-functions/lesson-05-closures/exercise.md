# Exercises: Module 4, Lesson 5 (First-Class Functions & Closures)

These exercises test your ability to use functions as values, pass functions as parameters, and implement stateful closures with private encapsulated state.

Work in [exercises/04-functions/lesson-05-closures/main.go](exercises/04-functions/lesson-05-closures/main.go).

---

## Exercise 1: Higher-Order Predicate Counting (Beginner)

### Objective
Define a function type, pass anonymous functions as parameters, and execute them dynamically.

### Requirements
1. Define a function type:
   ```go
   type FilterPredicate func(val int) bool
   ```
2. Write `CountMatching(limit int, predicate FilterPredicate) int`:
   - Loop `i` from `1` through `limit` (inclusive).
   - If `predicate(i)` returns `true`, increment a counter.
   - Return the total count.
3. In `main()`:
   - Call `CountMatching(10, func(n int) bool { return n%2 == 0 })` -> Verify it counts 5 even numbers (`2, 4, 6, 8, 10`).
   - Call `CountMatching(10, func(n int) bool { return n > 7 })` -> Verify it counts 3 numbers (`8, 9, 10`).

---

## Exercise 2: Stateful Accumulator Closure (Intermediate)

### Objective
Create a function factory that returns a closure with private, encapsulated state.

### Requirements
1. Write `MakeAccumulator(start int) func(delta int) int`:
   - Initialize a local variable `total := start`.
   - Return an anonymous function `func(delta int) int` that:
     - Adds `delta` to `total`.
     - Returns the new `total`.
2. In `main()`:
   - Create `acc1 := MakeAccumulator(100)`.
   - Create `acc2 := MakeAccumulator(0)`.
   - Demonstrate that each closure maintains isolated state:
     - `acc1(50)` -> returns `150`.
     - `acc1(25)` -> returns `175`.
     - `acc2(10)` -> returns `10`.
     - `acc1(0)`  -> returns `175` (unaffected by `acc2`).

---

## Exercise 3: Shared-State Token Bucket Rate Limiter (Advanced)

### Objective
Create a stateful rate limiter that returns two closures sharing the same captured memory on the heap.

### Requirements
1. Write `MakeTokenBucket(capacity int) (take func() bool, refill func(tokens int))`:
   - Local variable: `tokens := capacity`.
   - Implement `take func() bool`:
     - If `tokens > 0`: decrement `tokens` by 1 and return `true`.
     - If `tokens <= 0`: return `false` (rate limit exceeded).
   - Implement `refill func(count int)`:
     - Add `count` to `tokens`.
     - Clamp to maximum `capacity` using Go's built-in `min(capacity, tokens + count)`.
   - Return both functions.
2. In `main()`:
   - Initialize `take, refill := MakeTokenBucket(3)`.
   - Call `take()` three times -> all return `true`.
   - Call `take()` a fourth time -> returns `false` (quota exhausted).
   - Call `refill(2)`.
   - Call `take()` twice -> both return `true`.
   - Call `take()` again -> returns `false`.
