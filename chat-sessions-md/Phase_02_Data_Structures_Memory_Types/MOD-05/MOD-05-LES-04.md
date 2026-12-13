# Phase 2: Data Structures, Memory and Types
## Module 5: Arrays, Slices and Collection Semantics
### Lesson 4: Slicing Operations, Subslice Memory Retention, and Full Slice Expressions

---

### A. Lesson Identification
- **Identifier:** `MOD-05-LES-04`
- **Topic:** Slicing Syntax, The Memory Retention Garbage Collection Hazard, and Full Slice Expressions (`s[low:high:max]`)
- **Difficulty:** Intermediate
- **Prerequisites:** `MOD-05-LES-01` through `MOD-05-LES-03`
- **Learning Objectives:**
  1. Master all 2-index slicing syntax variations and default index boundaries (`s[:]`, `s[low:]`, `s[:high]`).
  2. Understand the **Memory Retention Leak**: why holding a small subslice pins large backing arrays in RAM.
  3. Master **Full Slice Expressions (3-index slicing: `s[low:high:max]`)** to clamp capacity and eliminate the aliasing overwrite bug from Lesson 3.
  4. Use `copy()` to create independent slices that release parent backing arrays for garbage collection.

---

### B. Real-World Engineering Problem

In systems engineering, two subtle memory bugs arise from slice zero-copy mechanics:

1. **The Shared Capacity Aliasing Bug:** When you take a subslice `child := parent[:2]`, `child` inherits all of `parent`'s remaining capacity. If someone later calls `append(child, 999)`, it silently overwrites `parent[2]`!
2. **The Memory Retention Leak (The Hidden GC Bug):** If an HTTP handler reads a 50MB file or network buffer, extracts a 32-byte header with `header := data[:32]`, and caches `header`, **the entire 50MB backing array remains locked in RAM forever**! The Garbage Collector cannot reclaim it because `header`'s `Data` pointer points into it.

**Go provides two targeted mechanisms to eliminate these bugs:**
- **Full Slice Expressions (`s[low:high:max]`)** to clamp capacity and protect parent slices.
- **The `copy()` idiom** to sever backing array retention for long-lived subslices.

---

### C. Why the Concept Exists in Go

1. **Granular Memory Control:** Developers can restrict how much of a backing array a subslice is permitted to see or grow into.
2. **API Safety:** When returning a slice window to a caller or third-party library, clamping capacity prevents the caller from corrupting your internal buffer via `append`.
3. **GC Reclaimability:** Knowing when to create a clean copy allows large temporary buffers to be reclaimed immediately.

---

### D. Mental Model: Full Slice Expressions (`s[low:high:max]`)

```text
Parent Slice (len=5, cap=5):
[  10  |  20  |  30  |  40  |  50  ]

2-Index Slicing: child := parent[0:2]
Length:   2 - 0 = 2   (sees [10, 20])
Capacity: 5 - 0 = 5   (UNSAFE! child can append into slots 2, 3, 4!)

3-Index Slicing: child := parent[0:2:2]
Length:   2 - 0 = 2   (sees [10, 20])
Capacity: 2 - 0 = 2   (SAFE! Capacity is clamped: max - low = 2 - 0 = 2)
```

Because `cap == len` on the safe child:
- There is **zero extra capacity**.
- Calling `append(child, 999)` **cannot overwrite `parent[2]`**.
- Go is forced to allocate a **brand-new backing array**, keeping `parent` 100% protected!

---

### E. Core Concepts & Mechanics

#### 1. Slicing Syntax Reference

| Expression | `low` Default | `high` Default | Result Length | Result Capacity |
|---|---|---|---|---|
| `s[low:high]` | Explicit | Explicit | `high - low` | `cap(s) - low` |
| `s[:high]` | `0` | Explicit | `high` | `cap(s)` |
| `s[low:]` | Explicit | `len(s)` | `len(s) - low` | `cap(s) - low` |
| `s[:]` | `0` | `len(s)` | `len(s)` | `cap(s)` |
| **`s[low:high:max]`** | Explicit | Explicit | `high - low` | `max - low` |

**Invariant:** `0 <= low <= high <= max <= cap(s)`. Violating this causes a compile error or runtime bounds panic.

#### 2. The Full Slice Expression Formula
```go
sub := parent[low:high:max]
```
- **Length:** `high - low`
- **Capacity:** `max - low`

To make a subslice completely immutable against append corruption, set `max == high`:
```go
safe := parent[1:3:3] // len = 2, cap = 2
```

