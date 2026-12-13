# Module 2, Lesson 7: Operators, Precedence, Bitwise Operations, and Built-In Functions

- **Identifier:** `MOD-02-LES-07`
- **Difficulty:** Foundational
- **Prerequisites:** `MOD-02-LES-01` through `MOD-02-LES-06`
- **Estimated Study Time:** 25-30 minutes

---

## 1. Real-World Engineering Problem

In systems engineering, operators are the atomic building blocks of computation. However, operator behavior across languages varies wildly, leading to subtle logic defects:

- **The `++` Operator Bug in C / Java:** In Java and C, `i++` and `++i` are expressions that return values. This allows developers to write confusing code like `array[i++] = ++j;` or `x = x++;`, where order-of-evaluation is difficult to read and can trigger undefined behavior in C.
- **Negative Integer Division in Python vs. C/Java:** In Python, `/` produces a float, and `//` uses **floor division** (rounds towards negative infinity: `-7 // 2 == -4`). In systems languages, division **truncates towards zero** (`-7 / 2 == -3`). Porting financial or pagination logic between Python and Go without understanding this difference causes off-by-one errors.
- **Bitmask Management:** In network protocols and permissions, clearing specific bit flags in C or Java requires `flags = flags & ~mask` (bitwise AND with bitwise NOT).

Go solves these issues by simplifying rules:
- `++` and `--` are **statements**, not expressions. There is no prefix form (`++x`) and they cannot be embedded inside assignments.
- Go introduces the **Bit Clear operator (`&^`)** specifically for clearing bit flags cleanly.
- Go simplifies operator precedence down to just **5 strict levels** (compared to C's 15 and Java's 14).

---

## 2. Go's Operator Precedence Hierarchy

Go simplifies operator precedence to only 5 levels (evaluated left-to-right when having equal precedence):

| Precedence | Operators | Category |
|---|---|---|
| **5 (Highest)** | `*`, `/`, `%`, `<<`, `>>`, `&`, `&^` | Multiplicative & Bitwise Operations |
| **4** | `+`, `-`, `|`, `^` | Additive & Bitwise OR/XOR |
| **3** | `==`, `!=`, `<`, `<=`, `>`, `>=` | Comparison (yields untyped boolean) |
| **2** | `&&` | Logical AND (short-circuiting) |
| **1 (Lowest)** | `||` | Logical OR (short-circuiting) |

Because there are only 5 levels, precedence in Go is predictable. However, when writing complex expressions, **parentheses `( ... )` are always recommended** for readability.

---

## 3. The `++` and `--` Statement Invariant

In Go, increment (`++`) and decrement (`--`) are **statements**, not expressions:

```go
x := 10
x++ // VALID: This is a statement on its own line.
x-- // VALID: This is a statement on its own line.

// ❌ COMPILE ERRORS:
// y := x++     // syntax error: unexpected ++ (cannot assign the result of ++)
// fmt.Println(x++) // syntax error: unexpected ++ (cannot pass ++ into a function)
// ++x          // syntax error: unexpected ++ (prefix ++ does not exist!)
```
**Why did Go do this?**  
To eliminate all undefined behavior, side-effects, and order-of-evaluation ambiguities that plague C, C++, and Java codebases.

---

## 4. Bitwise Operators & Go's Unique Bit Clear (`&^`)

Go supports standard bitwise operations on integer types:
- `&` : Bitwise AND
- `|` : Bitwise OR
- `^` : Binary XOR (when between two values: `x ^ y`)
- `^` : Unary Bitwise NOT (when placed before a single value: `^x`)
- `<<`: Left shift
- `>>`: Right shift

### The Bit Clear Operator: `&^` (AND NOT)
Go has a built-in operator dedicated to clearing bits: `x &^ y`.
- In `x &^ y`, each bit in `x` is set to `0` if the corresponding bit in `y` is `1`.
- If the bit in `y` is `0`, the bit in `x` is unchanged.

```text
x:          1 0 1 1  (Current permissions)
y:          0 0 1 0  (Permission bit to revoke)
-------------------
x &^ y:     1 0 0 1  (The second bit was cleared to 0!)
```

In Java and C, you had to write `x & (~y)`. Go gives you `x &^ y` as a first-class language primitive.

---

## 5. Built-in Functions in Go

Go includes several predeclared functions that can be called without importing any package:

### 1. `len()` and `cap()`
- `len(v)`: Returns the length of strings (in bytes), arrays, slices, maps, or channels.
- `cap(v)`: Returns the capacity of arrays or slices.

### 2. `min()` and `max()` (Modern Go 1.21+)
Built-in `min` and `max` take any number of comparable arguments and return the minimum or maximum:
```go
lowest := min(15, 3, 99, 42) // 3
highest := max(15, 3, 99, 42) // 99
```

### 3. `clear()` (Modern Go 1.21+)
Clears or zeroes out slices and maps:
- For slices: sets all elements up to `len(slice)` to their zero values.
- For maps: deletes all keys, leaving an empty map.

### 4. `panic()` and `recover()`
Used to handle unrecoverable fatal runtime conditions. (Explored in depth in Module 13).

---

## 6. Java and Python Comparison

| Feature | Go | Java | Python |
|---|---|---|---|
| **`++` / `--`** | Postfix **statements only** (`x++`); cannot be used in expressions | Both prefix (`++x`) and postfix (`x++`) are expressions | Does not exist; requires `x += 1` |
| **Integer Division** | Truncates towards zero (`-7 / 2 == -3`) | Truncates towards zero (`-7 / 2 == -3`) | Floor division (`-7 // 2 == -4`) |
| **Bit Clear Operator** | Native `&^` operator | Requires `& ~mask` | Requires `& ~mask` |
| **Bitwise NOT** | `^x` (caret symbol) | `~x` (tilde symbol) | `~x` (tilde symbol) |
| **Precedence Levels** | **5 levels** | **14 levels** | **16+ levels** |
| **`min` / `max`** | Built-in functions (`min(a, b, c)`) | `Math.min(a, b)` (takes only 2 arguments) | Built-in `min(a, b, c)` |
