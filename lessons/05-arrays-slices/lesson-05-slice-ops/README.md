# Module 5, Lesson 5: Slice Manipulation: `copy`, `clear`, Pre-allocation, and the Standard `slices` Package

- **Identifier:** `MOD-05-LES-05`
- **Difficulty:** Intermediate
- **Prerequisites:** `MOD-05-LES-01` through `MOD-05-LES-04`
- **Estimated Study Time:** 30-35 minutes

---

## 1. Real-World Engineering Problem

In production software engineering, processing collections requires common operations:
- Sorting logs, transactions, and event streams.
- Deduplicating IDs and tags.
- Inserting or deleting elements without leaving memory leaks.
- Reusing existing buffers across high-throughput request cycles without reallocating.

Prior to Go 1.21, Go developers had to write manual `for` loops, use cumbersome reflection tricks, or write error-prone slice deletion hacks (`s = append(s[:i], s[i+1:]...)`).

Go provides two foundational built-in functions (`copy`, `clear`) and a modern, high-performance generic standard library package: **`slices`**.

---

## 2. Built-in `copy(dst, src)` Mechanics

The built-in `copy` function copies elements from `src` to `dst` using raw hardware assembly (`runtime.memmove`):

```go
n := copy(dst, src)
```

### The Cardinal Rule of `copy`:
`copy` copies exactly **`min(len(dst), len(src))`** elements.
It **never grows `dst`**!

```go
src := []int{1, 2, 3}

// FATAL MISTAKE: len(dst) is 0!
dst := make([]int, 0, 3) 
n := copy(dst, src) // n == 0! NOTHING is copied!

// CORRECT: dst must have length >= items to copy:
dst := make([]int, len(src))
n := copy(dst, src) // n == 3!
```

---

## 3. Built-in `clear(s)` (Go 1.21+)

When recycling memory in worker pools or network buffers, you often want to reset elements to their zero values without reallocating:

```go
clear(buffer)
```
- Sets every element in `s[:len(s)]` to its zero value (`0`, `""`, `nil`, `false`).
- Leaves `len(s)` and `cap(s)` **completely unchanged**.
- Avoids garbage collection allocations when recycling slices.

---

## 4. The Standard `slices` Package (Go 1.21+)

The `slices` package provides generic, zero-allocation utilities that operate directly on any slice:

### 1. Searching & Equality
```go
// Check equality element-by-element:
slices.Equal(a, b) // returns bool

// Check presence:
slices.Contains(items, target) // returns bool

// Find first index (or -1 if not found):
idx := slices.Index(items, target)
```

### 2. High-Performance Sorting & Deduplication
```go
// In-place sort using Pattern-Defeating Quicksort (O(N log N)):
slices.Sort(items) 

// Remove consecutive duplicates (requires items to be sorted first!):
items = slices.Compact(items)
```

### 3. Insertion & Deletion
```go
// Delete elements in range [i:j]:
items = slices.Delete(items, 1, 3)

// Insert elements at index i:
items = slices.Insert(items, 1, 99, 100)
```

### 4. Clipping Capacity
```go
// Clamps capacity to length: cap becomes equal to len (equivalent to s[:len:len])
items = slices.Clip(items)
```

---

## 5. Pre-allocation Patterns: Length vs. Capacity

### Pattern A: Filling via Index Assignment
```go
// When you will overwrite by index:
results := make([]int, count)
for i := 0; i < count; i++ {
    results[i] = compute(i)
}
```

### Pattern B: Filling via `append`
```go
// When you will dynamically append:
results := make([]int, 0, count) // len=0, cap=count
for i := 0; i < count; i++ {
    results = append(results, compute(i))
}
```
*Mistake to avoid:* Writing `results := make([]int, count)` followed by `results = append(results, val)` produces `count` zeroes followed by the appended items!

---

## 6. Java and Python Comparison

| Operation | Go (`slices` & built-ins) | Java | Python |
|---|---|---|---|
| **Copy** | `copy(dst, src)` | `System.arraycopy()` / `Arrays.copyOf()` | `list.copy()` / `list[:]` |
| **Clear** | `clear(s)` | `list.clear()` (resets size to 0) | `list.clear()` |
| **Sort** | `slices.Sort(s)` | `Collections.sort(list)` | `list.sort()` |
| **Contains** | `slices.Contains(s, x)` | `list.contains(x)` | `x in list` |
| **Deduplicate**| `slices.Compact(s)` (on sorted) | `new LinkedHashSet<>(list)` | `list(dict.fromkeys(list))` |
| **Equality** | `slices.Equal(a, b)` | `Objects.equals(a, b)` | `a == b` |

---

## 7. Engineering Decisions & Best Practices

1. **Always Check Destination Length with `copy`:** Ensure `len(dst)` is allocated to the required size, not just `cap(dst)`.
2. **Use `slices.Sort` + `slices.Compact` for Fast In-Place Deduplication:** Avoid allocating temporary maps or hash sets when you can sort and compact in contiguous memory.
3. **Use `slices.Clip` on Exported Buffers:** Before returning internal buffers, clip excess capacity so callers cannot append into reserved buffer slots.