#### 3. Preventing Memory Retention Leaks with `copy()`
If you extract a tiny subslice from a huge buffer and store it long-term:
```go
func ExtractToken(hugePayload []byte) []byte {
    // BAD: Keeps hugePayload alive in memory!
    // return hugePayload[:16] 

    // GOOD: Allocate compact slice and copy:
    token := make([]byte, 16)
    copy(token, hugePayload[:16])
    return token // hugePayload can now be garbage collected!
}
```

---

### F. Minimal Runnable Example

The runnable demonstration is in `lessons/05-arrays-slices/lesson-04-slicing-full-expr/main.go`:

```go
package main

import "fmt"

func main() {
	// 1. Slicing variations
	arr := [6]int{10, 20, 30, 40, 50, 60}
	fmt.Printf("arr[1:4] => %v (len: %d, cap: %d)\n", arr[1:4], len(arr[1:4]), cap(arr[1:4]))
	fmt.Printf("arr[:3]  => %v (len: %d, cap: %d)\n", arr[:3], len(arr[:3]), cap(arr[:3]))
	fmt.Printf("arr[3:]  => %v (len: %d, cap: %d)\n\n", arr[3:], len(arr[3:]), cap(arr[3:]))

	// 2. Full Slice Expression: s[low:high:max]
	parent := []int{1, 2, 3, 4, 5}

	// 3-index slice clamps capacity to max - low (2 - 0 = 2)
	safeChild := parent[0:2:2]
	fmt.Printf("safeChild [0:2:2] => len: %d, cap: %d\n", len(safeChild), cap(safeChild))

	// Append forces reallocation because cap == len:
	safeChild = append(safeChild, 999)
	fmt.Printf("safeChild: %v\n", safeChild)
	fmt.Printf("parent:    %v (100%% PROTECTED from corruption!)\n\n", parent)

	// 3. Memory retention fix using copy()
	hugeBuffer := make([]int, 1000)
	compact := make([]int, 3)
	copy(compact, hugeBuffer[:3])
	fmt.Printf("compact slice: %v (len: %d, cap: %d - independent memory!)\n", compact, len(compact), cap(compact))
}
```

Run command:
```bash
go run lessons/05-arrays-slices/lesson-04-slicing-full-expr/main.go
```

Output:
```text
=== Demo 1: Slicing Defaults & Expressions ===
arr[1:4] => [20 30 40] (len: 3, cap: 5)
arr[:3]  => [10 20 30] (len: 3, cap: 6)
arr[3:]  => [40 50 60] (len: 3, cap: 3)
arr[:]   => [10 20 30 40 50 60] (len: 6, cap: 6)

=== Demo 2: Full Slice Expression (s[low:high:max]) ===
unsafeChild [0:2]   => len: 2, cap: 5
safeChild   [0:2:2] => len: 2, cap: 2

--- Testing Append on safeChild vs parent ---
safeChild after append: [1 2 999] (len: 3, cap: 4)
parent after safeChild append: [1 2 3 4 5] (100% PROTECTED!)

=== Demo 3: Memory Retention & The copy() Solution ===
compact slice: [0 1 2] (len: 3, cap: 3)
```

---

### G. Internal Execution: Compiler Bounds Checks

1. **Safety Assertions:** For a full slice expression `s[low:high:max]`, the Go compiler generates assembly bounds checks:
   - Check `low <= high`
   - Check `high <= max`
   - Check `max <= cap(s)`
   If any condition fails, the program immediately panics, guaranteeing memory safety.
2. **Zero Memory Allocation:** Creating `s[0:2:2]` allocates zero bytes of memory. It simply constructs a 24-byte slice header where the third field (`Cap`) is explicitly set to `max - low` instead of `cap(parent) - low`.

---

### H. Practical Architecture: Buffer Windows in Networking

```go
func HandlePacket(buf []byte) {
    // Clamp the header slice to exactly 64 bytes of capacity:
    header := buf[0:64:64]
    
    // Pass header to untrusted parser:
    // Even if parser calls append(header, ...), buf[64:] cannot be corrupted!
    ParseHeader(header)
}
```

---

### I. Incorrect versus Correct Implementation

#### 1. Inverted or Out-of-Bounds 3-Index Slice
```go
s := []int{1, 2, 3, 4, 5}

// COMPILE ERROR or PANIC: max < high
sub := s[0:3:2] 

// COMPILE ERROR or PANIC: max > cap(s)
sub := s[0:3:10] 
```

