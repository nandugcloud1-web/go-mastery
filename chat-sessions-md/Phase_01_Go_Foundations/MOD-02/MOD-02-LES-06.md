# Module 2, Lesson 6: Defined Types vs. Type Aliases

---

### A. Lesson Identification
- **Module Number:** `02` (Variables, Constants and Primitive Data Types)
- **Lesson Number:** `MOD-02-LES-06`
- **Topic:** Defined Types (`type NewType UnderlyingType`) vs. Type Aliases (`type Alias = ExistingType`), Domain Modeling, and Type Safety
- **Difficulty Level:** Foundational
- **Prerequisites:** `MOD-02-LES-01` through `MOD-02-LES-05`
- **Learning Objectives:**
  1. Understand the difference between a **Defined Type** (`type T U`) and a **Type Alias** (`type T = U`).
  2. Use defined types to prevent catastrophic domain bugs (e.g. accidentally adding Celsius to Fahrenheit or USD to EUR).
  3. Understand the concept of an **underlying type** and when explicit conversions are legal.
  4. Understand why Type Aliases exist (codebase refactoring and migration).
  5. Contrast Go's zero-cost defined types with Java's wrapper classes and Python's `NewType`.

---

### B. Real-World Problem
In large-scale domain modeling, **primitive obsession** (using raw primitives like `float64`, `int64`, or `string` for everything) causes catastrophic bugs:

- **The $327 Million Mars Climate Orbiter Crash (1999):** NASA lost the Mars Climate Orbiter because ground software produced thruster values in imperial **pound-force-seconds**, while the onboard navigation software expected metric **newton-seconds**. Because both were represented as standard floating-point numbers, the compiler could not detect the unit mismatch, and the spacecraft burned up in the Martian atmosphere.
- **Financial Currency Mixing:** If a bank transaction engine uses raw `int64` for all currency amounts, a developer can accidentally write:
  ```go
  total := usdBalance + eurBalance // ❌ Logically catastrophic, but compiles if both are int64!
  ```
- **In Java:** Preventing this requires writing a wrapper class (`class USD { private final long cents; ... }`). This creates heap allocations, object headers, and garbage collection pressure for every transaction.
- **In Python:** `typing.NewType` exists, but it is only an optional linter hint; at runtime, Python treats `USD(100) + EUR(50)` as normal numbers with zero enforcement.

Go solves this with **Defined Types**: compile-time type safety with **zero runtime overhead**.

---

### C. Why the Concept Exists
1. **Domain Safety without Overhead:** A defined type creates a distinct type that cannot be accidentally mixed with other types, yet compiles down to the exact same machine instructions as the underlying primitive.
2. **Refactoring with Type Aliases:** When moving code between packages across a large repository, a type alias (`type T = OtherPkg.T`) lets existing code compile without breaking backwards compatibility.

---

### D. Mental Model: Defined Types vs. Type Aliases

```text
┌─────────────────────────────────────────────────────────────┐
│                 Go Custom Type Taxonomy                     │
└──────────────────────────────┬──────────────────────────────┘
                               │
       ┌───────────────────────┴───────────────────────┐
       ▼                                               ▼
[ Defined Type ]                              [ Type Alias ]
type USD int64                                type OrderID = string
(Notice NO equals sign)                       (Notice EQUALS sign '=')
- Creates a BRAND NEW, distinct type.         - Creates a SYNONYM for the same type.
- Cannot be mixed without conversion:         - 100% interchangeable without conversion:
    var u USD = 100                               var id OrderID = "123"
    var x int64 = u  // ❌ COMPILE ERROR           var s string = id  //  VALID!
    var x int64 = int64(u) //  OK!
```

---

### E. Syntax and Language Rules

#### 1. Defined Types (`type NewType UnderlyingType`)
```go
type Celsius float64
type Fahrenheit float64

var c Celsius = 100.0
var f Fahrenheit = 212.0

// ❌ COMPILE ERROR: mismatched types Celsius and Fahrenheit!
sum := c + f 
```
Even though both have underlying type `float64`, the compiler treats them as completely separate, incompatible types!

#### Converting Between Defined Types:
Explicit conversion is legal because both types share the underlying type `float64`:
```go
// Formula: F = C * 9/5 + 32
f = Fahrenheit(c*9/5 + 32) // Explicit conversion to Fahrenheit
```

