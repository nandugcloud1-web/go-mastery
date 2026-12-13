# Module 3, Lesson 4: `range` Semantics, Collections, and Modern Loop-Variable Scoping

---

### A. Lesson Identification
- **Module Number:** `03` (Control Flow)
- **Lesson Number:** `MOD-03-LES-04`
- **Topic:** `range` Semantics: Ranging over Integers (Go 1.22+), Slices, Strings (Runes vs. Bytes), Value-Copy Semantics, and Modern Per-Iteration Variable Scoping
- **Difficulty Level:** Foundational
- **Prerequisites:** `MOD-03-LES-01` through `MOD-03-LES-03`
- **Learning Objectives:**
  1. Master modern integer iteration (`for i := range n` introduced in Go 1.22).
  2. Master slice and array iteration (`for index, val := range slice`).
  3. Understand the critical **"Value is a Copy"** rule: why `val = val * 2` does not modify the slice.
  4. Understand how `range` over strings decodes UTF-8 into **32-bit runes** while yielding **byte offsets**.
  5. Use the blank identifier `_` to discard unneeded index or value variables.
  6. Understand Go 1.22's resolution of the historic loop variable closure bug.

---

### B. Real-World Problem
When iterating through collections in software applications, subtle semantics create major bugs:

- **The Value Mutation Trap:** In Python or Java, iterating over a list of objects yields references. Changing an object in the loop changes it in the collection. In Go, **`range` yields a shallow copy of the element by value**. Modifying the loop variable does NOT change the underlying slice, surprising engineers coming from other languages.
- **The String Byte-Splitting Trap:** In languages that index strings by byte, iterating through multi-byte international text slices characters across byte boundaries, corrupting data. Go's `range` over strings automatically decodes UTF-8 into 32-bit runes, but the index is the **byte offset**, which jumps by 2, 3, or 4 bytes for non-ASCII text.
- **The Historic Closure Capture Bug:** Prior to Go 1.22, Go reused a single memory variable across all loop iterations. Passing the loop variable to a closure or launching a goroutine inside a loop caused all goroutines to observe the *final* iteration's value—one of the most common concurrency bugs in Go's history. Go 1.22 permanently fixed this by giving every iteration its own distinct variable.

---

### C. Why the Concept Exists
1. **Convenience & Safety:** `range` eliminates manual index bounds checks (`i < len(slice)`) and prevents "off-by-one" index-out-of-range panics.
2. **Native Unicode Handling:** `range` over strings decodes variable-length UTF-8 characters automatically without needing manual byte decoding.
3. **Modern Simplicity:** Go 1.22 added `for i := range 5` so you don't have to write `for i := 0; i < 5; i++` when you just need a simple repeat count.

---

### D. Mental Model: `range` across Types

```text
┌─────────────────────────────────────────────────────────────┐
│                    The 'range' Keyword                      │
└──────────────────────────────┬──────────────────────────────┘
                               │
       ┌───────────────────────┼───────────────────────┐
       ▼                       ▼                       ▼
[ Over Integer (1.22+) ]   [ Over Slice / Array ]   [ Over String ]
for i := range 5 {         for idx, val := range s  for offset, r := range str
// i is 0, 1, 2, 3, 4      // idx = int             // offset = byte position
                           // val = COPY of element // r = 32-bit rune (Unicode)
```

---

### E. Syntax and Language Rules

#### 1. Range Over Integers (Go 1.22+)
```go
for i := range 3 {
    fmt.Println(i) // Prints: 0, 1, 2
}
```
Equivalent to Python's `for i in range(3):`.

#### 2. Range Over Slices / Arrays
```go
servers := []string{"web-01", "api-02"}

for idx, name := range servers {
    fmt.Printf("[%d] %s\n", idx, name)
}
```

#### 3. Discarding Components with `_`
- **Need value only:**
  ```go
  for _, name := range servers {
      fmt.Println(name)
  }
  ```
- **Need index only:**
  ```go
  for idx := range servers { // No need for _ here!
      fmt.Println(idx)
  }
  ```

#### 4. The "Value is a Copy" Rule (Critical!)
When ranging over a slice, the second variable (`v`) is a **temporary local copy** of the element:
```go
numbers := []int{10, 20, 30}

for _, v := range numbers {
    v = v * 2 // ⚠️ Modifies ONLY local copy 'v', NOT the slice!
}
fmt.Println(numbers) // [10, 20, 30] (UNCHANGED!)

// To modify the slice, index directly:
for i := range numbers {
    numbers[i] = numbers[i] * 2 // MODIFIED!
}
fmt.Println(numbers) // [20, 40, 60]
```

#### 5. Ranging Over Strings (Byte Offsets & Runes)
When you range over a string:
- The first value is the **byte offset** (not character index).
- The second value is the **rune** (`int32` Unicode code point).

