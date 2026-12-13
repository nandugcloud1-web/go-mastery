# Module 5, Lesson 4: Slicing Operations, Subslice Memory Retention, and Full Slice Expressions

- **Identifier:** `MOD-05-LES-04`
- **Difficulty:** Intermediate
- **Prerequisites:** `MOD-05-LES-01` through `MOD-05-LES-03`
- **Estimated Study Time:** 30-35 minutes

---

## 1. Real-World Engineering Problem

In Lesson 3, we uncovered two critical hazards inherent to Go's zero-copy slice design:
1. **The Shared Capacity Hazard (Aliasing):** When you take a subslice `child := parent[:2]`, `child` inherits all unused capacity from `parent`. If code later appends to `child`, it silently corrupts `parent`'s elements!
2. **The Memory Retention Hazard (Garbage Collection Leak):** If an HTTP handler reads a 100MB file into memory, extracts a 32-byte header with `header := data[:32]`, and keeps `header` in a cache, **all 100MB remains pinned in memory forever**! The Garbage Collector cannot reclaim the backing array because a 32-byte slice still points into it.

To solve these two problems, Go provides:
- **Full Slice Expressions (`s[low:high:max]`)** to clamp capacity and eliminate aliasing bugs.
- **The `copy()` idiom** to sever backing array retention for long-lived subslices.

---

## 2. Standard 2-Index Slicing Syntax

For an array or slice `s`:

| Expression | `low` default | `high` default | Length | Capacity |
|---|---|---|---|---|
| `s[low:high]` | Explicit | Explicit | `high - low` | `cap(s) - low` |
| `s[:high]` | `0` | Explicit | `high` | `cap(s)` |
| `s[low:]` | Explicit | `len(s)` | `len(s) - low` | `cap(s) - low` |
| `s[:]` | `0` | `len(s)` | `len(s)` | `cap(s)` |

**Bounds Invariant:** `0 <= low <= high <= cap(s)`. If violated, the runtime panics: `runtime error: slice bounds out of range`.

---

## 3. The Full Slice Expression: `s[low:high:max]`

To prevent subslices from inheriting excess capacity from their parent, Go 1.2 introduced the **3-index Full Slice Expression**:

```go
sub := parent[low:high:max]
```

### The Math:
- **`Length`** = `high - low`
- **`Capacity`** = `max - low`
- **Invariant:** `0 <= low <= high <= max <= cap(parent)`

### How it Solves the Aliasing Bug:
If you want to subslice elements `[0:2]` without allowing the subslice to overwrite `parent[2]`, set `max = high`:

```go
parent := []int{10, 20, 30, 40, 50}

// 2-index: cap is 5 - 0 = 5 (UNSAFE: append will overwrite parent[2]!)
unsafeChild := parent[0:2] 

// 3-index: cap is clamped to 2 - 0 = 2 (SAFE: cap == len!)
safeChild := parent[0:2:2] 

// Now calling append on safeChild CANNOT touch parent:
safeChild = append(safeChild, 999) // FORCED to allocate a new backing array!
```
*Result:* `parent` remains completely intact and protected!

---

## 4. The Subslice Memory Retention Leak (and the `copy()` Fix)

```text
[ 100 MB Large Backing Array ]
[ elem 0 | elem 1 | ... | elem 1,000,000 ]
     ^
     |
header := data[:32] (Pointer holds entire 100MB array in RAM!)
```

Even though you only care about 32 bytes, the GC cannot free the 100MB backing array as long as `header` is reachable.

### The Idiomatic Solution: Independent Copy
```go
func ExtractHeader(data []byte) []byte {
    // 1. Allocate an independent, right-sized slice:
    header := make([]byte, 32)
    
    // 2. Copy the bytes over:
    copy(header, data[:32])
    
    // 3. Return the compact slice:
    return header
}
```
Now, `header` points to its own 32-byte backing array. When `data` goes out of scope, the GC immediately reclaims the entire 100MB array!

---

## 5. Java and Python Comparison

| Characteristic | Go Full Slice (`[low:high:max]`) | Java `subList()` | Python Slicing (`[low:high]`) |
|---|---|---|---|
| **Memory Allocation** | Zero-copy view; capacity clamped | Wraps parent list; zero-copy | Creates brand-new copy of pointer array |
| **Capacity Control** | Explicitly clamped with `max` | Fixed view; structural mod throws exception | N/A (list is copied) |
| **Memory Retention** | Holds parent backing array unless copied | Holds parent `List` reference in memory | Zero retention (new list allocated) |

---

## 6. Engineering Decisions & Best Practices

1. **Use `s[low:high:max]` When Passing Sub-slices to External Code:** When passing a window of an internal buffer to a third-party function or untrusted code, always clamp capacity (`s[start:end:end]`). This prevents the callee from corrupting your buffer via `append`.
2. **Use `copy()` for Long-Lived Small Data Extracted from Large Buffers:** If a small token, ID, or header is stored in a map, cache, or long-lived struct, always copy it to an independent slice to allow the large buffer to be garbage-collected.
3. **Keep Slicing Expressive:** Use `s[:]` when converting an array `[N]T` to a slice `[]T` to pass into general functions.
