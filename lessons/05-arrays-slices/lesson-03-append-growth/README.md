# Module 5, Lesson 3: Dynamic Growth: `append`, Capacity Expansion Mechanics, and Reallocations

- **Identifier:** `MOD-05-LES-03`
- **Difficulty:** Intermediate
- **Prerequisites:** `MOD-05-LES-01`, `MOD-05-LES-02`
- **Estimated Study Time:** 30-35 minutes

---

## 1. Real-World Engineering Problem

In production applications (HTTP body reading, parsing CSVs, collecting database query results, message queue consumption), the number of items to be stored is rarely known in advance. Slices must be able to grow dynamically.

In **Java** (`ArrayList.add(x)`) and **Python** (`list.append(x)`), lists are mutable heap objects. When you call `.add()`, the object mutates its internal state in-place.

In **Go**, slices are **not objects**—they are 24-byte value headers.
The built-in function `append(s, elements...)` takes a slice header, appends data, and **returns a new slice header**.

This design introduces two critical engineering questions:
1. Why must the return value of `append` always be reassigned (`s = append(s, x)`)?
2. What happens to existing memory when `append` causes a reallocation?

---

## 2. How `append` Works Internally

When you call `append(s, element)`:

```text
Check: Is len(s) + 1 <= cap(s)?

            YES (Capacity Available)                          NO (Capacity Exhausted)
   +---------------------------------------+       +---------------------------------------+
   | 1. Write element into s.Data[len]     |       | 1. Calculate newCap via growslice()   |
   | 2. Return slice header with Len = len+1|      | 2. Allocate NEW backing array on Heap |
   | 3. Data pointer remains UNCHANGED     |       | 3. Copy existing elements to new array|
   +---------------------------------------+       | 4. Write new element at index len     |
                                                   | 5. Return header with NEW Data ptr    |
                                                   +---------------------------------------+
```

### Why `s = append(s, x)` Reassignment is Mandatory:
Because Go passes slice headers by value:
- If capacity was exhausted, `append` allocated a **new backing array** at a different memory address.
- If you write `append(s, x)` without reassignment, the returned header (with the new pointer and new length) is lost!
- Your original variable `s` continues pointing to the old array with the old `len`.

---

## 3. The Go 1.18+ Capacity Growth Formula (`growslice`)

How does Go decide how large the new backing array should be?

In Go 1.17 and earlier, Go doubled capacity until 1024 elements, then abruptly dropped to 1.25x (25% growth). This created an inefficient "growth cliff" at 1024.

Since **Go 1.18+**, Go uses a **smooth transition formula** in `runtime/slice.go`:
```go
// threshold = 256
// If oldCap < 256: double it (newCap = oldCap * 2)
// If oldCap >= 256: transition smoothly from 2x down to 1.25x:
newCap += (newCap + 3*threshold) / 4
```
After computing `newCap`, Go rounds it up to match the runtime memory allocator's size classes (e.g. 16, 32, 48, 64, 80, 96... bytes) to avoid wasted memory padding.

---

## 4. The Dangerous "Detachment / Aliasing" Trap

Suppose `parent` and `child` share the same backing array:

```go
parent := []int{10, 20, 30, 40, 50} // len=5, cap=5
child := parent[:2]                 // len=2, cap=5 (Data points to parent[0])
```

### Case A: Append within existing capacity
```go
child = append(child, 999)
```
Because `child` has `len=2` and `cap=5`, no reallocation occurs. `999` is written directly into `child.Data[2]`, which is **`parent[2]`**!
`parent` now silently contains `[10, 20, 999, 40, 50]`!

### Case B: Append beyond capacity (Detachment!)
```go
child = append(child, 1, 2, 3, 4) // Exceeds cap 5!
```
Now `child` reallocates to a **brand-new backing array**.
Subsequent modifications to `child` **no longer affect `parent`**! The connection is severed.

*Engineering Hazard:* This behavior is non-deterministic if you don't know the capacity of `parent`. In Lesson 4, we will learn how **Full Slice Expressions (`s[low:high:max]`)** prevent this bug.

---

## 5. Java and Python Comparison

| Characteristic | Go `append` | Java `ArrayList.add` | Python `list.append` |
|---|---|---|---|
| **Paradigm** | Pure function returning new header | In-place object mutation | In-place object mutation |
| **Reassignment** | **Mandatory** (`s = append(s, x)`) | Not required (`list.add(x)`) | Not required (`list.append(x)`) |
| **Detachment** | Shared subslice detaches upon reallocation | Sublists throw `ConcurrentModificationException` if parent structural changes occur | Slices are independent copies from the start |
| **Allocation Cost**| Contiguous primitive memory; 0 overhead | Wraps heap array with boxed objects | Array of pointers to boxed objects |

---

## 6. Engineering Decisions & Best Practices

1. **Always Reassign:** Always write `s = append(s, elem)` or return the updated slice from helper functions:
   ```go
   func AddItem(s []int, item int) []int {
       return append(s, item)
   }
   ```
2. **Pre-allocate When Size is Known:** If you know you are inserting 1,000 items, write `items := make([]int, 0, 1000)`. This completely eliminates all intermediate reallocations and copies!
3. **Never Append to a Subslice Sharing a Parent's Unused Capacity:** If you must subslice and append without corrupting the parent, use Full Slice Expressions (`s[low:high:max]`) or copy the data.
