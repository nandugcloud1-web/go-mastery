# Exercises: Module 2, Lesson 6 (Defined Types vs. Type Aliases)

These exercises test your ability to use defined types to enforce domain safety and type aliases for type equivalence.

---

## Exercise 1: Domain-Safe Currency Model with Defined Types

### Objective
Prevent accidental currency mixing using defined types in [exercises/02-language-fundamentals/lesson-06-defined-types/main.go](C:/Users/HCR867/Documents/Learn/go-mastery/exercises/02-language-fundamentals/lesson-06-defined-types/main.go).

### Requirements
1. Declare two defined types:
   ```go
   type USD int64
   type EUR int64
   ```
2. In `main()`:
   - Declare `walletUSD USD = 10_000` ($100.00 in cents).
   - Declare `invoiceEUR EUR = 5_000` (€50.00 in cents).
3. Attempting to calculate `walletUSD + invoiceEUR` directly will cause a compilation error.
4. Convert `invoiceEUR` to `USD` using a simulated exchange rate:
   - Assume 1 EUR = 1.10 USD (110 USD cents per 100 EUR cents: `USD(invoiceEUR * 110 / 100)`).
   - Compute `remainingUSD := walletUSD - convertedUSD`.
5. Print `remainingUSD` and its type using `%v (%T)`.

---

## Exercise 2: Type Aliases for Interchangeability

### Objective
Experience the complete interchangeability of type aliases.

### Requirements
1. Declare a type alias:
   ```go
   type OrderID = string
   ```
2. Declare a variable of type `OrderID`: `var id OrderID = "ord-987"`.
3. Declare a standard string variable: `var raw string = "ord-988"`.
4. Verify that you can assign `id = raw` directly **without any explicit type conversion**.
5. Print both variables.

---

## Exercise 3: Code Reading (Defined Type vs. Type Alias)

Examine the following code lines. Which specific assignment causes a compilation error, and why?

```go
1: type Kilometers float64
2: type Miles = float64
3: 
4: var km Kilometers = 10.0
5: var mi Miles = 6.2
6: var raw float64 = 15.0
7: 
8: mi = raw
9: km = raw
```
- Line 8 (`mi = raw`): Compiles or Error? Why?
- Line 9 (`km = raw`): Compiles or Error? Why?
