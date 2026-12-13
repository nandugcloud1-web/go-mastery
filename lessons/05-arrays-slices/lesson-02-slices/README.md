# Module 5, Lesson 2: Slice Anatomy: The 3-Word Header and Backing Arrays

- **Identifier:** `MOD-05-LES-02`
- **Difficulty:** Foundational
- **Prerequisites:** `MOD-05-LES-01`
- **Estimated Study Time:** 25-30 minutes

---

## 1. Real-World Engineering Problem

In Lesson 1, we learned that an array's length is part of its type: `[3]int != [4]int`. This makes writing generic functions (like sorting, filtering, or handling dynamic API payloads) with raw arrays impossible.

In languages like **Java**, dynamic arrays rely on `ArrayList<T>`:
- `ArrayList` wraps an underlying array on the heap.
- In addition to the heap-allocated array, you pay for the `ArrayList` object instance itself, its size/modCount fields, and object references.
- Primitives must be boxed (`Integer`, `Double`), multiplying memory consumption and garbage collection pressure.

In **Python**, a `list` is a dynamic array of pointers to arbitrary Python objects on the heap.

**Go solves this with Slices (`[]T`): lightweight, 24-byte descriptors that provide a dynamic view over a contiguous backing array with zero boxing and zero wrapper object overhead.**

---

## 2. Slice Anatomy: The 3-Word Slice Header

In 64-bit Go, a slice variable is **not** an array and does **not** store element data directly.
A slice is a compact **24-byte struct** called a **slice header** (`reflect.SliceHeader`):

```text
+-----------------------+-----------------------+-----------------------+
| Data (uintptr / *T)   | Len (int)             | Cap (int)             |
| 8 bytes               | 8 bytes               | 8 bytes               |
| Pointer to array[0]   | Current element count | Max capacity to end   |
+-----------------------+-----------------------+-----------------------+
           |
           v
Backing Array in Memory:
[  elem 0  |  elem 1  |  elem 2  |  elem 3  |  elem 4  |  elem 5  ]
```

1. **`Data`**: Pointer to the first element of the backing array accessible through this slice.
2. **`Len`**: The number of elements currently reachable in the slice (`len(s)`). Reading beyond `len-1` causes an index out of range panic.
3. **`Cap`**: The capacity of the slice (`cap(s)`)—the total number of elements from the slice's starting element to the very end of the underlying backing array.

---

## 3. The 4 Ways to Create a Slice

### 1. Slice Literal
```go
s := []int{10, 20, 30} // Len = 3, Cap = 3
```
The compiler allocates a hidden 3-element backing array and returns a slice header pointing to it.

### 2. Built-in `make([]T, len, cap)`
```go
s := make([]int, 3, 5) // Len = 3, Cap = 5
```
Allocates an underlying array of 5 integers. Sets `len = 3` and zero-initializes elements 0, 1, 2. Leaves elements 3 and 4 available for future growth.
*(If `cap` is omitted, `cap == len`).*

### 3. Slicing an Existing Array or Slice
```go
arr := [5]int{10, 20, 30, 40, 50}
sub := arr[1:4] // [20, 30, 40]
```
- **Formula for Length:** `high - low` -> `4 - 1 = 3`.
- **Formula for Capacity:** `cap(parent) - low` -> `5 - 1 = 4`.

### 4. Nil Slice vs. Empty Slice
```go
// Nil slice: Data = nil, Len = 0, Cap = 0
var nilSlice []int 

// Empty slice: Data points to zerobase (non-nil), Len = 0, Cap = 0
emptySlice := []int{}
makeEmpty := make([]int, 0)
```
- Both have `len == 0` and `cap == 0`.
- Ranging over either is completely safe (0 iterations).
- **Difference:** `nilSlice == nil` is `true`; `emptySlice == nil` is `false`. In JSON encoding, a `nil` slice encodes as `null`, while an empty slice encodes as `[]`.

---

## 4. The Shared Backing Array Mutation Trap

When you subslice (`sub := parent[1:3]`) or pass a slice into a function:
1. Go copies the **slice header** by value (all 24 bytes).
2. Both slice headers now point to the **exact same backing array** in memory!

```go
func Mutate(s []int) {
    s[0] = 999 // Modifies the underlying backing array!
}

func main() {
    orig := []int{10, 20, 30}
    Mutate(orig)
    fmt.Println(orig) // Prints: [999, 20, 30] !
}
```

### Why is this happening if Go is pass-by-value?
Because Go copied the *slice header* by value! The `Data` pointer inside the copy still pointed to the same backing array memory. Mutating elements through the pointer updates the shared memory.

However, mutating the slice header itself (e.g. `s = s[:1]`) modifies only the local header's `Len`. The caller's `Len` remains unchanged!

---

## 5. Java and Python Comparison

| Characteristic | Go Slice (`[]T`) | Java `ArrayList<T>` | Python `list` |
|---|---|---|---|
| **Memory Footprint** | Exactly 24 bytes (header) + flat array | 24-32 bytes object + heap array + boxed objects | 56+ bytes object + array of pointers |
| **Passing to Function**| Copies 24-byte header by value; shares backing array | Copies object reference by value; shares object | Copies object reference by value; shares object |
| **Sub-slicing Cost** | `O(1)`: creates a new 24-byte header pointing to existing array | `subList()` creates wrapper or `O(N)` copy | `O(N)`: copies elements into a brand new list! |
| **Cache Locality** | Optimal (contiguous primitive memory) | Poor (references to scattered heap objects) | Poor (references to scattered heap objects) |

---

## 6. Engineering Decisions & Best Practices

1. **Pre-allocate Capacity with `make`:** When you know in advance how many elements a slice will hold, always write `make([]T, 0, expectedCount)`. This eliminates reallocations.
2. **Prefer Nil Slices for Uninitialized State:** Use `var items []string` rather than `items := []string{}`. A nil slice allocates zero bytes on the heap until needed.
3. **Be Mindful of Shared Mutations:** When subslicing data you don't own, remember that updating `sub[i]` mutates the source array. If isolation is needed, copy the elements (covered in Lesson 5).
