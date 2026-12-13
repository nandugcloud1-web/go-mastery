# Phase 1: Go Foundations
## Module 4: Functions and Functional Concepts
### Lesson 4: Variadic Functions and Slice Conversion

---

### A. Lesson Identification
- **Identifier:** `MOD-04-LES-04`
- **Topic:** Variadic Functions (`...T`), Slice Unpacking (`slice...`), and Zero-Argument Handling
- **Difficulty:** Foundational
- **Prerequisites:** `MOD-04-LES-01` through `MOD-04-LES-03`
- **Learning Objectives:**
  1. Master the variadic parameter syntax: `func F(nums ...int)`.
  2. Enforce the language invariant: only the final parameter can be variadic.
  3. Understand how variadic arguments are represented as a slice (`[]T`) inside the function body.
  4. Master the three calling conventions: individual arguments, zero arguments, and slice unpacking (`slice...`).
  5. Understand the memory mechanics and allocation differences between passing individual values vs. passing an existing slice.

---

### B. Real-World Engineering Problem

Many essential functions in systems programming operate naturally on an arbitrary number of inputs:
- Formatted logging and I/O: `fmt.Println("User", id, "status", status)`
- SQL query parameter binding: `db.Exec("INSERT INTO logs VALUES (?, ?, ?)", a, b, c)`
- Data aggregation: computing the sum, average, or minimum across an arbitrary sequence of numbers
- Router middleware chains and options lists

Without variadic syntax, callers would be forced to manually construct slice literals at every single call site:
```go
// Cumbersome, noisy call site:
total := Sum([]int{10, 20, 30, 40})

// Clean, ergonomic variadic call site:
total := Sum(10, 20, 30, 40)
```

Go provides native support for variadic parameters using the ellipsis operator (`...T`).

---

### C. Why the Concept Exists in Go

1. **Ergonomic Call Sites:** Allows APIs to accept any number of arguments cleanly without forcing callers to allocate wrapper slices.
2. **Flexible Duality:** A single variadic function accepts individual values (`Sum(1, 2, 3)`) **OR** can directly receive an existing slice via `Sum(mySlice...)`. You don't need two separate functions.
3. **Compile-Time Type Safety:** Unlike C varargs (`printf(...)` which relies on unsafe macros and runtime format string parsing), Go variadics are statically and homogeneously type-checked at compile time.

---

### D. Mental Model

Think of a variadic parameter `...T` as an automatic bridge between individual arguments and a slice:

```text
At the call site:
Sum(10, 20, 30)

Behind the scenes:
Go allocates [10, 20, 30] and constructs a slice header:
+----------+---------+----------+
| Data ptr | Len = 3 | Cap = 3  |
+----------+---------+----------+
        |
        v
Inside the function:
func Sum(nums ...int)
// 'nums' behaves exactly like 'nums []int'
```

---

### E. Core Concepts & Mechanics

#### 1. Syntax & The Final Parameter Invariant
The ellipsis prefix `...T` specifies that zero or more arguments of type `T` can be supplied.
**Invariant:** Only the final parameter in a function signature may be variadic.
```go
// COMPILE ERROR: can only use ... with final parameter in list
func Bad(nums ...int, name string)

// VALID: Fixed positional parameter followed by variadic tail
func CalculateCart(discountPct int, items ...int) (subtotal, total int)
```

#### 2. Inside the Function Body
Inside the function, the variadic parameter is treated as a standard slice of that type (`[]T`):
```go
func Sum(nums ...int) int {
    total := 0
    // Range over nums just like any slice:
    for _, n := range nums {
        total += n
    }
    return total
}
```

#### 3. Calling with Zero Arguments
Calling a variadic function with zero arguments is 100% legal:
```go
s := Sum() // Inside Sum, 'nums' is nil with len(nums) == 0. Returns 0.
```
*Defensive Rule:* If an operation requires at least one element (e.g. finding a minimum), check `len(nums) == 0` or enforce it at the signature level (see Section H).

