# Exercises: Module 5, Lesson 4 (Slicing Operations & Full Slice Expressions)

These exercises test your ability to use Full Slice Expressions (`s[low:high:max]`), protect parent slices from append corruption, and prevent memory retention leaks using `copy()`.

Work in [exercises/05-arrays-slices/lesson-04-slicing-full-expr/main.go](exercises/05-arrays-slices/lesson-04-slicing-full-expr/main.go).

---

## Exercise 1: Three-Index Slice Arithmetic (Beginner)

### Objective
Calculate and verify the length and capacity of a slice created with a Full Slice Expression.

### Requirements
1. Declare:
   `base := []int{10, 20, 30, 40, 50, 60, 70, 80}` (len=8, cap=8).
2. Create a subslice using the 3-index expression:
   `sub := base[2:5:6]`
3. Calculate before running:
   - What elements does `sub` contain? (Index 2 to 4)
   - What is `len(sub)`? (Formula: `high - low`)
   - What is `cap(sub)`? (Formula: `max - low`)
4. In `main()`, print `sub`, `len(sub)`, and `cap(sub)` to verify your calculations.

---

## Exercise 2: Eliminating the Aliasing Hazard (Intermediate)

### Objective
Use a Full Slice Expression to guarantee that appending to a subslice never overwrites the parent slice.

### Requirements
In `main()`:
1. Create `ledger := []int{100, 200, 300, 400, 500}`.
2. Create `window := ledger[0:2:2]` (clamping `max` equal to `high`).
3. Verify that `len(window) == 2` and `cap(window) == 2`.
4. Append `999` to `window`: `window = append(window, 999)`.
5. Print `ledger`:
   - Verify that `ledger[2]` is still `300` (untouched!).
   - Explain why `window` did not overwrite `ledger[2]`.

---

## Exercise 3: Memory Retention Leak Prevention (Advanced)

### Objective
Implement an extraction function that severs memory retention from large buffers using `copy()`.

### Requirements
1. Write `ExtractPrefix(data []byte, prefixLen int) []byte`:
   - If `prefixLen > len(data)`, clamp to `len(data)`.
   - Allocate a brand-new, right-sized slice: `compact := make([]byte, prefixLen)`.
   - Use `copy(compact, data[:prefixLen])` to copy the data into independent memory.
   - Return `compact`.
2. In `main()`:
   - Create a simulated large buffer: `largeBuf := make([]byte, 1000)`. Set `largeBuf[0] = 'H'`, `largeBuf[1] = 'I'`.
   - Call `result := ExtractPrefix(largeBuf, 2)`.
   - Print `string(result)`, `len(result)`, and `cap(result)`.
   - Confirm that `cap(result) == 2` (not 1000!), proving that the large buffer's memory is not retained by `result`.
