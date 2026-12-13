# Module 2, Lesson 4: Primitive Numeric Types — Signed, Unsigned, Floats, and Overflow

---

### A. Lesson Identification
- **Module Number:** `02` (Variables, Constants and Primitive Data Types)
- **Lesson Number:** `MOD-02-LES-04`
- **Topic:** Primitive Numeric Types: Signed vs. Unsigned Integers, Architecture-Dependent `int`/`uint`, IEEE 754 Floats, Runtime Wraparound, and Explicit Conversions
- **Difficulty Level:** Foundational
- **Prerequisites:** `MOD-02-LES-01` through `MOD-02-LES-03`
- **Learning Objectives:**
  1. Master Go's integer taxonomy: `int8`, `int16`, `int32`, `int64`, `uint8`, `uint16`, `uint32`, `uint64`.
  2. Understand why architecture-dependent `int` and `int64` are distinct, non-interchangeable types.
  3. Master Go's **Zero Implicit Conversion Rule** (why all type conversions must be explicit).
  4. Understand integer overflow and underflow behavior (compile-time error vs. runtime two's complement wraparound).
  5. Understand floating-point imprecision (`float32`/`float64`) and why financial applications use integer cents instead of floats.

---

### B. Real-World Problem
In systems and financial engineering, numeric type misunderstandings cause catastrophic failures:

- **The Integer Overflow Catastrophe:** Ariane 5 Flight 501 exploded 37 seconds after launch in 1996 because a 64-bit floating-point value was converted to a 16-bit signed integer (`int16`), causing an arithmetic overflow that crashed the navigation computer.
- **The Floating-Point Accounting Bug:** In Python or Java, writing `0.1 + 0.2 == 0.3` evaluates to `False`. If an e-commerce or fintech system uses standard IEEE 754 floats to calculate account balances, micro-rounding errors compound across millions of transactions, leading to missing money and failed reconciliation audits.
- **The Implicit Casting Trap (C/C++):** In C, passing an `int32` to a function expecting `int64` happens silently. Mixing signed and unsigned integers (`int` vs `unsigned int`) can silently convert negative numbers into massive positive numbers, bypassing security boundary checks.

Go addresses these dangers by enforcing **strict type segregation (zero implicit conversions)**, providing **fixed-size integer types**, and making **overflow rules explicit**.

---

### C. Why the Concept Exists
1. **Absolute Predictability:** Go refuses to automatically convert types behind your back. If you want to add an `int32` to an `int64`, you must explicitly write `int64(a) + b`.
2. **Architecture Safety:** An `int` on a 64-bit machine is 8 bytes, but on a 32-bit machine it is 4 bytes. By treating `int` and `int64` as distinct types, Go ensures code written on a 64-bit laptop does not break when deployed to a 32-bit ARM device.
3. **Explicit Performance:** You control memory footprint down to the exact byte count (`int8` vs `int64`).

---

### D. Mental Model: Go's Numeric Taxonomy

```text
┌────────────────────────────────────────────────────────────────────────┐
│                        Go Numeric Types                                │
└───────────────────────────────────┬────────────────────────────────────┘
                                    │
         ┌──────────────────────────┼──────────────────────────┐
         ▼                          ▼                          ▼
[ Signed Integers ]       [ Unsigned Integers ]       [ Floating Point ]
(Negative & Positive)     (Zero & Positive Only)      (IEEE 754 Standard)
- int8   (1 byte)         - uint8 / byte (1 byte)     - float32 (4 bytes)
- int16  (2 bytes)        - uint16       (2 bytes)    - float64 (8 bytes, default)
- int32  (4 bytes)        - uint32       (4 bytes)
- int64  (8 bytes)        - uint64       (8 bytes)
- int    (Arch-sized)     - uint         (Arch-sized)
```

---

### E. Syntax and Language Rules

#### 1. The Zero Implicit Conversion Rule
In Go, **there are no implicit type promotions**:
```go
var a int32 = 50
var b int64 = 100

// ❌ COMPILE ERROR: invalid operation: a + b (mismatched types int32 and int64)
total := a + b 

//  CORRECT: Explicit conversion is required!
total := int64(a) + b
```

Even `int` and `int64` require conversion:
```go
var x int = 10
var y int64 = 20

// ❌ COMPILE ERROR: mismatched types int and int64
sum := x + y 

//  CORRECT:
sum := int64(x) + y
```

#### 2. Overflow Behavior
- **Compile Time (Constants):** If a constant exceeds the type's bounds, compilation **halts immediately**:
  ```go
  // ❌ COMPILE ERROR: constant 300 overflows uint8 (max 255)
  var b uint8 = 300 
  ```
- **Runtime (Variables):** Variable arithmetic uses two's complement wraparound silently (identical to Java and C):
  ```go
  var u uint8 = 255
  u = u + 1 // Wraps around to 0!

  var s int8 = 127
  s = s + 1 // Wraps around to -128!
  ```

#### 3. Floating-Point Imprecision (`float32` vs `float64`)
Because computers represent floating-point numbers in binary (base 2), decimal fractions like `0.1` and `0.2` cannot be represented with infinite precision:
```go
var p1 float64 = 0.1
var p2 float64 = 0.2
sum := p1 + p2

fmt.Println(sum)        // Prints: 0.30000000000000004
fmt.Println(sum == 0.3) // Prints: false!
```

**Financial Rule:** Never store money as `float64`. Store money as an integer count of the smallest currency unit (e.g. cents, paise, satoshis). $19.99 is stored as `1999` in an `int64`.

---

### F. Minimal Runnable Example

We have placed this demonstration in `lessons/02-language-fundamentals/lesson-04-numeric-types/main.go`:

```go
package main

import (
	"fmt"
	"unsafe"
)

func main() {
	var smallInt int8 = 127
	var standardInt int = 42
	var explicit64 int64 = 42

	fmt.Printf("int8:       %d (Size: %d byte)\n", smallInt, unsafe.Sizeof(smallInt))
	fmt.Printf("int (arch): %d (Size: %d bytes)\n", standardInt, unsafe.Sizeof(standardInt))
	fmt.Printf("int64:      %d (Size: %d bytes)\n", explicit64, unsafe.Sizeof(explicit64))

	// Explicit conversion required:
	standardInt = int(explicit64)

	// Runtime Wraparound:
	var u uint8 = 255
	u = u + 1
	fmt.Printf("Uint8 Wraparound (255 + 1): %d\n", u)

	// Float comparison issue:
	p1, p2 := 0.1, 0.2
	fmt.Printf("0.1 + 0.2 == 0.3: %t (Actual: %.17f)\n", p1+p2 == 0.3, p1+p2)
}
```

#### Run with:
```powershell
go run .\lessons\02-language-fundamentals\lesson-04-numeric-types\main.go
```

#### Output:
```text
int8:       127 (Size: 1 byte)
int (arch): 42 (Size: 8 bytes)
int64:      42 (Size: 8 bytes)
Uint8 Wraparound (255 + 1): 0
0.1 + 0.2 == 0.3: false (Actual: 0.30000000000000004)
```

---

### G. Hands-On Exercises

Your exercise workspace has been created at:
- **Exercise Spec:** `exercises/02-language-fundamentals/lesson-04-numeric-types/exercise.md`
- **Starter File:** `exercises/02-language-fundamentals/lesson-04-numeric-types/main.go`

#### Exercise 1: Explicit Integer Conversion & Sizing
In `exercises/02-language-fundamentals/lesson-04-numeric-types/main.go`:
1. Declare `batchSize int32 = 500`.
2. Declare `totalProcessed int64 = 100_000`.
3. Compute `remaining` as `int64` by subtracting `batchSize` from `totalProcessed` using explicit conversion (`int64(batchSize)`).
4. Print `remaining` and its type (`%v (%T)`).

#### Exercise 2: Integer Overflow Wraparound
1. Declare `var counter uint8 = 255`. Increment by 1 and print it (observe wraparound to 0).
2. Declare `var maxSmallInt int16 = 32767`. Increment by 1 and print it (observe wraparound to -32768).

#### Exercise 3: Float Imprecision vs. Integer Cents
1. In floats: declare `p1, p2 := 0.1, 0.2`. Print `p1 + p2 == 0.3` (observe it evaluates to `false`).
2. In integer cents: declare `cents1 int64 = 10` ($0.10) and `cents2 int64 = 20` ($0.20). Print `cents1 + cents2 == 30` (observe it evaluates to `true`!).

#### Exercise 4: Code Reading (Mismatched Types)
Examine this snippet. Will it compile? If not, what exact compiler error occurs and on which line?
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

---

### H. Knowledge Verification
1. **Implicit Conversion:** Why does Go strictly forbid adding an `int` to an `int64` without an explicit conversion, even on a 64-bit computer where both types are 8 bytes in size?
2. **Overflow:** What is the difference between how the Go compiler handles `var x uint8 = 256` versus `var x uint8 = 255; x = x + 1`?
3. **Fintech Architecture:** Why should you avoid using `float64` for bank balances or monetary transactions? What is the standard alternative?

---

### I. Summary
- **Key Takeaways:** Go has fixed-size integers (`int8` through `int64`) and architecture-dependent `int`/`uint`. No implicit conversions ever occur. Variables wrap around silently at runtime using two's complement arithmetic. Floats have binary precision limitations; use integer cents for currency.
- **Rule of Thumb:** Default to `int` for general counters and indexing; use explicit sizes (`int64`, `uint32`) when interfacing with network protocols, binary formats, or database IDs; never use floats for money.
- **What Comes Next:** `MOD-02-LES-05`: Characters and Memory Primitives — `byte`, `rune`, `uintptr`, and string/rune conversions.

---

**Next step:** Implement the exercises in `exercises/02-language-fundamentals/lesson-04-numeric-types/main.go`, run them with `go run`, and reply with your answers to the Knowledge Verification and code-reading questions!