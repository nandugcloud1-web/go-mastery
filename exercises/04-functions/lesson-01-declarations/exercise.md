# Exercises: Module 4, Lesson 1 (Function Declarations & Multiple Returns)

These exercises test your ability to declare functions with grouped parameters, return multiple values, unpack return values at call sites, and handle the blank identifier.

Work in [exercises/04-functions/lesson-01-declarations/main.go](exercises/04-functions/lesson-01-declarations/main.go).

---

## Exercise 1: Safe Division with Status Flag (Beginner)

### Objective
Implement integer division that computes both quotient and remainder safely without panicking.

### Requirements
Write a function `SafeDivide(dividend, divisor int) (int, int, bool)`:
1. If `divisor == 0`, immediately return `0, 0, false`.
2. Otherwise, calculate:
   - `quotient := dividend / divisor`
   - `remainder := dividend % divisor`
3. Return `quotient, remainder, true`.

In `main()`:
- Call `SafeDivide(25, 4)`, verify `ok == true`, and print: `Quotient: 6, Remainder: 1`.
- Call `SafeDivide(10, 0)`, check `!ok`, and print: `Division by zero rejected`.
- Call `SafeDivide(100, 3)`, discard the remainder using the blank identifier `_`, and print only the quotient.

---

## Exercise 2: Invoice Line Calculation (Intermediate)

### Objective
Implement an e-commerce invoice calculation function with multiple financial output values and input validation.

### Requirements
Write a function `CalculateInvoiceLine(unitPriceCents, quantity, taxRatePercent int) (int, int, int, bool)`:
1. **Validation:** If `unitPriceCents <= 0`, `quantity <= 0`, or `taxRatePercent < 0`, return `0, 0, 0, false`.
2. Calculate:
   - `subtotal := unitPriceCents * quantity`
   - `tax := (subtotal * taxRatePercent) / 100`
   - `total := subtotal + tax`
3. Return `subtotal, tax, total, true`.

In `main()`:
- Test with valid inputs: `unitPriceCents = 1500` ($15.00), `quantity = 3`, `taxRatePercent = 8` (8%).
  - Print formatted subtotal, tax, and total.
- Test with invalid input: `quantity = -2`.
  - Print validation rejection message.

---

## Exercise 3: Four-Score Summary (Advanced)

### Objective
Create a statistical summary function that aggregates four integer values and returns multiple metrics.

### Requirements
Write a function `SummarizeScores(s1, s2, s3, s4 int) (int, int, int, int)`:
1. Use parameter type grouping so all four parameters share a single `int` type specifier.
2. Use the built-in `min` and `max` functions to find the minimum and maximum scores.
3. Calculate the sum: `sum := s1 + s2 + s3 + s4`.
4. Calculate integer average: `avg := sum / 4`.
5. Return `minScore, maxScore, sum, avg`.

In `main()`:
- Call `SummarizeScores(85, 92, 78, 95)` and unpack all 4 values.
- Print: `Min: 78, Max: 95, Sum: 350, Avg: 87`.