#### 4. Exploding an Existing Slice with Postfix Ellipsis (`...`)
If you already hold a slice `[]int`, pass it to the variadic function by adding `...` after the slice identifier:
```go
ledger := []int{100, 200, 300}

// COMPILE ERROR: cannot use ledger ([]int) as int in argument to Sum
// Sum(ledger)

// VALID: Unpack with 'ledger...'
total := Sum(ledger...)
```

---

### F. Minimal Runnable Example

The runnable demonstration is in `lessons/04-functions/lesson-04-variadic/main.go`:

```go
package main

import "fmt"

func sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

func calculateCart(discountPct int, itemsCents ...int) (subtotal, discount, total int) {
	for _, price := range itemsCents {
		subtotal += price
	}
	discount = (subtotal * discountPct) / 100
	total = subtotal - discount
	return subtotal, discount, total
}

func main() {
	// Demo 1: Individual arguments
	s1 := sum(10, 20, 30, 40)
	fmt.Printf("sum(10, 20, 30, 40) = %d\n", s1)

	// Demo 2: Zero arguments
	fmt.Printf("sum() zero args = %d\n", sum())

	// Demo 3: Exploding an existing slice with '...'
	ledger := []int{150, 300, 450, 600}
	fmt.Printf("sum(ledger...) = %d\n", sum(ledger...))

	// Demo 4: Fixed param + variadic tail
	sub, disc, tot := calculateCart(10, 1200, 3500, 800)
	fmt.Printf("Subtotal: $%d.%02d, Total: $%d.%02d\n", sub/100, sub%100, tot/100, tot%100)
}
```

Run command:
```bash
go run lessons/04-functions/lesson-04-variadic/main.go
```

Output:
```text
=== Demo 1: Calling with Individual Arguments ===
sum(10, 20, 30, 40) = 100

=== Demo 2: Calling with Zero Arguments ===
sum() with zero arguments = 0 (safe, no panic)

=== Demo 3: Exploding an Existing Slice with Ellipsis (...) ===
sum(ledger...) = 1500

=== Demo 4: Fixed Parameter + Variadic Items ===
Subtotal: $55.00
Discount: -$5.50
Total:    $49.50
```

---

### G. Internal Execution & Memory Mechanics

1. **When passing individual values (`sum(1, 2, 3)`):**
   - The compiler allocates a temporary backing array on the stack (or heap if it escapes).
   - It populates the array with `[1, 2, 3]`.
   - It creates a slice header pointing to this array and passes the slice header into the function.
2. **When passing an existing slice (`sum(ledger...)`):**
   - **Zero allocation:** The compiler does **not** create a new array.
   - It simply copies the existing 24-byte slice header (`Data pointer`, `Len`, `Cap`) by value.
3. **Mutation Warning:** When you pass `ledger...`, the function's parameter points to the caller's same underlying backing array. If the function mutates an element (`nums[0] = 999`), the caller's slice will see that change!

---

### H. Practical Implementation: The "At-Least-One" Signature Pattern

What if your business logic requires at least one argument (e.g. finding the maximum of a group)?

```go
// ANTI-PATTERN: Runtime panic or check if empty
func BadMax(nums ...int) int {
    if len(nums) == 0 {
        panic("no numbers provided") // Runtime error!
    }
    ...
}

// IDIOMATIC GO: Enforce at least 1 argument at compile time!
func MaxAtLeastOne(first int, rest ...int) int {
    currentMax := first
    for _, v := range rest {
        if v > currentMax {
            currentMax = v
        }
    }
    return currentMax
}
```
*Why this is superior:* `MaxAtLeastOne()` cannot be called with zero arguments—the compiler rejects it before the code can even build!

---

### I. Incorrect versus Correct Implementation

#### 1. Ellipsis placement in signature
```go
// INCORRECT:
func Log(messages []string...) // Syntax error

// CORRECT:
func Log(messages ...string)
```

#### 2. Variadic parameter not at the end
```go
// INCORRECT: Compile error
func Process(items ...int, tag string)

// CORRECT:
func Process(tag string, items ...int)
```

