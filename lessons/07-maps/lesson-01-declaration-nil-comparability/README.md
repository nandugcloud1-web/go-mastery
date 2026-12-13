# Lesson 7.1: Map Declaration, Initialization, Nil Maps, and Key Comparability

## 1. What is a Go Map?

In Go, a map is an **unordered hash table** mapping keys of type `K` to values of type `V`: `map[K]V`.

### Internal Representation: An 8-Byte Pointer to `runtime.hmap`
Unlike arrays (pure values) or slices (24-byte header: `Data`, `Len`, `Cap`), a Go map variable is an **8-byte pointer** to an internal runtime structure named `hmap`:
```
m (8 bytes on stack) ---------> *runtime.hmap (allocated on heap)
                                  - count int
                                  - flags uint8
                                  - B uint8 (log_2 of bucket count)
                                  - buckets unsafe.Pointer
                                  - oldbuckets unsafe.Pointer
```

### Reference / Pointer Semantics When Passing Maps
Because a map variable is a pointer, passing a map to a function copies the 8-byte pointer **by value**:
```go
func Update(m map[string]int) {
    m["key"] = 99 // Mutates the underlying hmap! Visible to the caller!
}
```
There is no need to pass a pointer to a map (`*map[K]V`) unless you need to reassign the map variable itself (e.g. `*m = make(...)`).

---

## 2. Nil Maps vs. Empty Maps

Understanding the distinction between an uninitialized (nil) map and an empty map is a fundamental Go design pattern:

```go
// 1. Nil Map (Uninitialized)
var nilMap map[string]int // nilMap == nil

// 2. Empty Map (Initialized)
emptyMap := make(map[string]int) // emptyMap != nil
literalMap := map[string]int{}    // literalMap != nil
```

### Behavioral Differences:
| Operation | Nil Map (`var m map[K]V`) | Empty Map (`make(map[K]V)`) |
|---|---|---|
| `m == nil` | `true` | `false` |
| `len(m)` | Returns `0` (Safe) | Returns `0` (Safe) |
| Read: `val := m["k"]` | Returns zero value (Safe) | Returns zero value (Safe) |
| Delete: `delete(m, "k")` | No-op (Safe) | No-op (Safe) |
| Iterate: `for k, v := range m` | Executes 0 times (Safe) | Executes 0 times (Safe) |
| **Write: `m["k"] = 10`** | **FATAL RUNTIME PANIC!** | **Succeeds** |

### Why Writing to a Nil Map Panics:
A nil map has no allocated `hmap` structure, no bucket array, and no hash seed. To insert a key, Go must write to the bucket memory. Rather than silently initializing memory behind the scenes (which would obscure uninitialized state bugs), Go panics:
`panic: assignment to entry in nil map`

---

## 3. Map Pre-Allocation with Capacity Hints

When a map grows, the Go runtime allocates double the number of buckets and incrementally migrates existing entries (evacuation). This causes repeated GC allocations and hash recalculations.

If you know approximately how many items the map will hold, **always supply a capacity hint**:
```go
// Allocates enough initial buckets to hold ~5,000 items without rehashing
userIndex := make(map[string]User, 5000)
```
Unlike slices, `cap(m)` is **not** a valid Go built-in function for maps; you cannot inspect map capacity, only its length `len(m)`.

---

## 4. Key Comparability Constraints

The Go language specification strictly mandates that **the key type `K` must be comparable**:
The equality operators `==` and `!=` must be defined and valid for operands of type `K`.

### Allowed Key Types:
- **Numeric primitives:** `int`, `int64`, `float64`, `uint8`, etc.
- **Booleans & Strings:** `bool`, `string`.
- **Pointers & Channels:** `*User`, `chan int`.
- **Arrays:** `[4]byte`, `[2]int` (Arrays have fixed length and compare element-by-element!).
- **Structs:** Only if **ALL fields** within the struct are themselves comparable:
  ```go
  type Point struct { X, Y int } // VALID map key
  ```

### Prohibited Key Types (Compile-Time Errors):
- **Slices:** `map[[]byte]int` -> `invalid map key type []byte`
- **Maps:** `map[map[string]int]int` -> `invalid map key type`
- **Functions:** `map[func()]int` -> `invalid map key type`
- **Structs with non-comparable fields:**
  ```go
  type Customer struct {
      Name string
      Tags []string // Slice makes Customer NON-COMPARABLE!
  }
  // map[Customer]bool -> COMPILE ERROR!
  ```

---

## 5. Comparison: Go vs. Java vs. Python

| Dimension | Go | Java (`HashMap<K, V>`) | Python (`dict`) |
|---|---|---|---|
| **Underlying Type** | 8-byte pointer to `hmap` | Heap object reference | Heap object reference (`PyDictObject`) |
| **Nil/Null Map Read** | Safe (returns zero value) | `NullPointerException` | `AttributeError` (NoneType) |
| **Nil/Null Map Write** | Runtime panic | `NullPointerException` | `TypeError` (NoneType) |
| **Key Constraints** | Enforced at compile-time by `comparable` | Requires `.equals()` & `.hashCode()` | Requires `__hash__` & `__eq__` (hashable) |
| **Array vs. Slice as Key** | Array `[N]T` is valid; slice `[]T` is forbidden | Arrays use identity equality (not content) | `tuple` is valid; `list` is forbidden |
| **Mutable Key Danger** | Impossible for slices/maps (compiler rejects); Struct fields can mutate if not careful | Mutating key object corrupts hash bucket | Mutating key object corrupts hash bucket |