```go
text := "Go 🎯"
for offset, r := range text {
    fmt.Printf("[%d] %c\n", offset, r)
}
```
**Output:**
```text
[0] G  (1 byte)
[1] o  (1 byte)
[2]    (1 byte, space)
[3] 🎯 (4 bytes! Next offset would be 7)
```
Notice the offset jumps from `3` straight past the 4 bytes consumed by `'🎯'`.

---

### F. Minimal Runnable Example

We have placed this demonstration in `lessons/03-control-flow/lesson-04-range/main.go`:

```go
package main

import "fmt"

func main() {
	// 1. Range over integer:
	for i := range 3 {
		fmt.Printf("Integer index: %d\n", i)
	}

	// 2. Slice value copy:
	nums := []int{10, 20}
	for i := range nums {
		nums[i] *= 2 // Direct indexing mutates the slice
	}
	fmt.Printf("Mutated slice: %v\n", nums)

	// 3. String range:
	for offset, r := range "Go 世界" {
		fmt.Printf("Offset %d: %c\n", offset, r)
	}
}
```

#### Run with:
```powershell
go run .\lessons\03-control-flow\lesson-04-range\main.go
```

---

### G. Java and Python Comparison

| Feature | Go | Java | Python |
|---|---|---|---|
| **Collection iteration** | `for i, v := range coll` | `for (T v : coll)` | `for i, v in enumerate(coll):` |
| **Element semantics** | `v` is a **shallow copy** | `v` is an object reference | `v` is an object reference |
| **Integer range** | `for i := range 5` (Go 1.22+) | `for (int i = 0; i < 5; i++)` | `for i in range(5):` |
| **String iteration** | Yields byte offset + 32-bit `rune` | Iterates 16-bit `char`s (broken on emojis) | Yields 1-character `str` objects |

---

### H. Hands-On Exercises

Your exercise workspace has been created at:
- **Exercise Spec:** `exercises/03-control-flow/lesson-04-range/exercise.md`
- **Starter File:** `exercises/03-control-flow/lesson-04-range/main.go`

#### Exercise 1: Range Over Integers (Go 1.22+)
In `exercises/03-control-flow/lesson-04-range/main.go`, implement `PrintCountdown(n int)`:
- Using `for i := range n`: print `T-%d seconds` (counting down from `n - i` to `1`).
- After the loop, print `"Liftoff!"`.
- Test with `PrintCountdown(3)`.

#### Exercise 2: In-Place Slice Mutation vs. Copy Trap
Implement `ApplyDiscount(prices []int, discountPercent int)`:
- Modify `prices` in place by indexing directly (`prices[i] = prices[i] - (prices[i] * discountPercent / 100)`).
- Test with initial slice `[]int{100, 200, 500}` and 10% discount -> updates slice to `[90 180 450]`.

#### Exercise 3: String Rune & Byte Offset Inspector
Implement `InspectString(s string)`:
- Range over `s`: `for offset, r := range s { ... }`
- Print `fmt.Printf("[%d] '%c' (%U)\n", offset, r, r)`
- Test with `"Go 🎯"`.
- Explain in your response: what are the byte offsets printed, and why is the offset for `'🎯'` at byte 3?

#### Exercise 4: Code Reading (Unused Variable Compilation Error)
Look at this code. Will it compile? If not, what exact compilation error occurs, and how do you fix it with `_`?
```go
package main

import "fmt"

func main() {
    fruits := []string{"apple", "banana", "cherry"}
    for idx, item := range fruits {
        fmt.Println(item)
    }
}
```

---

### I. Knowledge Verification
1. **Value Copy Rule:** If you iterate over a slice of numbers with `for _, v := range nums { v = v + 1 }`, why does `nums` remain completely unchanged after the loop?
2. **String Offsets:** When ranging over `"Hi 世"`, why does the offset for `'世'` start at byte 3, and what will the offset be for any character immediately following it?
3. **Index-Only Range:** If you only need the index when ranging over a slice, how do you write the loop header cleanly without using the blank identifier `_`?

---

### J. Summary
- **Key Takeaways:** `range` works over integers (Go 1.22+), slices, arrays, strings, maps, and channels. Slice values in range loops are copies; index directly to mutate. Strings yield byte offsets and 32-bit runes.
- **Rule of Thumb:** Use `for i := range slice` to mutate in place; use `for _, v := range slice` when reading values only.
- **What Comes Next:** `MOD-03-LES-05`: `break`, `continue`, Labels, `goto`, and Unreachable Code (the final lesson of Module 3!).

---

**Next step:** Implement the exercises in `exercises/03-control-flow/lesson-04-range/main.go`, test them with `go run`, and reply with your answers to the Knowledge Verification and code-reading questions!