# Exercises: Module 5, Lesson 5 (Slice Manipulation & the `slices` Package)

These exercises test your ability to use `copy()` correctly, recycle buffers with `clear()`, and use the standard `slices` package for sorting, deduplication, and manipulation.

Work in [exercises/05-arrays-slices/lesson-05-slice-ops/main.go](exercises/05-arrays-slices/lesson-05-slice-ops/main.go).

---

## Exercise 1: Fixing the Zero-Length `copy()` Bug (Beginner)

### Objective
Diagnose and fix a bug where `copy()` copies 0 elements because the destination slice has length 0.

### Requirements
1. Inspect the starter function `BuggyClone(src []int) []int`.
   - Notice that it creates `dst := make([]int, 0, len(src))`.
   - Observe why `copy(dst, src)` returns 0.
2. Implement `FixedClone(src []int) []int`:
   - Allocate `dst := make([]int, len(src))`.
   - Copy elements and return `dst`.
3. In `main()`:
   - Call `FixedClone([]int{10, 20, 30, 40})`.
   - Verify that all 4 elements are copied and the new slice is independent.

---

## Exercise 2: Sort and Deduplicate Pipeline (Intermediate)

### Objective
Build a clean data cleaning pipeline using `slices.Sort` and `slices.Compact`.

### Requirements
1. Implement `CleanScores(scores []int) []int`:
   - Use `slices.Sort(scores)` to sort elements in-place.
   - Use `scores = slices.Compact(scores)` to remove consecutive duplicates.
   - Return `scores`.
2. In `main()`:
   - Test with: `raw := []int{50, 20, 80, 20, 50, 90, 10, 80}`.
   - Verify the cleaned slice is: `[10 20 50 80 90]`.
   - Use `slices.Contains(cleaned, 50)` (must return `true`) and `slices.Index(cleaned, 90)` (must return `4`).

---

## Exercise 3: Buffer Recycling with `clear()` and `slices.Clip()` (Advanced)

### Objective
Recycle a buffer using `clear()` and prevent append leaks using `slices.Clip()`.

### Requirements
In `main()`:
1. Create a buffer with 4 items:
   `buf := []string{"ORDER-01", "ORDER-02", "ORDER-03", "ORDER-04"}`.
2. Clear the buffer using `clear(buf)`.
   - Verify that all 4 elements become `""` (empty string).
   - Verify that `len(buf)` and `cap(buf)` remain `4`.
3. Populate with new items: `buf[0] = "NEW-1"`, `buf[1] = "NEW-2"`.
4. Reslice to only active items: `active := buf[:2]`.
5. Clip `active` using `slices.Clip(active)`:
   - Verify that `cap(active)` is now `2` (capacity matches length).
