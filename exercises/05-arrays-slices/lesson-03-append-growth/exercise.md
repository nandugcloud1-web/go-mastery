# Exercises: Module 5, Lesson 3 (`append`, Dynamic Growth & Reallocations)

These exercises test your understanding of `append`, capacity expansion, why reassignment is mandatory, and the detachment trap.

Work in [exercises/05-arrays-slices/lesson-03-append-growth/main.go](exercises/05-arrays-slices/lesson-03-append-growth/main.go).

---

## Exercise 1: Dynamic Append and Capacity Tracking (Beginner)

### Objective
Build a dynamic slice from scratch using `append` on a nil slice and observe capacity growth.

### Requirements
1. Implement `CollectEvenNumbers(limit int) []int`:
   - Start with a nil slice: `var results []int`.
   - Loop `i` from `1` through `limit`.
   - If `i % 2 == 0`, append `i` to `results`: `results = append(results, i)`.
   - Return `results`.
2. In `main()`:
   - Call `evens := CollectEvenNumbers(10)`.
   - Print `evens` (must be `[2 4 6 8 10]`).
   - Print `len(evens)` and `cap(evens)`.

---

## Exercise 2: Diagnose & Fix the "Forgot to Reassign" Bug (Intermediate)

### Objective
Understand why slice headers passed by value cannot be grown inside a function without returning the updated header.

### Requirements
1. Inspect the provided starter function `BuggyAdd(s []int, item int)`:
   - It executes `_ = append(s, item)` without returning.
   - Run it in `main()` and observe why `numbers` in `main()` does not change.
2. Implement `FixedAdd(s []int, item int) []int`:
   - Appends `item` and returns the resulting slice header.
3. In `main()`:
   - Reassign `numbers = FixedAdd(numbers, 99)`.
   - Verify that `numbers` now includes `99`.

---

## Exercise 3: Prove the Detachment / Aliasing Trap (Advanced)

### Objective
Write a test reproducing the silent overwrite within capacity, followed by detachment when capacity is exceeded.

### Requirements
In `main()`:
1. Create `orig := []int{1, 2, 3, 4, 5}`.
2. Subslice the first two elements: `sub := orig[:2]` (`len=2, cap=5`).
3. Append `99` to `sub`: `sub = append(sub, 99)`.
   - Print `orig` and confirm that `orig[2]` was overwritten with `99` (because `cap` was not exceeded).
4. Append 10 more elements to `sub` to exhaust capacity and force reallocation:
   `sub = append(sub, 10, 20, 30, 40, 50, 60, 70, 80, 90, 100)`
5. Mutate `sub[0] = 777`.
6. Print `orig[0]` and verify that it is still `1` (proving the connection to `orig` was severed upon reallocation).
