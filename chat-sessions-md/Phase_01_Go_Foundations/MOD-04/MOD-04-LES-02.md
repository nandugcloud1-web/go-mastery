# Phase 1: Go Foundations
## Module 4: Functions and Functional Concepts
### Lesson 2: Named Return Values, Naked Returns, and Variable Shadowing Pitfalls

---

### A. Lesson Identification
- **Identifier:** `MOD-04-LES-02`
- **Topic:** Named Return Values, Naked Returns, Zero-Value Allocation, and Variable Shadowing Pitfalls
- **Difficulty:** Foundational
- **Prerequisites:** `MOD-04-LES-01`
- **Learning Objectives:**
  1. Understand named return values in function signatures as living documentation.
  2. Understand the zero-value allocation lifecycle of named return variables.
  3. Master naked (`bare`) returns and know when they are idiomatic vs. when they become an anti-pattern.
  4. Diagnose and prevent the silent variable shadowing pitfall (`:=`) in inner blocks.

---

### B. Real-World Engineering Problem

Consider reading the signature of a coordinate transformation function:

```go
func ConvertCoordinates(x, y float64) (float64, float64, float64, bool)
```

Without reading the implementation or external documentation, the caller cannot tell:
- Is the first `float64` latitude, longitude, or altitude?
- What are the second and third values?
- What does the `bool` represent?

Go allows developers to give names to return parameters directly in the signature:

```go
func ConvertCoordinates(x, y float64) (lat, lon, alt float64, ok bool)
```

Now, the function signature acts as self-verifying, living documentation rendered automatically by `go doc` and IDE tooltips.

However, named return values introduce two distinct language behaviors:
1. **Zero-value allocation:** Named return values are treated as local variables defined at the top of the function body.
2. **Naked returns:** Writing a bare `return` statement with no arguments automatically returns whatever values the named variables hold.

When combined with variable shadowing (`:=`), these behaviors create some of the most dangerous, silent bugs in Go codebases.

---

### C. Why the Concept Exists in Go

1. **Self-Documenting Signatures:** When returning multiple values of the same primitive type (e.g. three `int`s), naming them prevents callers from confusing parameter order (e.g., `(width, height int)` vs `(int, int)`).
2. **Cleaner Resource Cleanup:** Named return values allow deferred functions (`defer`, covered in Lesson 6) to read and modify return values before control returns to the caller.
3. **Simplicity for Short Functions:** For 2–4 line helper routines, declaring named returns allows a simple naked `return` without repeating variable names.

---

### D. Mental Model

Think of named returns as variable declarations placed automatically at the very top of your function:

```go
func Divide(dividend, divisor int) (quotient, remainder int, ok bool) {
    // Under the hood, Go has ALREADY declared:
    // var quotient int = 0
    // var remainder int = 0
    // var ok bool = false
    ...
}
```

Because these variables are already declared in the function scope:
- You do **not** use `:=` to assign to them; you use simple assignment `=`.
- A bare `return` grabs whatever values are currently in those variables and returns them.
- If you use `:=` inside an `if` or `for` block with the same name, you **shadow** the return variable, creating a private inner variable while the outer return variable remains unchanged!

---

### E. Core Concepts & Mechanics

#### 1. Syntax Rules
- **All or None:** You cannot name some returns and leave others unnamed:
  ```go
  // COMPILE ERROR: mixed named and unnamed function results
  func Bad(a int) (result int, bool) 

  // VALID:
  func Good(a int) (result int, ok bool)
  ```
- **Consecutive Types:** Just like parameters, consecutive named returns of the same type can be grouped:
  ```go
  func MinMax(a, b int) (minVal, maxVal int)
  ```

#### 2. Naked Returns
When return variables are named, you can write `return` with no arguments:
```go
func MinMax(a, b int) (minVal, maxVal int) {
    minVal = min(a, b)
    maxVal = max(a, b)
    return // Returns current minVal and maxVal
}
```

#### 3. Explicit Returns Override Named Variables
Even if a function has named return variables, an explicit `return` expression overrides them:
```go
func Divide(dividend, divisor int) (quotient, remainder int, ok bool) {
    if divisor == 0 {
        return 0, 0, false // Explicitly overrides named variables
    }
    return dividend / divisor, dividend % divisor, true
}
```

