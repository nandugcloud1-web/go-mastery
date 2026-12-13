# Phase 2: Data Structures, Memory and Types
## Module 5: Arrays, Slices and Collection Semantics
### Lesson 2: Slice Anatomy: The 3-Word Header and Backing Arrays

---

### A. Lesson Identification
- **Identifier:** `MOD-05-LES-02`
- **Topic:** Slice Anatomy, The 3-Word Slice Header (`Data`, `Len`, `Cap`), Backing Arrays, and Shared Memory Mutation
- **Difficulty:** Foundational
- **Prerequisites:** `MOD-05-LES-01`
- **Learning Objectives:**
  1. Understand the 24-byte slice header structure (`Data uintptr`, `Len int`, `Cap int`).
  2. Master the relationship between slices and their underlying contiguous backing arrays.
  3. Understand how `len` and `cap` arithmetic works when subslicing (`s[low:high]`).
  4. Understand why passing a slice to a function copies the header by value while sharing the backing array.
  5. Distinguish between a **nil slice** (`var s []int`) and an **empty slice** (`s := []int{}`).

---

### B. Real-World Engineering Problem

In Lesson 1, we learned that array sizes are locked into their types: `[3]int != [4]int`. This prevents building reusable collection utilities (such as sorting algorithms, HTTP body buffers, or dynamic API decoders) that operate on collections of varying sizes.

In **Java**, dynamic lists rely on `ArrayList<T>`:
- You pay for the heap-allocated array, plus an `ArrayList` object instance with its object header and fields.
- Primitive elements must be boxed into wrapper objects (`Integer`, `Double`), multiplying memory consumption and garbage collection overhead.

In **Python**, a `list` is an array of pointers to arbitrary heap objects. Slicing a list (`sub = orig[1:4]`) creates a brand-new, heap-allocated copy of the pointers (`O(N)` cost).

**Go solves this with Slices (`[]T`): lightweight, 24-byte descriptors that provide an `O(1)` zero-copy dynamic view over a contiguous backing array.**

---

### C. Why the Concept Exists in Go

1. **Zero-Copy Views:** Sub-slicing an array or slice (`sub := orig[100:200]`) does **not** copy the underlying elements. It simply returns a new 24-byte header pointing into the existing memory.
2. **Dynamic Length with Contiguous Cache Speed:** Slices provide the ergonomics of dynamic lists while retaining the maximum CPU cache prefetching performance of flat, contiguous arrays.
3. **Cheap Value Passing:** Passing a slice into any function costs only 24 bytes (three 64-bit machine words copied into CPU registers).

---

### D. Mental Model: The 3-Word Slice Header

A slice variable is **not** the array itself. It is a compact 24-byte header struct (`reflect.SliceHeader`):

```text
Slice Header (24 bytes):
+-----------------------+-----------------------+-----------------------+
| Data (pointer / *T)   | Len (int)             | Cap (int)             |
| 8 bytes               | 8 bytes               | 8 bytes               |
| Pointer to array[0]   | Current element count | Max capacity to end   |
+-----------------------+-----------------------+-----------------------+
           |
           v
Underlying Backing Array:
Index:       0         1         2         3         4         5
Memory: [  10   |    20   |    30   |    40   |    50   |    60   ]
           ^                             ^                   ^
           |                             |                   |
        Data ptr                      End of Len          End of Cap
        (Index 0)                     (Len = 3)           (Cap = 6)
```

- **`Data`**: Memory address of the first accessible element in the backing array.
- **`Len`**: The number of elements currently reachable in the slice (`len(s)`).
- **`Cap`**: The total capacity from `Data` to the end of the backing array (`cap(s)`).

---

### E. Core Concepts & Mechanics

#### 1. The 4 Ways to Create a Slice
1. **Slice Literal:**
   ```go
   s := []int{10, 20, 30} // Len = 3, Cap = 3 (allocates a hidden 3-element backing array)
   ```
2. **Built-in `make([]T, len, cap)`:**
   ```go
   s := make([]int, 3, 5) // Len = 3, Cap = 5 (elements 0, 1, 2 are 0; slots 3, 4 reserved)
   ```
   *(If `cap` is omitted, `cap == len`).*
3. **Slicing an Existing Array or Slice (`s[low:high]`):**
   ```go
   arr := [6]int{10, 20, 30, 40, 50, 60}
   sub := arr[1:4] // Contains [20, 30, 40]
   ```
   - **Length Formula:** `high - low` -> `4 - 1 = 3`.
   - **Capacity Formula:** `cap(parent) - low` -> `6 - 1 = 5`.
4. **Nil Slice vs. Empty Slice:**
   - **Nil Slice:** `var s []int` (`Data = nil`, `Len = 0`, `Cap = 0`, `s == nil`). Allocates zero memory!
   - **Empty Slice:** `s := []int{}` or `make([]int, 0)` (`Data != nil`, `Len = 0`, `Cap = 0`, `s != nil`).
   - Both behave identically for `len()`, `cap()`, and `for range`. In JSON serialization, `nil` becomes `null`, while empty becomes `[]`.