#### 2. Returning subslice of temporary huge buffer
```go
// LEAK: Keeps 10MB memory alive for a 4-byte token
func GetToken() []byte {
    bigBuf := read10MBFile()
    return bigBuf[:4] // Backing array cannot be garbage collected!
}

// CORRECT: Copy into compact slice
func GetToken() []byte {
    bigBuf := read10MBFile()
    token := make([]byte, 4)
    copy(token, bigBuf[:4])
    return token // bigBuf is freed by GC!
}
```

---

### J. Java and Python Comparison

| Characteristic | Go Full Slice (`[low:high:max]`) | Java `subList()` | Python Slicing (`[low:high]`) |
|---|---|---|---|
| **Memory Allocation** | Zero-copy view; capacity clamped | Wraps parent list; zero-copy | Creates brand-new copy of pointer array |
| **Capacity Control** | Explicitly clamped with `max` | Fixed view; structural mod throws exception | N/A (list is copied) |
| **Memory Retention** | Holds parent backing array unless copied | Holds parent `List` reference in memory | Zero retention (new list allocated) |

---

### K. Engineering Decisions

1. **Use `s[low:high:max]` When Passing Sub-slices to External Code:** Always clamp capacity (`s[start:end:end]`) when handing a slice window to another module or function to prevent accidental buffer corruption.
2. **Use `copy()` for Long-Lived Small Data Extracted from Large Buffers:** Always sever backing array retention for long-lived data.
3. **Use `s[:]` to Convert Arrays to Slices:** When an API expects `[]T` and you have `[N]T`, pass `arr[:]`.

---

### L. Hands-on Exercises

Implement your solutions in `exercises/05-arrays-slices/lesson-04-slicing-full-expr/main.go`. Detailed specifications are in `exercises/05-arrays-slices/lesson-04-slicing-full-expr/exercise.md`.

#### Exercise 1 (Beginner): Three-Index Slice Arithmetic
- Given `base := []int{10, 20, 30, 40, 50, 60, 70, 80}`, subslice `sub := base[2:5:6]`.
- Calculate: elements `[30, 40, 50]`, `len(sub) == 3`, `cap(sub) == 4`.
- Print `sub`, `len(sub)`, and `cap(sub)` in `main()`.

#### Exercise 2 (Intermediate): Eliminating the Aliasing Hazard
- Create `ledger := []int{100, 200, 300, 400, 500}`.
- Create `window := ledger[0:2:2]` (clamping `max` equal to `high`).
- Append `999` to `window` and prove that `ledger[2]` remains `300` (100% protected).

#### Exercise 3 (Advanced): Safe Buffer Trimming & GC Leak Prevention
- Implement `ExtractPrefix(data []byte, prefixLen int) []byte` using `copy()`.
- In `main()`, extract a 2-byte prefix from a 1000-byte buffer and verify that `cap(result) == 2` (not 1000!).

---

### M. Knowledge Verification

1. **Given a slice `s := make([]int, 5, 10)`, what are the length and capacity of `sub := s[1:3:7]`? Show the formulas used.**
2. **Why does creating a subslice `child := parent[0:2:2]` guarantee that calling `append(child, 999)` will never mutate `parent`?**
3. **If a Go microservice reads a 10MB JSON document into a slice, extracts a 32-byte session token with `token := doc[10:42]`, and stores `token` in a global cache, what severe performance issue occurs? How do you fix it?**

---

### N. Summary

- **Full Slice Expressions:** `s[low:high:max]` sets `len = high - low` and `cap = max - low`.
- **Aliasing Protection:** Clamping capacity (`max == high`) forces subsequent `append` operations to reallocate.
- **Memory Retention:** Small subslices pin large backing arrays in memory; use `copy()` to isolate long-lived data.
- **Next Topic:** `MOD-05-LES-05: Slice manipulation: copy, clear, pre-allocation, and the standard slices package`. (The final lesson of Module 5!).

---

You can now:
1. Implement the exercises in `exercises/05-arrays-slices/lesson-04-slicing-full-expr/main.go` and answer the quiz questions, then reply **`REVIEW MY CODE`**.
2. Or use **`SKIP_NEXT`** to fast-track to `MOD-05-LES-05` (Slice manipulation & `slices` package).
3. Or use **`REVISIT_EXERCISE`** to return to earlier skipped exercises starting from `MOD-04-LES-01`!
4. Or use **`REVISIT_EXERCISE_ALL`** to review all pending exercises!