#### 2. Type Aliases (`type Alias = ExistingType`)
```go
type StringID = string // The '=' makes it an alias

var id StringID = "usr-100"
var raw string = id // VALID! No conversion needed.
```

Built-in aliases in Go that you have already used:
- `byte` is an alias for `uint8` (`type byte = uint8`)
- `rune` is an alias for `int32` (`type rune = int32`)
- `any` is an alias for `interface{}` (`type any = interface{}`)

---

### F. Minimal Runnable Example

We have placed this demonstration in `lessons/02-language-fundamentals/lesson-06-defined-types/main.go`:

```go
package main

import "fmt"

type Celsius float64
type Fahrenheit float64
type StringID = string // Type Alias

func main() {
	var c Celsius = 100.0
	var f Fahrenheit = 72.0

	fmt.Printf("Celsius:    %.1f (%T)\n", c, c)
	fmt.Printf("Fahrenheit: %.1f (%T)\n", f, f)

	// Explicit conversion using underlying float64 formula:
	convertedF := Fahrenheit(c*9/5 + 32)
	fmt.Printf("Converted:  %.1f (%T)\n", convertedF, convertedF)

	// Type Alias is 100% interchangeable with string:
	var id StringID = "usr-1001"
	var raw string = id // No conversion needed!
	fmt.Printf("Alias ID:   %s (%T)\n", raw, raw)
}
```

#### Run with:
```powershell
go run .\lessons\02-language-fundamentals\lesson-06-defined-types\main.go
```

#### Output:
```text
Celsius:    100.0 (main.Celsius)
Fahrenheit: 72.0 (main.Fahrenheit)
Converted:  212.0 (main.Fahrenheit)
Alias ID:   usr-1001 (string)
```

---

### G. Hands-On Exercises

Your exercise workspace has been created at:
- **Exercise Spec:** `exercises/02-language-fundamentals/lesson-06-defined-types/exercise.md`
- **Starter File:** `exercises/02-language-fundamentals/lesson-06-defined-types/main.go`

#### Exercise 1: Domain-Safe Currency Model with Defined Types
In `exercises/02-language-fundamentals/lesson-06-defined-types/main.go`:
1. Declare two defined types:
   ```go
   type USD int64
   type EUR int64
   ```
2. In `main()`:
   - Declare `walletUSD USD = 10_000` ($100.00 in cents).
   - Declare `invoiceEUR EUR = 5_000` (€50.00 in cents).
3. Convert `invoiceEUR` to `USD` using a simulated exchange rate:
   - `convertedUSD := USD(invoiceEUR * 110 / 100)`
   - Compute `remainingUSD := walletUSD - convertedUSD`.
4. Print `remainingUSD` and its type (`%v (%T)`).

#### Exercise 2: Type Aliases for Interchangeability
1. Declare a type alias: `type OrderID = string`
2. Declare `var id OrderID = "ord-987"`.
3. Declare `var raw string = "ord-988"`.
4. Assign `id = raw` directly without any explicit type conversion, and print both.

#### Exercise 3: Code Reading (Defined Type vs. Type Alias)
Examine these lines. Which line causes a compilation error, and why?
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

---

### H. Knowledge Verification
1. **Syntax Distinction:** What single character differentiates a Type Alias declaration from a Defined Type declaration?
2. **Type Safety:** If `type USD int64` and `type EUR int64` share the exact same underlying type, why does Go prevent `total := myUSD + myEUR`? What software engineering problem does this prevent?
3. **Refactoring Use Case:** When would a software engineering team use a Type Alias (`type T = OtherT`) instead of a Defined Type?

---

### I. Summary
- **Key Takeaways:** Defined types (`type T U`) create brand new types with zero runtime overhead, enforcing domain boundary checks at compile time. Type aliases (`type T = U`) create synonyms that are 100% interchangeable without conversion.
- **Rule of Thumb:** Use defined types for domain concepts (currency, temperatures, units of measure); use type aliases when refactoring or renaming types across packages.
- **What Comes Next:** `MOD-02-LES-07`: Operators, Precedence, Bitwise Operations, and Built-In Functions (the final lesson of Module 2 before Milestone 2!).

---

**Next step:** Implement the exercises in `exercises/02-language-fundamentals/lesson-06-defined-types/main.go`, test them with `go run`, and reply with your answers to the Knowledge Verification and code-reading questions!