#### 2. The Shared Backing Array Mutation Trap
When you subslice (`sub := parent[1:3]`) or pass a slice into a function:
- Go copies the 24-byte **slice header** by value.
- Both slice headers' `Data` pointers point to the **same backing array**!
- Mutating an element via `sub[0] = 777` **directly mutates the parent array's element**!

However, changing the slice header itself (e.g. `s = s[:1]`) modifies only the local header's `Len`. The caller's header is unaffected.

---

### F. Minimal Runnable Example

The runnable demonstration is in `lessons/05-arrays-slices/lesson-02-slices/main.go`:

```go
package main

import "fmt"

func mutateElement(s []int) {
	s[0] = 999 // Mutates the underlying backing array!
}

func tryToShrink(s []int) {
	s = s[:1] // Mutates only local header's Len!
}

func main() {
	// 1. make([]T, len, cap)
	allocated := make([]int, 3, 6)
	fmt.Printf("make([]int, 3, 6) => len: %d, cap: %d, values: %v\n", len(allocated), cap(allocated), allocated)

	// 2. Sub-slicing arithmetic
	base := [6]int{10, 20, 30, 40, 50, 60}
	sub := base[1:4] // [20, 30, 40] -> len: 3, cap: 5
	fmt.Printf("base[1:4] => len: %d, cap: %d, values: %v\n\n", len(sub), cap(sub), sub)

	// 3. Shared Backing Array Mutation
	sub[0] = 777
	fmt.Printf("After sub[0] = 777: base[1] is now: %d\n\n", base[1]) // 777!

	// 4. Header value copying vs. Backing array sharing
	nums := []int{100, 200, 300}
	mutateElement(nums)
	fmt.Printf("After mutateElement: nums[0] = %d\n", nums[0]) // 999!

	tryToShrink(nums)
	fmt.Printf("After tryToShrink: len(nums) = %d (Caller header unchanged)\n", len(nums)) // 3!
}
```

Run command:
```bash
go run lessons/05-arrays-slices/lesson-02-slices/main.go
```

Output:
```text
=== Demo 1: Slice Creation & Length vs. Capacity ===
make([]int, 3, 6) => len: 3, cap: 6, values: [0 0 0]
baseArray[1:4]   => len: 3, cap: 5, values: [20 30 40]

=== Demo 2: Shared Backing Array Mutation Trap ===
Before mutation: baseArray = [10 20 30 40 50 60]
Before mutation: subSlice  = [20 30 40]
Mutated subSlice[0] = 777:
After mutation:  subSlice  = [777 30 40]
After mutation:  baseArray = [10 777 30 40 50 60] (Notice baseArray[1] changed!)

=== Demo 3: Slice Passing: Header Copied, Backing Array Shared ===
Before mutateElement: numbers = [100 200 300]
  [Inside mutateElement] Mutated s[0] to: 999
After mutateElement:  numbers = [999 200 300] (Index mutated!)

Before tryToShrink:   len(numbers) = 3
  [Inside tryToShrink] Local s length shrunk to: 1 (s=[999])
After tryToShrink:    len(numbers) = 3 (Caller's header UNCHANGED!)

=== Demo 4: Nil Slice vs. Empty Slice ===
nilSlice:   len=0, cap=0, isNil=true
emptySlice: len=0, cap=0, isNil=false
makeEmpty:  len=0, cap=0, isNil=false
Ranging over nil slice is completely safe (0 iterations).
```

---

### G. Internal Execution: Zero-Copy Slicing & Register Passing

1. **Sub-slicing is $O(1)$:** When you write `sub := base[1:4]`, Go calculates:
   - `sub.Data = base.Data + (1 * sizeOfElement)`
   - `sub.Len = 4 - 1 = 3`
   - `sub.Cap = cap(base) - 1 = 5`
   No elements are copied! The operation takes ~2 nanoseconds regardless of whether the slice has 10 elements or 10,000,000 elements.
2. **Register Passing:** Under the Go 1.17+ register-based ABI, passing a slice parameter `func F(s []int)` puts `Data` in register 1, `Len` in register 2, and `Cap` in register 3. Passing a slice involves zero stack and zero heap allocation.

---

### H. Practical Architecture: Buffer Slicing Pattern

```go
// Pre-allocate a 1024-byte packet buffer:
packetBuffer := make([]byte, 1024)

// Sub-slice the header (first 64 bytes) and payload (remaining bytes):
header := packetBuffer[:64]
payload := packetBuffer[64:]
```
*Why this is great engineering:* Both `header` and `payload` work directly against a single pre-allocated contiguous memory buffer with zero additional heap allocations.

