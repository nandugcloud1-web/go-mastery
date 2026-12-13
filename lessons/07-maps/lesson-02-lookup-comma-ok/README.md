# Lesson 7.2: Lookup, Assignment, Deletion, and the Comma-Ok Idiom

## 1. Map Lookup Semantics

In Go, map lookup can be written in two distinct forms:

### A. Single-Value Lookup
```go
val := m[key]
```
- If `key` exists, returns its value.
- If `key` is absent (or `m == nil`), returns the **zero value** for the map's value type (`0`, `""`, `false`, `nil`, etc.).
- **Never throws an exception or panics** on absent keys!

### B. The Zero-Value Ambiguity Trap
Consider a map tracking account credit:
```go
credits := map[string]int{"Alice": 0}

cAlice := credits["Alice"] // 0
cBob := credits["Bob"]     // 0 (Bob does NOT exist in the map!)
```
Both return `0`. You cannot determine whether Bob has 0 credits or is simply not registered in the system.

---

## 2. The Comma-Ok Idiom

To disambiguate between "key present with zero value" and "key absent", Go provides a special two-value assignment form:
```go
val, ok := m[key]
```
- `ok` is a `bool`:
  - `true` if `key` exists in the map.
  - `false` if `key` is absent (or if `m == nil`).

### Idiomatic Guard Clauses:
```go
// 1. Value and existence
if val, ok := credits[user]; ok {
    fmt.Printf("User %s found with credit: %d\n", user, val)
}

// 2. Existence check only (discarding value)
if _, exists := activeSessions[token]; exists {
    // Session is active
}
```

---

## 3. In-Place Updates & Zero-Value Ergonomics

Go's zero-value guarantee makes frequency counting and accumulation remarkably concise:
```go
counts := make(map[string]int)
for _, word := range words {
    counts[word]++ 
}
```
If `word` is seen for the first time:
1. `counts[word]` evaluates to the zero value `0`.
2. `++` increments it to `1`.
3. The entry is inserted into the map.
No `containsKey` or `getOrDefault` boilerplate is needed!

---

## 4. The Struct Non-Addressability Trap

### The Compile-Time Error:
```go
type Stats struct {
    Hits   int
    Errors int
}

m := map[string]Stats{
    "api": {Hits: 10, Errors: 0},
}

m["api"].Hits++ // COMPILE ERROR: cannot assign to struct field m["api"].Hits in map
```

### Why Go Prohibits This:
Map elements are **NOT addressable**. The expression `&m["api"]` is strictly illegal in Go.
- Why? As a map grows, inserts trigger bucket evacuation. The Go runtime reallocates bucket arrays and relocates keys and values to new memory addresses.
- If Go allowed taking the address of a struct field inside a bucket, that pointer would become an invalid, dangling pointer the moment another insertion caused a bucket evacuation!

### The Two Solutions:

#### Solution 1: Reassign the Entire Struct Value
```go
s := m["api"]
s.Hits++
m["api"] = s
```

#### Solution 2: Store Pointers to Structs (Recommended for mutable models)
```go
m := map[string]*Stats{
    "api": &Stats{Hits: 10, Errors: 0},
}
m["api"].Hits++ // VALID! m["api"] returns a pointer *Stats, which dereferences to heap memory
```

---

## 5. Deletion (`delete`) and Clearing (`clear`)

### The `delete` Built-In Function
```go
delete(m, key)
```
- Removes `key` and its associated value from `m`.
- If `key` is not present, it is a **safe no-op**.
- If `m == nil`, it is a **safe no-op**.
- Does not return a status boolean.
- **Memory Note:** `delete` removes entries but does not automatically shrink allocated bucket arrays in memory.

### The `clear` Built-In Function (Go 1.21+)
```go
clear(m)
```
- Empties all key/value pairs from `m`, resetting `len(m)` to `0`.
- **Performance Advantage:** Unlike re-allocating `m = make(map[K]V)`, `clear(m)` **retains the already allocated bucket memory**. This makes it ideal for clearing reusable ring buffers or caches between runs without triggering GC allocations.

---

## 6. Comparison: Go vs. Java vs. Python

| Operation | Go | Java (`Map<K, V>`) | Python (`dict`) |
|---|---|---|---|
| **Missing Key Lookup** | Returns zero value (no panic) | Returns `null` (unboxing to `int` causes NPE!) | Raises `KeyError` |
| **Existence Check** | `val, ok := m[k]` | `m.containsKey(k)` | `k in d` |
| **Default Value** | Natural zero value: `m[k]` | `m.getOrDefault(k, default)` | `d.get(k, default)` |
| **In-place Increment** | `counts[k]++` | `m.merge(k, 1, Integer::sum)` | `d[k] = d.get(k, 0) + 1` |
| **Delete** | `delete(m, k)` (safe no-op) | `m.remove(k)` (returns old value) | `del d[k]` (raises `KeyError` if absent) |
| **Clear** | `clear(m)` (retains buckets) | `m.clear()` | `d.clear()` |
| **Struct Mutation** | Prohibited if value type; allowed if pointer | Allowed (Java objects are always references) | Allowed (Python dict values are references) |
