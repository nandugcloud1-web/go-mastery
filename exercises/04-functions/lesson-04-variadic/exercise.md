# Exercises: Module 4, Lesson 4 (Variadic Functions & Slice Conversion)

These exercises test your ability to declare and call variadic functions, handle zero-argument cases, pass exploded slices (`slice...`), and design APIs with compile-time argument guarantees.

Work in [exercises/04-functions/lesson-04-variadic/main.go](exercises/04-functions/lesson-04-variadic/main.go).

---

## Exercise 1: Safe Average Calculator (Beginner)

### Objective
Implement a variadic function that handles zero arguments safely and can accept individual numbers or exploded slices.

### Requirements
Write `Average(nums ...int) (int, bool)`:
1. If `len(nums) == 0`, immediately return `0, false`.
2. Otherwise, loop through `nums` to compute the sum.
3. Calculate the integer average: `avg := sum / len(nums)`.
4. Return `avg, true`.

In `main()`:
- Call `Average(10, 20, 30, 40)` -> Verify average is `25`.
- Call `Average()` (zero arguments) -> Verify `ok` is `false`.
- Declare `grades := []int{80, 90, 100}` and call `Average(grades...)` -> Verify average is `90`.

---

## Exercise 2: Discounted Order Total (Intermediate)

### Objective
Combine a fixed parameter with a variadic tail to calculate an order with discount.

### Requirements
Write `CalculateOrder(discountPct int, pricesCents ...int) (subtotal, discount, total int)`:
1. The first parameter is `discountPct int`.
2. The second parameter is variadic `pricesCents ...int`.
3. Loop through `pricesCents` to sum up `subtotal`.
4. Calculate `discount = (subtotal * discountPct) / 100`.
5. Calculate `total = subtotal - discount`.
6. Return `subtotal, discount, total`.

In `main()`:
- Call `CalculateOrder(15, 2500, 4000, 1500)` ($25.00, $40.00, $15.00 with 15% discount).
- Print formatted subtotal, discount, and total.

---

## Exercise 3: Compile-Time Minimum Requirement Pattern (Advanced)

### Objective
Design a variadic function that guarantees at compile-time that at least one argument is supplied.

### Requirements
Write `MaxAtLeastOne(first int, rest ...int) int`:
1. `first int` is a required positional parameter.
2. `rest ...int` allows zero or more additional integers.
3. Initialize `currentMax := first`.
4. Loop through `rest`. If any value is greater than `currentMax`, update `currentMax = max(currentMax, v)`.
5. Return `currentMax`.

In `main()`:
- Test calling with a single value: `MaxAtLeastOne(42)` -> returns `42`.
- Test calling with multiple values: `MaxAtLeastOne(10, 55, 32, 99, 4)` -> returns `99`.
- Verify why `MaxAtLeastOne()` with 0 arguments fails at compile time, eliminating a runtime check.