#### 4. The Dangerous Shadowing Trap
Look closely at this buggy function:
```go
func CalculateDiscount(price int, isMember bool) (finalPrice int) {
    if isMember {
        // FATAL BUG: 'finalPrice :=' creates an inner-block variable!
        finalPrice := price - (price * 20 / 100)
    } else {
        finalPrice = price
    }
    return // Returns outer finalPrice (which is still 0)!
}
```
At runtime, if `isMember == true`, the function silently returns **`0`**!
The fix is to use simple assignment (`finalPrice = ...`) or, even better, explicit returns (`return finalPrice`).

---

### F. Minimal Runnable Example

The runnable demonstration is in `lessons/04-functions/lesson-02-named-returns/main.go`:

```go
package main

import "fmt"

func divideNamed(dividend, divisor int) (quotient, remainder int, ok bool) {
	if divisor == 0 {
		return // naked return: returns zero values (0, 0, false)
	}
	quotient = dividend / divisor
	remainder = dividend % divisor
	ok = true
	return // naked return
}

func buggyDiscount(originalPrice int, isMember bool) (finalPrice int) {
	if isMember {
		finalPrice := originalPrice - (originalPrice * 20 / 100) // SHADOWED!
		fmt.Printf("  [Inside member block] Shadowed local = %d\n", finalPrice)
	} else {
		finalPrice = originalPrice
	}
	return // Returns outer finalPrice (0)!
}

func main() {
	q, r, ok := divideNamed(22, 5)
	fmt.Printf("22 / 5 => quotient: %d, remainder: %d, ok: %t\n", q, r, ok)

	buggyResult := buggyDiscount(1000, true)
	fmt.Printf("Buggy Discount: $%d (Expected $800! Got 0 due to shadowing)\n", buggyResult)
}
```

Run command:
```bash
go run lessons/04-functions/lesson-02-named-returns/main.go
```

Output:
```text
=== Demo 1: Named Return Values with Naked Return ===
22 / 5 => quotient: 4, remainder: 2, ok: true
10 / 0 => ok: false (zero values returned)

=== Demo 2: Named Returns for Documentation with Explicit Return ===
22 / 5 => quotient: 4, remainder: 2, ok: true

=== Demo 3: The Dangerous Shadowing Trap ===
  [Inside member block] Shadowed local finalPrice = 800
Buggy Discount for Member: $0 (Expected $800! Got 0 due to shadowing)

Fixed Discount for Member: $800 (Correct!)
```

---

### G. Internal Execution & Memory Lifecycle

1. **Stack/Register Binding:** Named return variables are assigned memory locations in the function frame (or bound to ABIInternal output registers) at the function entry point.
2. **Zeroed Memory:** Unlike C or C++ where uninitialized local variables contain random memory garbage, Go zero-initializes all named return variables before user code starts.
3. **Copy at Return:** On a naked `return`, the compiler emits instructions copying the current contents of the named return slots into the ABI output registers. If an explicit `return a, b` is used, the compiler copies `a` and `b` directly into the return registers instead.

---

### H. Practical Implementation: Box Geometry & Validation

```go
func CalculateBox(length, width, height int) (volume, surfaceArea int, valid bool) {
	if length <= 0 || width <= 0 || height <= 0 {
		return 0, 0, false // Explicit return makes failure boundaries crystal clear
	}

	volume = length * width * height
	surfaceArea = 2 * (length*width + width*height + height*length)
	valid = true

	return volume, surfaceArea, valid // Explicit return is safe and readable
}
```

---

### I. Incorrect versus Correct Implementation

#### 1. Mixing named and unnamed returns
```go
// INCORRECT:
func Parse(s string) (data string, bool) // Compile Error!

// CORRECT:
func Parse(s string) (data string, ok bool)
```

#### 2. Naked returns in long, branching functions
```go
// BAD PRACTICE: Naked return in 30-line function
func ProcessTransaction(tx int) (status int, errCode int) {
    // 30 lines of loops, switches, if/else statements...
    return // Reader has to scroll back up and trace every assignment!
}

// IDIOMATIC GO:
func ProcessTransaction(tx int) (status int, errCode int) {
    // 30 lines...
    return finalStatus, finalErrCode // Immediately obvious to the reviewer
}
```

