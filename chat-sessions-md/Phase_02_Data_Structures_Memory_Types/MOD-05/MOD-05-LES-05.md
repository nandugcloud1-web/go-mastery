# Phase 2: Data Structures, Memory and Types
## Module 5: Arrays, Slices and Collection Semantics
### Lesson 5: Slice Manipulation: `copy`, `clear`, Pre-allocation, and the Standard `slices` Package

---

### A. Lesson Identification
- **Identifier:** `MOD-05-LES-05`
- **Topic:** Built-in `copy` & `clear`, Pre-allocation Strategies, and the Modern Standard `slices` Package
- **Difficulty:** Intermediate
- **Prerequisites:** `MOD-05-LES-01` through `MOD-05-LES-04`
- **Learning Objectives:**
  1. Master the built-in `copy(dst, src)` function and avoid the zero-length destination trap.
  2. Use the built-in `clear(s)` (Go 1.21+) to reset buffers without reallocating.
  3. Master modern slice utilities from the standard `slices` package (`Equal`, `Contains`, `Index`, `Sort`, `Compact`, `Delete`, `Insert`, `Clip`).
  4. Understand pre-allocation performance patterns (pre-allocating length vs. pre-allocating capacity).

---

### B. Real-World Engineering Problem

In production software engineering, processing collections requires common operations:
- Sorting logs, transactions, and event streams.
- Deduplicating IDs, metrics, and user tags.
- Inserting or deleting elements without leaving memory leaks.
- Reusing existing buffers across high-throughput request cycles without triggering Garbage Collection (GC) pauses.

Prior to Go 1.21, Go developers had to write manual `for` loops, use cumbersome reflection tricks, or write error-prone slice deletion hacks (`s = append(s[:i], s[i+1:]...)`).

Go provides two foundational built-in functions (`copy`, `clear`) and a modern, high-performance generic standard library package: **`slices`**.

---

### C. Why the Concept Exists in Go

1. **Hardware-Accelerated Copying:** The built-in `copy` compiles down to CPU vector instructions (`runtime.memmove`), copying gigabytes of memory per second directly between buffers.
2. **Zero-Allocation Buffer Pools:** `clear` zeroes elements in-place, allowing worker pools to recycle memory without allocating new slices on every request.
3. **Generic Standard Library (`slices`):** Eliminates repetitive boilerplate loops for sorting, searching, compacting, and comparing slices across all types.

---

### D. Mental Model

Think of `copy`, `clear`, and `slices` as precision tools operating directly on the contiguous backing array:

```text
copy(dst, src):
Copies min(len(dst), len(src)) bytes via hardware vector instructions.
Does NOT grow dst!

clear(slice):
Sets every element in slice[:len] to 0 / "" / nil.
Leaves Len and Cap completely untouched.

slices.Sort & slices.Compact:
Sorts in-place (Pattern-Defeating Quicksort) and slides duplicate elements left.
```

---

### E. Core Concepts & Mechanics

#### 1. The Built-in `copy(dst, src)` & The Zero-Length Trap
The `copy` function copies elements from `src` to `dst` and returns the number of elements copied:
```go
n := copy(dst, src) // n == min(len(dst), len(src))
```

**The Fatal Mistake:**
```go
src := []int{10, 20, 30}

// BUG: len(dst) is 0! copy copies min(0, 3) = 0 elements!
dst := make([]int, 0, 3) 
n := copy(dst, src) // n is 0! dst is still empty []!

// CORRECT: dst must have length allocated:
dst := make([]int, len(src))
n := copy(dst, src) // n is 3! dst is [10, 20, 30]
```

#### 2. The Built-in `clear(s)` (Go 1.21+)
```go
buffer := []string{"auth", "read", "write"}
clear(buffer) // buffer becomes ["", "", ""]
```
- Sets each element to its zero value.
- `len(buffer)` and `cap(buffer)` remain completely unchanged.
- Allows immediate buffer recycling without allocating a new array.

#### 3. The Standard `slices` Package (Go 1.21+)
```go
import "slices"

// 1. Searching & Equality
slices.Equal(a, b)             // bool: element-by-element equality
slices.Contains(nums, 42)      // bool: presence check
slices.Index(nums, 42)         // int: first index or -1

// 2. Sorting & Deduplication
slices.Sort(nums)              // in-place PDQSort: O(N log N)
nums = slices.Compact(nums)    // removes consecutive duplicates (must be sorted!)

// 3. Modifying Elements
nums = slices.Delete(nums, 1, 3)    // deletes range [1:3]
nums = slices.Insert(nums, 1, 99)   // inserts 99 at index 1

// 4. Clamping Capacity
nums = slices.Clip(nums)       // sets cap == len (equivalent to nums[:len:len])
```

