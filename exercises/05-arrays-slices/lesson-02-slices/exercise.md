# Exercises: Module 5, Lesson 2 (Slice Anatomy & Backing Arrays)

These exercises test your understanding of slice headers, length vs. capacity arithmetic, shared backing array mutations, and nil vs. empty slices.

Work in [exercises/05-arrays-slices/lesson-02-slices/main.go](exercises/05-arrays-slices/lesson-02-slices/main.go).

---

## Exercise 1: Length and Capacity Arithmetic (Beginner)

### Objective
Predict and verify the length and capacity of a subslice derived from an array.

### Requirements
1. Declare an array:
   `arr := [8]int{10, 20, 30, 40, 50, 60, 70, 80}`
2. Create a subslice `s := arr[2:6]`.
3. Before printing, calculate:
   - What elements does `s` contain?
   - What is `len(s)`? (Formula: `high - low`)
   - What is `cap(s)`? (Formula: `cap(parent) - low`)
4. In `main()`, print `s`, `len(s)`, and `cap(s)` to verify your calculation (`len=4, cap=6`).

---

## Exercise 2: Shared Backing Array Mutation Drill (Intermediate)

### Objective
Demonstrate how mutating a subslice affects the parent slice through their shared backing array.

### Requirements
1. Write `MaskMiddle(s []int)`:
   - If `len(s) >= 2`, sets `s[1] = 0`.
2. In `main()`:
   - Declare `base := []int{100, 200, 300, 400}`.
   - Subslice elements from index 1 to 3: `sub := base[1:3]` (contains `[200, 300]`).
   - Call `MaskMiddle(sub)`.
   - Print both `sub` and `base`.
   - Observe why `base[2]` was modified to `0`!

---

## Exercise 3: Nil Slice vs. Empty Slice Discrimination (Advanced)

### Objective
Differentiate between a nil slice, an empty slice literal, and an allocated zero-length slice.

### Requirements
1. Write `InspectSlice(name string, s []int)`:
   - Print: `fmt.Printf("%-10s -> len: %d, cap: %d, isNil: %t\n", name, len(s), cap(s), s == nil)`.
2. In `main()`, call `InspectSlice` on:
   - `var s1 []int` (nil slice declaration)
   - `s2 := []int{}` (empty slice literal)
   - `s3 := make([]int, 0, 5)` (zero-length slice with allocated capacity)
3. Observe why all three have `len == 0`, but only `s1` is `nil`.
