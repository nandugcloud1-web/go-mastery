# Exercises: Module 2, Lesson 4 (Primitive Numeric Types & Overflow)

These exercises test your understanding of Go's fixed-size integer taxonomy, explicit type conversion rules, runtime wraparound, and floating-point limitations.

---

## Exercise 1: Explicit Integer Conversion & Sizing

### Objective
Practice explicit type conversions between mismatched integer types in [exercises/02-language-fundamentals/lesson-04-numeric-types/main.go](C:/Users/HCR867/Documents/Learn/go-mastery/exercises/02-language-fundamentals/lesson-04-numeric-types/main.go).

### Requirements
1. Declare a variable `batchSize int32 = 500`.
2. Declare a variable `totalProcessed int64 = 100_000`.
3. Compute the remaining items as an `int64`:
   - Subtract `batchSize` from `totalProcessed`.
   - Remember: Go does NOT perform implicit conversion. You must explicitly convert `batchSize` to `int64`.
4. Print the remaining count and its type using `fmt.Printf("%v (%T)\n", ...)`.

---

## Exercise 2: Observing Runtime Overflow Wraparound

### Objective
Observe two's complement wraparound behavior in signed and unsigned integers.

### Requirements
1. Declare `var counter uint8 = 255`.
2. Increment `counter` by 1 (`counter = counter + 1`).
3. Print `counter` (it should wrap around to 0).
4. Declare `var maxSmallInt int16 = 32767`.
5. Increment `maxSmallInt` by 1.
6. Print `maxSmallInt` (it should wrap around to -32768).

---

## Exercise 3: Float Imprecision vs. Integer Cents

### Objective
Demonstrate why floating-point numbers are dangerous for financial accounting and how integer cents solve it.

### Requirements
1. In floats:
   - Declare `p1, p2 := 0.1, 0.2`.
   - Calculate `sum := p1 + p2`.
   - Print `sum == 0.3` (observe it evaluates to `false`).
2. In integer cents:
   - Represent $0.10 as `cents1 int64 = 10`.
   - Represent $0.20 as `cents2 int64 = 20`.
   - Calculate `centsSum := cents1 + cents2`.
   - Print `centsSum == 30` (observe it evaluates cleanly to `true`!).

---

## Exercise 4: Code Reading (Mismatched Types)

Examine the following code snippet. Will it compile? If not, what exact compiler error will occur, and on which line?

```go
1: package main
2: 
3: func main() {
4:     var x int = 100
5:     var y int64 = 200
6:     z := x + y
7:     _ = z
8: }
```