---

### F. Minimal Runnable Example

The runnable demonstration is in `lessons/05-arrays-slices/lesson-05-slice-ops/main.go`:

```go
package main

import (
	"fmt"
	"slices"
)

func main() {
	// Demo 1: copy() and the zero-length trap
	src := []int{10, 20, 30, 40, 50}
	dst := make([]int, len(src))
	copied := copy(dst, src)
	fmt.Printf("Copied %d elements into dst: %v\n", copied, dst)

	// Demo 2: clear()
	words := []string{"alpha", "beta", "gamma"}
	clear(words)
	fmt.Printf("After clear: %v (len: %d, cap: %d)\n\n", words, len(words), cap(words))

	// Demo 3: standard slices package
	numbers := []int{45, 12, 89, 12, 3, 67, 89}
	fmt.Printf("Contains 67? %t\n", slices.Contains(numbers, 67))

	slices.Sort(numbers)
	fmt.Printf("Sorted:    %v\n", numbers)

	numbers = slices.Compact(numbers)
	fmt.Printf("Compacted: %v\n", numbers)

	numbers = slices.Delete(numbers, 1, 3)
	fmt.Printf("Deleted [1:3]: %v\n", numbers)

	numbers = slices.Clip(numbers)
	fmt.Printf("Clipped: len=%d, cap=%d\n", len(numbers), cap(numbers))
}
```

Run command:
```bash
go run lessons/05-arrays-slices/lesson-05-slice-ops/main.go
```

Output:
```text
=== Demo 1: Built-in copy(dst, src) Mechanics ===
Copied 5 elements into dst: [10 20 30 40 50]
Copied into make([]int, 0, 10): 0 elements! brokenDst=[] (ALERT: length was 0!)
Copied 3 elements into smallDst (len 3): [10 20 30]

=== Demo 2: Built-in clear(s) (Go 1.21+) ===
Before clear: [apple banana cherry date] (len: 4, cap: 4)
After clear:  [   ] (len: 4, cap: 4 - elements zeroed, memory recycled!)

=== Demo 3: Modern standard 'slices' Package (Go 1.21+) ===
numbers: [45 12 89 12 3 67 89]
slices.Contains(numbers, 67): true
slices.Index(numbers, 12):    1 (first occurrence)
After slices.Sort:            [3 12 12 45 67 89 89]
After slices.Compact:         [3 12 45 67 89]
slices.Equal(a, b): true
slices.Equal(a, c): false
After slices.Delete(1, 3):    [3 67 89]
After slices.Insert(1, 99):   [3 99 67 89]
After slices.Clip: len=4, cap=4 (excess capacity stripped!)
```

---

### G. Internal Execution: Vectorized Memory Moves & PDQSort

1. **`runtime.memmove`:** `copy(dst, src)` does not execute a naive byte-by-byte loop. The Go compiler lowers `copy` to hardware AVX/SSE vector instructions that transfer 32 or 64 bytes per CPU clock cycle.
2. **PDQSort:** `slices.Sort` uses Pattern-Defeating Quicksort. It achieves $O(N \log N)$ worst-case time, but detects already-sorted or reverse-sorted patterns to run in linear $O(N)$ time.
3. **`slices.Compact`:** Operates in $O(N)$ time using a two-pointer scan. Because it only removes *consecutive* duplicates, sorting the slice first is required for complete deduplication.

---

### H. Practical Architecture: Buffer Recycling in High-Throughput Handlers

```go
// Worker thread with a reusable scratch buffer:
var scratchBuffer = make([]byte, 4096)

func ProcessRequest(req []byte) {
    // 1. Reset memory without allocating:
    clear(scratchBuffer)
    
    // 2. Copy request into scratch buffer:
    copy(scratchBuffer, req)
    
    // 3. Process data without GC pressure...
}
```

---

### I. Incorrect versus Correct Implementation

#### 1. Calling `slices.Compact` on unsorted data
```go
// BUG: Only consecutive duplicates are removed!
items := []int{10, 20, 10, 20}
items = slices.Compact(items) // Result is still [10 20 10 20]!

// CORRECT: Sort first, then compact:
slices.Sort(items)            // [10 10 20 20]
items = slices.Compact(items) // [10 20]
```

