# Module 2, Lesson 4: Primitive Numeric Types — Signed, Unsigned, Floats, and Overflow

- **Identifier:** `MOD-02-LES-04`
- **Difficulty:** Foundational
- **Prerequisites:** `MOD-02-LES-01` through `MOD-02-LES-03`
- **Estimated Study Time:** 25-30 minutes

---

## 1. Real-World Engineering Problem

In systems and financial engineering, misunderstanding numeric types causes high-profile catastrophic failures:

- **The Integer Overflow Catastrophe:** Ariane 5 Flight 501 exploded 37 seconds after launch in 1996 because a 64-bit floating-point value was converted to a 16-bit signed integer (`int16`), causing an arithmetic overflow that crashed the navigation computer.
- **The Floating-Point Accounting Bug:** In Python or Java, writing `0.1 + 0.2 == 0.3` evaluates to `False`. If an e-commerce or fintech system uses standard IEEE 754 floats to calculate account balances, micro-rounding errors compound across millions of transactions, leading to missing money and failed reconciliation audits.
- **The Implicit Casting Trap (C/C++):** In C, passing an `int32` to a function expecting `int64` happens silently. Mixing signed and unsigned integers (`int` vs `unsigned int`) can silently convert negative numbers into massive positive numbers, bypassing security boundary checks.

Go addresses these dangers by enforcing **absolute type segregation (no implicit conversions)**, providing **fixed-size integer types**, and making **overflow rules explicit**.

---

## 2. Go's Integer Taxonomy

Go provides two categories of integers: **Fixed-size** and **Architecture-dependent**.

### 1. Fixed-Size Signed Integers
| Type | Bits | Bytes | Minimum Value | Maximum Value |
|---|---|---|---|---|
| `int8` | 8 | 1 | -128 | 127 |
| `int16` | 16 | 2 | -32,768 | 32,767 |
| `int32` | 32 | 4 | -2,147,483,648 | 2,147,483,647 |
| `int64` | 64 | 8 | -9,223,372,036,854,775,808 | 9,223,372,036,854,775,807 |

### 2. Fixed-Size Unsigned Integers (Non-negative only)
| Type | Bits | Bytes | Range | Notes |
|---|---|---|---|---|
| `uint8` | 8 | 1 | 0 to 255 | Aliased by `byte` |
| `uint16`| 16 | 2 | 0 to 65,535 | Useful for network ports |
| `uint32`| 32 | 4 | 0 to 4,294,967,295 | |
| `uint64`| 64 | 8 | 0 to 18,446,744,073,709,551,615 | |

### 3. Architecture-Dependent: `int` and `uint`
- On a 32-bit architecture (`386`, `arm`): `int` is 32 bits (4 bytes).
- On a 64-bit architecture (`amd64`, `arm64`): `int` is 64 bits (8 bytes).

### The Golden Rule: `int` and `int64` are NOT Interchangeable!
Even though `int` is 64 bits on your 64-bit Windows machine, the Go compiler treats `int` and `int64` as **two completely distinct types**:
```go
var a int = 10
var b int64 = 20

// ❌ COMPILE ERROR: invalid operation: a + b (mismatched types int and int64)
total := a + b 

//  CORRECT: Explicit conversion is mandatory!
total := int64(a) + b
```
Why does Go do this? If your code compiled without explicit conversion on a 64-bit machine, it would break immediately when compiled for a 32-bit ARM micro-controller. Go enforces cross-platform portability at compile time.

---

## 3. Integer Overflow & Underflow Behavior

How does Go handle numbers that exceed their type's capacity?

### 1. Compile-Time Overflow (Constants)
If you write a constant expression that exceeds the type bounds, the compiler **halts with a fatal error**:
```go
// ❌ COMPILE ERROR: constant 256 overflows uint8
var b uint8 = 256 
```

### 2. Runtime Overflow (Variables)
At runtime, variable arithmetic wraps around silently using standard **two's complement wraparound** (identical to Java and C):
```go
var u uint8 = 255
u = u + 1 // u wraps around to 0!

var s int8 = 127
s = s + 1 // s wraps around to -128!
```
Go does not throw a panic or crash your program on runtime integer overflow for CPU performance reasons. If you need overflow detection in safety-critical systems, you must check bounds before performing the arithmetic.

---

## 4. Floating-Point Numbers (`float32` and `float64`)

Go supports IEEE 754 standard floating-point numbers:
- `float32`: Single precision (~7 decimal digits of precision, 4 bytes).
- `float64`: Double precision (~15-17 decimal digits of precision, 8 bytes). **This is the default type for floating-point literals in Go.**

### Why Floats Fail for Money:
Computers store floating-point numbers in base 2 (binary). Just as `1/3` cannot be represented exactly in base 10 (`0.33333...`), numbers like `0.1` and `0.2` cannot be represented exactly in base 2:
```go
var a float64 = 0.1
var b float64 = 0.2
var sum float64 = a + b

fmt.Println(sum)        // Prints: 0.30000000000000004
fmt.Println(sum == 0.3) // Prints: false!
```

### The Engineering Solution for Financial Systems:
Never use `float32` or `float64` for currency. Instead:
1. Store money as an integer count of the smallest currency unit (e.g. cents, satoshis, paise). $19.99 is stored as `1999` in an `int64`.
2. Or use arbitrary-precision decimal libraries / `math/big.Rat`.

---

## 5. Java and Python Comparison

| Characteristic | Go | Java | Python |
|---|---|---|---|
| **Implicit conversions** | **NEVER** allowed; `int64(x)` required | Widening conversions allowed (`int` -> `long`) | Automatic dynamic coercion |
| **Default integer** | `int` (architecture-sized: 32 or 64 bit) | `int` (always 32-bit signed) | `int` (arbitrary precision, never overflows) |
| **Unsigned integers** | Native first-class (`uint8`, `uint16`, `uint32`, `uint64`) | None (except Java 8+ static helper methods) | None |
| **Runtime overflow** | Silent two's complement wraparound | Silent two's complement wraparound | Automatic expansion to arbitrary large integers |
