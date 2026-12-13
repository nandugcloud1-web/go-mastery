# Exercises: Module 3, Lesson 4 (Range Semantics and Iteration)

These exercises test your ability to iterate over integers, slices, and strings using `range`, understand value-copy semantics, and handle Unicode byte offsets.

---

## Exercise 1: Range Over Integers (Go 1.22+)

### Objective
Practice using modern integer ranging in [exercises/03-control-flow/lesson-04-range/main.go](C:/Users/HCR867/Documents/Learn/go-mastery/exercises/03-control-flow/lesson-04-range/main.go).

### Requirements
Write a function `PrintCountdown(n int)`:
- Using `for i := range n`:
  Calculate and print countdown from `n - i` down to `1`:
  `fmt.Printf("T-%d seconds\n", n - i)`
- After the loop, print `"Liftoff!"`.
- Test with `PrintCountdown(3)` (prints T-3, T-2, T-1, Liftoff!).

---

## Exercise 2: In-Place Slice Mutation vs. Copy Trap

### Objective
Demonstrate the difference between modifying a copy variable and modifying the underlying slice.

### Requirements
Write a function `ApplyDiscount(prices []int, discountPercent int)`:
1. First, attempt to update prices using `for _, p := range prices { p = p - (p * discountPercent / 100) }`.
2. Notice that `prices` remains unchanged because `p` is a temporary copy!
3. Now fix the loop by indexing the slice directly: `for i := range prices { prices[i] = ... }`.
4. Test with:
   - Initial slice: `[]int{100, 200, 500}`
   - 10% discount: `ApplyDiscount(prices, 10)`
   - Expected final slice: `[90 180 450]`.

---

## Exercise 3: String Rune & Byte Offset Inspector

### Objective
Inspect character byte offsets when ranging over multi-byte international text.

### Requirements
Write a function `InspectString(s string)`:
1. Range over `s`: `for offset, r := range s { ... }`
2. Print each character, its Unicode code point, and its starting byte offset:
   `fmt.Printf("[%d] '%c' (%U)\n", offset, r, r)`
3. Test with: `"Go 🎯"`
4. In your response or comments, explain:
   - What are the byte offsets printed for `'G'`, `'o'`, `' '`, and `'🎯'`?
   - Why is the offset for `'🎯'` at byte 3, and how many bytes does it consume?

---

## Exercise 4: Code Reading (Unused Variable Compilation Error)

Look at the following code. Will it compile? If not, what exact error occurs, and how do you fix it using `_`?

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