#### 2. Pre-allocating length when using `append`
```go
// BUG: Produces 10 zeroes followed by 10 items (len=20)!
data := make([]int, 10)
for i := 0; i < 10; i++ { data = append(data, i) }

// CORRECT: Length 0, capacity 10:
data := make([]int, 0, 10)
for i := 0; i < 10; i++ { data = append(data, i) }
```

---

### J. Java and Python Comparison

| Operation | Go (`slices` & built-ins) | Java | Python |
|---|---|---|---|
| **Copy** | `copy(dst, src)` | `System.arraycopy()` / `Arrays.copyOf()` | `list.copy()` / `list[:]` |
| **Clear** | `clear(s)` | `list.clear()` | `list.clear()` |
| **Sort** | `slices.Sort(s)` (in-place) | `Collections.sort(list)` | `list.sort()` |
| **Deduplicate**| `slices.Compact(s)` (on sorted) | `new LinkedHashSet<>(list)` | `list(dict.fromkeys(list))` |
| **Equality** | `slices.Equal(a, b)` | `Objects.equals(a, b)` | `a == b` |

---

### K. Engineering Decisions

1. **Always Pre-allocate Destination Length with `copy`:** `dst` must have `len >= src`.
2. **Sort Before Calling `slices.Compact`:** Consecutive deduplication requires a sorted input.
3. **Use `slices.Clip` Before Exposing Internal Slices:** Prevent callers from appending into unused internal capacity.

---

### L. Hands-on Exercises

Implement your solutions in `exercises/05-arrays-slices/lesson-05-slice-ops/main.go`. Detailed specifications are in `exercises/05-arrays-slices/lesson-05-slice-ops/exercise.md`.

#### Exercise 1 (Beginner): Fixing the Zero-Length `copy()` Bug
- Inspect `BuggyClone(src []int)` in the starter file.
- Implement `FixedClone(src []int) []int` allocating `dst := make([]int, len(src))` and copying elements.
- Test in `main()` with `[]int{10, 20, 30, 40}` and verify that all 4 elements are copied.

#### Exercise 2 (Intermediate): Sort and Deduplicate Pipeline
- Implement `CleanScores(scores []int) []int` using `slices.Sort` and `slices.Compact`.
- Test in `main()` with `raw := []int{50, 20, 80, 20, 50, 90, 10, 80}`.
- Verify output is `[10 20 50 80 90]`. Verify with `slices.Contains` and `slices.Index`.

#### Exercise 3 (Advanced): Buffer Recycling with `clear()` and `slices.Clip()`
- In `main()`, create `buf := []string{"ORDER-01", "ORDER-02", "ORDER-03", "ORDER-04"}`.
- Clear with `clear(buf)`, verify elements are `""`, but `len` and `cap` are still 4.
- Populate `buf[0]` and `buf[1]`, reslice `active := buf[:2]`, and clip capacity using `slices.Clip(active)`. Verify `cap(active) == 2`.

---

### M. Knowledge Verification

1. **If a developer executes `dst := make([]int, 0, 5)` and then `copy(dst, src)` where `src := []int{1, 2, 3}`, how many elements are copied? Why?**
2. **What does the built-in `clear(s)` function do to a slice of strings? Does it change `len(s)` or `cap(s)`?**
3. **Why must a slice be sorted before calling `slices.Compact(s)` to achieve full deduplication? What happens if you call `slices.Compact` on `[]int{1, 2, 1, 2}`?**

---

### N. Summary

- **`copy(dst, src)`:** Copies `min(len(dst), len(src))` elements. Destination must have non-zero length.
- **`clear(s)`:** Zeroes elements in-place; preserves `len` and `cap`.
- **`slices` package:** Standard library generic utilities for searching, sorting, compacting, and modifying slices.
- **`slices.Clip(s)`:** Clamps capacity to length (`s[:len:len]`).
- **Milestone Completed:** This completes **Module 5: Arrays, Slices and Collection Semantics**!

---

You can now:
1. Implement the exercises in `exercises/05-arrays-slices/lesson-05-slice-ops/main.go` and answer the quiz questions, then reply **`REVIEW MY CODE`**.
2. Or use **`SKIP_NEXT`** to advance to **Module 6: Strings, Unicode and Byte Processing** (`MOD-06-LES-01`).
3. Or use **`REVISIT_EXERCISE`** to begin resolving your skipped backlog starting from `MOD-04-LES-01`!
4. Or use **`REVISIT_EXERCISE_ALL`** to review all pending skipped exercises!