---

### I. Incorrect versus Correct Implementation

#### 1. Indexing beyond `len` even if within `cap`
```go
s := make([]int, 2, 5)
s[2] = 100 // RUNTIME PANIC: runtime error: index out of range [2] with length 2

// CORRECT: Indexing must always be < len(s). To use capacity, reslice or append:
s = s[:3] // Grow len to 3
s[2] = 100
```

#### 2. Declaring empty slices when nil slices suffice
```go
// NON-IDIOMATIC: Causes an unnecessary heap zero-base allocation
var results = []string{} 

// IDIOMATIC GO: Pure zero-value, 0 bytes allocated
var results []string
```

---

### J. Java and Python Comparison

| Characteristic | Go Slice (`[]T`) | Java `ArrayList<T>` | Python `list` |
|---|---|---|---|
| **Memory Footprint** | Exactly 24 bytes (header) + flat array | 24-32 bytes object + heap array + boxed objects | 56+ bytes object + array of pointers |
| **Passing to Function**| Copies 24-byte header by value; shares backing array | Copies object reference by value; shares object | Copies object reference by value; shares object |
| **Sub-slicing Cost** | `O(1)`: creates a new 24-byte header pointing to existing array | `subList()` creates wrapper or `O(N)` copy | `O(N)`: copies elements into a brand new list! |
| **Cache Locality** | Optimal (contiguous primitive memory) | Poor (references to scattered heap objects) | Poor (references to scattered heap objects) |

---

### K. Engineering Decisions

1. **Pre-allocate Capacity:** If you know an operation will hold $N$ items, write `make([]T, 0, N)`. This avoids reallocations and garbage collection churn.
2. **Favor Nil Slices:** Default to `var s []T` for uninitialized collections.
3. **Beware Shared Backing Array Mutation:** If function `A` subslices an array and passes it to function `B`, `B` can modify `A`'s data unless an explicit copy is made.

---

### L. Hands-on Exercises

Implement your solutions in `exercises/05-arrays-slices/lesson-02-slices/main.go`. Detailed specifications are in `exercises/05-arrays-slices/lesson-02-slices/exercise.md`.

#### Exercise 1 (Beginner): Length and Capacity Arithmetic
- Given `arr := [8]int{10, 20, 30, 40, 50, 60, 70, 80}`, subslice `s := arr[2:6]`.
- Calculate and verify: elements `[30, 40, 50, 60]`, `len(s) == 4`, `cap(s) == 6`.
- Print `s`, `len(s)`, and `cap(s)` in `main()`.

#### Exercise 2 (Intermediate): Shared Backing Array Mutation Drill
- Implement `MaskMiddle(s []int)` that sets `s[1] = 0` if `len(s) >= 2`.
- In `main()`, create `base := []int{100, 200, 300, 400}` and `sub := base[1:3]`.
- Call `MaskMiddle(sub)` and verify that `base[2]` was modified to `0`.

#### Exercise 3 (Advanced): Nil Slice vs. Empty Slice Discrimination
- Implement `InspectSlice(name string, s []int)` that prints name, length, capacity, and `s == nil`.
- Inspect `var s1 []int`, `s2 := []int{}`, and `s3 := make([]int, 0, 5)`.
- Verify that only `s1` is `nil`, while all three have `len == 0`.

---

### M. Knowledge Verification

1. **What are the 3 fields that constitute a Go slice header? How much total memory does a slice header occupy on a 64-bit architecture?**
2. **Given an array `arr := [10]int{}`, if we create `s := arr[3:7]`, what is `len(s)` and what is `cap(s)`? Show the formulas used.**
3. **If function `A` passes a slice `s` to function `B`, and `B` executes `s[0] = 42`, does function `A` see this change? If `B` instead executes `s = s[:1]`, does function `A` see that change? Explain the difference.**

---

### N. Summary

- **Slice header:** 3 machine words (`Data pointer`, `Len`, `Cap`).
- **Sub-slicing:** An `O(1)` zero-copy operation pointing to a subset of the backing array.
- **Shared mutation:** Slices sharing a backing array can mutate each other's element data.
- **Nil vs. Empty:** Nil slices have `Data = nil`; both have `len = 0` and are safe to range over.
- **Next Topic:** `MOD-05-LES-03: Dynamic growth: append, capacity expansion mechanics, and reallocations`.

---

You can now:
1. Implement the exercises in `exercises/05-arrays-slices/lesson-02-slices/main.go` and answer the quiz questions, then reply **`REVIEW MY CODE`**.
2. Or use **`SKIP_NEXT`** to fast-track to `MOD-05-LES-03` (Dynamic growth & `append`).
3. Or use **`REVISIT_EXERCISE`** to return to earlier skipped exercises starting from `MOD-04-LES-01`!
4. Or use **`REVISIT_EXERCISE_ALL`** to review all pending exercises!