---

### J. Java and Python Comparison

| Characteristic | Go | Java | Python |
|---|---|---|---|
| **Named Returns in Signature** | Native feature (`func F() (x, y int)`) | Not supported | Not supported (docstrings only) |
| **Naked Returns** | Supported (`return`) | Not supported | Not supported |
| **Zero-Value Guarantee** | Guaranteed (`0`, `false`, `""`) | Java fields are zeroed; local vars are uninitialized | `None` by convention, raises `UnboundLocalError` |
| **Shadowing Vulnerability** | Severe risk with `:=` inside blocks | Java compiler rejects duplicate local var in same scope | Python `nonlocal` / scope rules apply |

---

### K. Engineering Decisions: Senior Guidance on Naked Returns

- **When to Name Returns:**
  - **Always** when returning multiple values of the same type (e.g. `(lat, lon float64)` or `(min, max int)`). It provides permanent, living documentation.
  - When writing functions that use `defer` to alter return values (e.g. attaching error context).
- **When to Avoid Naked Returns:**
  - The standard Go community guideline (including Google's Go style guide) advises against naked returns in functions longer than a few lines.
  - **Senior Rule of Thumb:** *Name your return values for clarity in documentation, but use explicit returns for clarity in execution.*

---

### L. Hands-on Exercises

Implement your solutions in `exercises/04-functions/lesson-02-named-returns/main.go`. Detailed specifications are in `exercises/04-functions/lesson-02-named-returns/exercise.md`.

#### Exercise 1 (Beginner): Min and Max with Named Returns
Implement `MinMaxNamed(a, b, c int) (minVal, maxVal int)`:
- Assign `minVal = min(a, b, c)` and `maxVal = max(a, b, c)`.
- Use a naked `return`.
- In `main()`, test `MinMaxNamed(45, 12, 89)` and verify output `Min: 12, Max: 89`.

#### Exercise 2 (Intermediate): Box Dimensions & Surface Area
Implement `CalculateBox(length, width, height int) (volume, surfaceArea int, valid bool)`:
- If any dimension is `<= 0`, return immediately.
- Otherwise calculate `volume` and `surfaceArea`, set `valid = true`, and use an explicit return: `return volume, surfaceArea, valid`.
- Test in `main()` with valid `(10, 5, 2)` and invalid `(-1, 5, 2)`.

#### Exercise 3 (Advanced): Diagnose & Fix Variable Shadowing
In the starter file, inspect `BuggyTaxCalculator`.
- Notice that it uses `tax := ...` inside an `if` block followed by a naked return, which silently returns `tax = 0`.
- Fix the bug so that `tax` is properly modified and explicit `return tax, total` is used.
- Test in `main()` with subtotal `2000` and tax rate `10%` to verify `Tax: 200, Total: 2200`.

---

### M. Knowledge Verification

1. **What is the compilation error if a developer writes `func Fetch() (data string, bool)`? What is Go's rule regarding naming return values?**
2. **Explain why using a naked `return` in a 40-line function with multiple `if/else` branches is considered an engineering anti-pattern in production Go codebases.**
3. **If a function declares `func Process() (count int)`, what happens if the function body contains `if condition { count := 10 }` followed by `return`? What value is received by the caller, and why?**

---

### N. Summary

- **Named returns:** Pre-declare return variables at function scope with zero values.
- **Naked returns:** Bare `return` returns current values of named return variables.
- **Shadowing pitfall:** Never use `:=` with a named return variable inside an inner block.
- **Best practice:** Name returns for documentation; return explicitly for readability.

---

You can now:
1. Implement the exercises in `exercises/04-functions/lesson-02-named-returns/main.go` and answer the quiz questions, then reply **`REVIEW MY CODE`**.
2. Or use **`SKIP_NEXT`** to fast-track to `MOD-04-LES-03` (Pass-by-value semantics).
3. Or use **`REVISIT_EXERCISE`** to go back and resolve the deferred `MOD-04-LES-01` exercises!