#### 3. Forgetting `...` when passing a slice
```go
// INCORRECT: Type mismatch (cannot use []int as int)
items := []int{1, 2, 3}
sum(items) 

// CORRECT: Unpack with postfix ellipsis
sum(items...)
```

---

### J. Java and Python Comparison

| Characteristic | Go | Java | Python |
|---|---|---|---|
| **Syntax** | `func F(nums ...int)` | `void f(int... nums)` | `def f(*args):` |
| **Internal Data Type** | Slice (`[]T`) | Array (`int[]`) | Tuple (`tuple`) |
| **Passing Existing Collection** | Postfix ellipsis: `F(slice...)` | Java passes array directly | Prefix asterisk: `f(*my_list)` |
| **Type Safety** | Strictly homogeneous (`...T`) | Homogeneous (`int...`) or `Object...` | Dynamically typed |
| **Position in Signature** | Strictly final parameter | Strictly final parameter | Final positional; can have keyword args |

---

### K. Engineering Decisions & Guidelines

1. **Check for Empty Input:** Unless a function is naturally an accumulator like `Sum` (where 0 items = 0), always guard against `len(items) == 0`.
2. **Use "At-Least-One" for Aggregations:** When finding a minimum, maximum, or leading element, declare `func F(first T, rest ...T)` to let the Go compiler prevent empty invocations at build time.
3. **Be Aware of Backing Array Sharing:** When using `F(slice...)`, remember that mutating elements via indices affects the caller's slice.

---

### L. Hands-on Exercises

Implement your solutions in `exercises/04-functions/lesson-04-variadic/main.go`. Detailed specifications are in `exercises/04-functions/lesson-04-variadic/exercise.md`.

#### Exercise 1 (Beginner): Safe Average Calculator
Implement `Average(nums ...int) (int, bool)`:
- If `len(nums) == 0`, return `0, false`.
- Otherwise compute `sum / len(nums)` and return `avg, true`.
- In `main()`, test calling with individual ints `Average(10, 20, 30, 40)`, calling with 0 args `Average()`, and calling with an exploded slice `Average(scores...)`.

#### Exercise 2 (Intermediate): Discounted Order Total
Implement `CalculateOrder(discountPct int, pricesCents ...int) (subtotal, discount, total int)`:
- First parameter is fixed discount percentage; second parameter is variadic prices.
- Calculate subtotal, discount, and total.
- Test in `main()` with discount `15%` and 3 prices (`2500, 4000, 1500`).

#### Exercise 3 (Advanced): The "At-Least-One" Compile-Time Pattern
Implement `MaxAtLeastOne(first int, rest ...int) int`:
- Initialize `currentMax := first`.
- Loop through `rest` and update with `max(currentMax, v)`.
- Test in `main()` with a single value `MaxAtLeastOne(42)` and multiple values `MaxAtLeastOne(10, 55, 32, 99, 4)`.

---

### M. Knowledge Verification

1. **Why does the Go compiler prohibit placing a variadic parameter anywhere except as the final parameter in a function signature?**
2. **When calling `Sum(mySlice...)` with an existing slice versus calling `Sum(1, 2, 3)` with individual numbers, what is the difference in memory allocation performed by the compiler?**
3. **If a function signature is `func Min(first int, rest ...int) int`, what happens if a developer attempts to call `Min()` with zero arguments? Does it panic at runtime or fail at compile time?**

---

### N. Summary

- **Syntax:** `func F(prefix string, items ...T)`
- **Inside Body:** Treated as slice `[]T`.
- **Calling:** Accepts 0 args, N args, or an unpacked slice `slice...`.
- **Compile-Time Guarantees:** Use `(first T, rest ...T)` when at least one element is required.

---

You can now:
1. Implement the exercises in `exercises/04-functions/lesson-04-variadic/main.go` and answer the quiz questions, then reply **`REVIEW MY CODE`**.
2. Or use **`SKIP_NEXT`** to fast-track to `MOD-04-LES-05` (First-class functions & closures).
3. Or use **`REVISIT_EXERCISE`** to return to earlier skipped exercises (`MOD-04-LES-01`, `LES-02`, or `LES-03`)!