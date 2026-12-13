# Exercises: Module 4, Lesson 6 (`defer` Fundamentals & Execution Order)

These exercises test your ability to predict and control `defer` execution order, differentiate immediate argument evaluation from closure evaluation, and use deferred closures to mutate named return values.

Work in [exercises/04-functions/lesson-06-defer/main.go](exercises/04-functions/lesson-06-defer/main.go).

---

## Exercise 1: LIFO Resource Teardown (Beginner)

### Objective
Demonstrate the Last-In, First-Out (LIFO) execution order of multiple deferred statements.

### Requirements
Write `SimulateTransaction()`:
1. Print `"Beginning banking transaction..."`.
2. Register 3 deferred statements in this order:
   - `defer fmt.Println("1. Database connection closed")`
   - `defer fmt.Println("2. Transaction log flushed")`
   - `defer fmt.Println("3. Row-level lock released")`
3. Print `"Performing account transfer..."`.
4. Run in `main()` and verify that the deferred statements execute in reverse order (3, then 2, then 1).

---

## Exercise 2: Immediate Evaluation vs. Closure Capture (Intermediate)

### Objective
Demonstrate how direct deferred calls evaluate arguments immediately, while deferred closures evaluate variables at function exit.

### Requirements
Write `EvaluationComparison()`:
1. Declare a variable `status := "PENDING"`.
2. Register a direct deferred call:
   `defer fmt.Printf("Direct deferred status:  %s\n", status)`
3. Register a deferred closure:
   `defer func() { fmt.Printf("Closure deferred status: %s\n", status) }()`
4. Update `status = "SUCCESS"`.
5. Print `"Inside function body: status set to SUCCESS"`.
6. Run in `main()` and observe:
   - Why did the direct call print `"PENDING"`?
   - Why did the closure call print `"SUCCESS"`?
   - Which one printed first, and why?

---

## Exercise 3: Post-Calculation Voucher Adjustment (Advanced)

### Objective
Use a deferred closure to inspect and mutate a named return value before it is returned to the caller.

### Requirements
Write `SafeDiscountCalculator(priceCents, discountPct int, applyVoucher bool) (finalPriceCents int)`:
1. Use named return `finalPriceCents int`.
2. Register a deferred closure:
   - If `applyVoucher` is true:
     - Deduct 500 cents ($5.00) from `finalPriceCents`.
     - Ensure the price cannot be negative using Go's built-in `max(0, finalPriceCents)`.
3. In the main body:
   - Compute `discount := (priceCents * discountPct) / 100`.
   - Set `finalPriceCents = priceCents - discount`.
   - Return `finalPriceCents`.
4. In `main()`:
   - Test `(5000, 10, false)` ($50.00 with 10% discount, no voucher) -> returns `4500` ($45.00).
   - Test `(5000, 10, true)`  ($50.00 with 10% discount + $5 voucher) -> returns `4000` ($40.00).
   - Test `(300, 0, true)`    ($3.00 with $5 voucher) -> returns `0` (clamped, no negative price).
