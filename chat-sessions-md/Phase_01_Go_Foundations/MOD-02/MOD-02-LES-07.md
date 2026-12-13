# Module 2, Lesson 7: Operators, Precedence, Bitwise Operations, and Built-In Functions

This is the **final lesson of Module 2** before our Milestone 2 Project!

---

### A. Lesson Identification
- **Module Number:** `02` (Variables, Constants and Primitive Data Types)
- **Lesson Number:** `MOD-02-LES-07`
- **Topic:** Operators, Precedence, The Increment Statement Invariant (`++`/`--`), Bitwise Bit-Clear (`&^`), and Modern Built-in Functions (`min`, `max`, `len`, `clear`)
- **Difficulty Level:** Foundational
- **Prerequisites:** `MOD-02-LES-01` through `MOD-02-LES-06`
- **Learning Objectives:**
  1. Master Go's **5-level operator precedence table** (vastly simplified compared to Java/C's 15+ levels).
  2. Understand why `++` and `--` are **statements only** (no prefix `++x`, no embedding inside expressions).
  3. Master Go's unique **Bit Clear operator (`&^`)** for managing bitmasks.
  4. Understand integer division truncation (truncates towards zero, unlike Python's floor division).
  5. Use modern built-in functions: `min()`, `max()`, `len()`, and `clear()`.

---

### B. Real-World Problem
In systems engineering, operator edge cases create subtle defects:

- **The `++` Expression Trap in Java & C:** In C and Java, `i++` and `++i` are expressions that return values. This leads to confusing code like `array[i++] = ++j;` or `x = x++;`, where order-of-evaluation is difficult to read and can trigger undefined behavior.
- **Negative Integer Division in Python vs. Systems Languages:** In Python, `-7 // 2` uses floor division and rounds down to `-4`. In systems languages (Go, C, Java), division **truncates towards zero** (`-7 / 2 == -3`). Porting pagination or financial algorithms between Python and Go without knowing this causes off-by-one errors.
- **Bitmask Management:** In network packets, access control lists (ACLs), and Unix permissions, clearing a bit in Java or C requires `flags = flags & ~mask` (bitwise AND with bitwise NOT).

Go addresses these issues with radical simplification:
- `++` and `--` are **statements**, not expressions. There is no prefix form (`++x`) and they cannot be assigned to variables.
- Go introduces the native **Bit Clear operator (`&^`)**.
- Go simplifies operator precedence down to just **5 strict levels**.

---

### C. The 5-Level Precedence Hierarchy

Go simplifies operator precedence to only 5 levels (evaluated left-to-right for operators at the same level):

| Precedence | Operators | Category |
|---|---|---|
| **5 (Highest)** | `*`, `/`, `%`, `<<`, `>>`, `&`, `&^` | Multiplicative & Bitwise Operations |
| **4** | `+`, `-`, `|`, `^` | Additive & Bitwise OR/XOR |
| **3** | `==`, `!=`, `<`, `<=`, `>`, `>=` | Comparison (yields untyped boolean) |
| **2** | `&&` | Logical AND (short-circuiting) |
| **1 (Lowest)** | `||` | Logical OR (short-circuiting) |

Because there are only 5 levels, multiplicative operators (`*`, `/`, `%`, `&`, `&^`) always take precedence over additive operators (`+`, `-`, `|`, `^`). When in doubt, parentheses `( ... )` ensure absolute clarity.

---

### D. The `++` and `--` Statement Invariant

In Go, increment and decrement are **statements**, not expressions:

```go
count := 10
count++ //  VALID: Standalone statement
count-- //  VALID: Standalone statement

// ❌ ALL OF THESE ARE COMPILE ERRORS:
// x := count++         // syntax error: unexpected ++ (cannot assign)
// fmt.Println(count++) // syntax error: unexpected ++ (cannot pass to function)
// ++count              // syntax error: unexpected ++ (no prefix form exists!)
```
**Why did Go do this?**  
To eliminate all side-effects and order-of-evaluation ambiguities in a single stroke.

---

### E. Bitwise Operators & Go's Unique Bit Clear (`&^`)

Go supports standard bitwise operations on integer types:
- `&` : Bitwise AND
- `|` : Bitwise OR
- `^` : Bitwise XOR (when between two values: `x ^ y`)
- `^` : Unary Bitwise NOT / Complement (when placed before one value: `^x`)
- `<<`: Left shift
- `>>`: Right shift

#### The Bit Clear Operator: `x &^ y` (AND NOT)
Go has a built-in operator dedicated to clearing specific bits:
- Each bit in `x` is set to `0` if the corresponding bit in `y` is `1`.
- If the bit in `y` is `0`, the bit in `x` is untouched.

```text
x (Current Permissions):    0b1011  (Read, Write, Admin)
y (Admin Bit to Revoke):    0b1000  (Admin bit is 1)
----------------------------------
x &^ y (Result):            0b0011  (Admin bit cleared to 0!)
```
In Java and Python, you had to write `x & (~y)`. Go provides `x &^ y` as a clean, first-class operator.

---

### F. Modern Built-In Functions

Go provides several built-in functions without requiring imports:

1. **`len(v)`**: Returns length of strings (in bytes), arrays, slices, maps, or channels.
2. **`min(...)` & `max(...)` (Go 1.21+)**: Takes any number of comparable values and returns the minimum or maximum:
   ```go
   smallest := min(42, 17, 99, 8) // 8
   largest  := max(42, 17, 99, 8) // 99
   ```
3. **`clear(m)` (Go 1.21+)**: Clears all entries from a map or zeroes out a slice.

---

### G. Minimal Runnable Example

We have placed this demonstration in `lessons/02-language-fundamentals/lesson-07-operators/main.go`:

```go
package main

import "fmt"

func main() {
	// 1. Statements only:
	count := 10
	count++
	fmt.Printf("Count: %d\n", count)

	// 2. Integer Division:
	fmt.Printf("7 / 2 = %d, -7 / 2 = %d\n", 7/2, -7/2)

	// 3. Bit Clear (&^):
	var perms uint8 = 0b1111 // all 4 bits set
	var remove uint8 = 0b1000 // 4th bit
	remaining := perms &^ remove
	fmt.Printf("Bit Clear: 0b%04b &^ 0b%04b = 0b%04b\n", perms, remove, remaining)

	// 4. Built-in min and max:
	fmt.Printf("min: %d, max: %d\n", min(42, 8, 99), max(42, 8, 99))
}
```

#### Run with:
```powershell
go run .\lessons\02-language-fundamentals\lesson-07-operators\main.go
```

#### Output:
```text
Count: 11
7 / 2 = 3, -7 / 2 = -3
Bit Clear: 0b1111 &^ 0b1000 = 0b0111
min: 8, max: 99
```

---

### H. Hands-On Exercises

Your exercise workspace has been created at:
- **Exercise Spec:** `exercises/02-language-fundamentals/lesson-07-operators/exercise.md`
- **Starter File:** `exercises/02-language-fundamentals/lesson-07-operators/main.go`

#### Exercise 1: Statement Invariant & Precedence
In `exercises/02-language-fundamentals/lesson-07-operators/main.go`:
1. Declare `counter := 50`.
2. Increment `counter` using `counter++` as a standalone statement.
3. Decrement `counter` using `counter--`.
4. Calculate `val := 10 + 5 * 2` and print `val`. (Does multiplication take precedence over addition?)

#### Exercise 2: Permission Flags & Bit Clear (`&^`)
1. Define bitmask constants:
   ```go
   const (
       ReadPermission  = 0b0001
       WritePermission = 0b0010
       AdminPermission = 0b0100
   )
   ```
2. Combine all three using bitwise OR (`|`): `var userPerms uint8 = ReadPermission | WritePermission | AdminPermission`.
3. Revoke `AdminPermission` using the bit-clear operator: `userPerms = userPerms &^ AdminPermission`.
4. Print the result in binary (`fmt.Printf("0b%04b\n", userPerms)`) and verify that the admin bit was cleared.
5. Check if `ReadPermission` still exists using bitwise AND (`&`): `hasRead := (userPerms & ReadPermission) != 0` and print it.

#### Exercise 3: Modern Built-Ins (`min`, `max`)
Find and print the smallest and largest numbers from: `140, 25, 890, 64` using built-in `min` and `max`.

#### Exercise 4: Code Reading (Increment Statement Bug)
Does this line compile? Why or why not?
```go
func main() {
    i := 0
    fmt.Println(i++)
}
```

---

### I. Knowledge Verification
1. **The Increment Statement:** Why does Go reject `fmt.Println(x++)` and `++x`? What problem does this solve?
2. **Bit Clear Operator:** What does `a &^ b` do in Go? How does this compare with clearing bits in Java or Python?
3. **Integer Division:** What is the result of `-9 / 2` in Go versus `-9 // 2` in Python? Why do they differ?

---

### J. Summary
- **Key Takeaways:** Precedence has only 5 levels. `++` and `--` are statements on their own line. `&^` is the native bit-clear operator. `min()` and `max()` are built-in functions. Integer division truncates towards zero.
- **Rule of Thumb:** Use parentheses whenever writing expressions with mixed operators; use `&^` when clearing permission flags.
- **What Comes Next:** **Milestone 2 Project (`MOD-02-PROJ`)**: Building a Financial Calculation and Transaction Validation Engine synthesizing all of Module 2!

---

**Next step:** Implement the exercises in `exercises/02-language-fundamentals/lesson-07-operators/main.go`, test them with `go run`, and reply with your answers to the Knowledge Verification and code-reading questions!