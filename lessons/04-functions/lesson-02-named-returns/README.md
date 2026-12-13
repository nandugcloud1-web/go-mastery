# Module 4, Lesson 2: Named Return Values, Naked Returns, and Variable Shadowing Pitfalls

- **Identifier:** `MOD-04-LES-02`
- **Difficulty:** Foundational
- **Prerequisites:** `MOD-04-LES-01`
- **Estimated Study Time:** 25-30 minutes

---

## 1. Real-World Engineering Problem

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

## 2. Syntax & Zero-Value Initialization

Named return values are declared like parameters in the return list:

```go
func Divide(dividend, divisor int) (quotient, remainder int, ok bool) {
    // quotient == 0, remainder == 0, ok == false automatically!
    if divisor == 0 {
        return // Returns (0, 0, false)
    }
    quotient = dividend / divisor
    remainder = dividend % divisor
    ok = true
    return // Returns (quotient, remainder, true)
}
```

### Key Rules:
1. **All or None:** You cannot name only some return parameters. Either all return values are named, or none are:
   ```go
   // COMPILE ERROR: mixed named and unnamed function results
   func Bad(a int) (result int, bool)
   ```
2. **Zero-Value Guarantee:** The named return variables are initialized to their zero values before the first line of the function executes.
3. **Explicit Returns Override Named Variables:** Even if return values are named, you can still return explicit values:
   ```go
   func Divide(dividend, divisor int) (quotient, remainder int, ok bool) {
       if divisor == 0 {
           return 0, 0, false
       }
       return dividend / divisor, dividend % divisor, true // Overrides!
   }
   ```

---

## 3. The Dangerous Shadowing Pitfall

Because named return values are function-scoped variables, any inner block (`if`, `switch`, `for`) that uses short variable declaration (`:=`) with the same name creates a **shadowed local variable**:

```go
func CalculateDiscount(price int, isMember bool) (finalPrice int) {
    if isMember {
        // FATAL BUG: 'finalPrice :=' creates an inner-block variable!
        finalPrice := price - (price * 20 / 100) 
        // The outer 'finalPrice' remains 0!
    } else {
        finalPrice = price
    }
    return // Naked return returns outer 'finalPrice' -> 0!
}
```

### Why is this bug so dangerous?
- The compiler does not prevent it (variable shadowing in nested blocks is legal Go syntax).
- The program compiles without error.
- At runtime, if `isMember` is true, the function silently returns `0` instead of the discounted price!
- **Prevention:**
  1. Use simple assignment (`=`) instead of declaration (`:=`) when updating named return variables.
  2. Avoid naked returns in any function longer than 3–5 lines. Always prefer explicit `return finalPrice`.

---

## 4. Engineering Decisions: When to Use Named Returns

### When to use named returns:
1. **Self-Documenting Signatures:** When returning multiple values of the same type:
   - `func Split(path string) (dir, file string)`
   - `func MinMax(a, b int) (minVal, maxVal int)`
2. **Defer Mutation:** (Covered in Lesson 6) A deferred function can inspect or mutate named return values before the caller receives them.

### When to avoid naked returns:
- **Google Go Style Guide & Idiomatic Best Practice:**
  - Naked returns are acceptable only in tiny, obvious functions (under 5 lines).
  - In functions longer than 5-10 lines or functions with multiple branches, naked returns harm readability because the reader has to scroll through lines of code to determine what values are currently held by the return variables.
  - **Rule of thumb:** *Name your returns for documentation, but write explicit returns for clarity.*
