# Exercises: Module 4, Lesson 2 (Named Returns, Naked Returns & Shadowing)

These exercises test your mastery of named return values, self-documenting signatures, and diagnosing/fixing variable shadowing bugs.

Work in [exercises/04-functions/lesson-02-named-returns/main.go](exercises/04-functions/lesson-02-named-returns/main.go).

---

## Exercise 1: Min and Max with Named Returns (Beginner)

### Objective
Implement `MinMaxNamed(a, b, c int) (minVal, maxVal int)` using named return variables.

### Requirements
1. In the signature, name the return values `minVal` and `maxVal`.
2. Assign `minVal = min(a, b, c)` and `maxVal = max(a, b, c)`.
3. Use a naked `return`.
4. In `main()`, call `MinMaxNamed(45, 12, 89)` and verify the output: `Min: 12, Max: 89`.

---

## Exercise 2: Box Dimensions & Area (Intermediate)

### Objective
Implement `CalculateBox(length, width, height int) (volume, surfaceArea int, valid bool)` with validation and explicit returns.

### Requirements
1. If `length <= 0 || width <= 0 || height <= 0`, immediately return (all named return variables default to 0 and false).
2. Otherwise:
   - `volume = length * width * height`
   - `surfaceArea = 2 * (length*width + width*height + height*length)`
   - `valid = true`
3. Return using an explicit `return volume, surfaceArea, valid`.
4. In `main()`:
   - Test with `(10, 5, 2)` -> `Volume: 100, Surface Area: 160, Valid: true`.
   - Test with invalid input `(-1, 5, 2)` -> `Valid: false`.

---

## Exercise 3: Debug & Fix the Shadowing Trap (Advanced)

### Objective
Diagnose and fix a variable shadowing bug where `tax` is shadowed inside an `if` statement, causing a naked return to return `0` tax.

### Requirements
1. Observe the provided starter function `BuggyTaxCalculator`.
2. Run it and note why it returns `tax: 0` even when tax should be calculated.
3. Fix the function so that:
   - The named return variable `tax` is properly modified without creating a shadowed local variable.
   - An explicit `return tax, total` is used instead of a naked return.
4. Verify in `main()` with subtotal `2000` ($20.00) and tax rate `10`% -> `Tax: 200, Total: 2200`.
