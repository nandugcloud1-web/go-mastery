# Lesson 7.3: Iteration Non-Determinism, Runtime Hash Tables, Buckets, and Evacuation

## 1. Why Map Iteration is Intentionally Randomized

According to the Go Language Specification:
> *"The iteration order over maps is not specified and is not guaranteed to be the same from one iteration to the next."*

### The Historical Design Decision
In early releases of Go (prior to Go 1.0), maps used a deterministic hash function that started iteration at bucket 0. Developers inadvertently wrote unit tests and production logic that assumed map keys were returned in a predictable order. When the hash algorithm was upgraded, codebases across the ecosystem broke.

To prevent developers from relying on hash table implementation details, the Go runtime deliberately injects randomization on every `for range` loop:
- When iteration starts, `runtime.mapiterinit` uses `runtime.fastrand()` to pick a **random starting bucket** and a **random starting index (0–7)** within that bucket.
- It walks through all buckets starting from this offset and wraps around.
- **Consequence:** You can iterate over the exact same map twice in the same function and get two completely different key sequences!

### The Idiomatic Deterministic Iteration Pattern
When deterministic ordering is required (e.g. generating canonical JSON, formatting SQL parameters, or writing unit tests):
```go
import "slices"

// 1. Pre-allocate keys slice
keys := make([]string, 0, len(m))
for k := range m {
    keys = append(keys, k)
}

// 2. Sort keys deterministically
slices.Sort(keys) // Uses PDQSort (O(N log N))

// 3. Iterate over sorted keys
for _, k := range keys {
    fmt.Println(k, m[k])
}
```

---

## 2. Runtime Hash Table Anatomy: `hmap` and `bmap`

Under the hood, a Go map is implemented in `runtime/map.go`.

```
                  +----------------------------------------------+
                  |                 runtime.hmap                 |
                  |  count: 6                                    |
                  |  B: 1 (2^1 = 2 buckets)                      |
                  |  hash0: 0x9e3779b9 (Random per-map seed)     |
                  |  buckets ──────────────────────────┐         |
                  |  oldbuckets: nil                   |         |
                  +------------------------------------+---------+
                                                       |
        +----------------------------------------------+
        |
        v
+-----------------------+     +-----------------------+
|  Bucket 0 (bmap)      |     |  Bucket 1 (bmap)      |
|  tophash: [8]uint8    |     |  tophash: [8]uint8    |
|  keys:    [8]KeyType  |     |  keys:    [8]KeyType  |
|  values:  [8]ValType  |     |  values:  [8]ValType  |
|  overflow: *bmap ───┐ |     |  overflow: nil        |
+---------------------+ |     +-----------------------+
                      |
                      v
             +-----------------------+
             | Overflow Bucket (bmap)|
             | tophash: [8]uint8     |
             | keys / values         |
             +-----------------------+
```

### Key Architectural Elements:
1. **$B$ (Bucket Exponent):** The number of buckets is always a power of two: $2^B$.
2. **`hash0` (Randomized Hash Seed):** When `make()` creates a map, it generates a random 32-bit seed. This prevents **HashDoS attacks** where an attacker crafts keys that collide into the same bucket to degrade lookup from $O(1)$ to $O(N)$.
3. **`tophash` Array:** Each bucket stores the top 8 bits of the hash of each key. When looking up a key, Go first compares the 8-bit `tophash`. Only if `tophash` matches does Go perform an expensive full key equality check (`k1 == k2`).
4. **Packed Memory Layout:** Keys and values are stored in separate contiguous arrays (`[8]KeyType` then `[8]ValType`). This avoids padding gaps that would occur if stored as `struct { k K; v V }`.

---

## 3. Dynamic Growth and Incremental Evacuation

### Growth Triggers:
1. **Overload Growth (Doubling):**
   - The map exceeds the load factor threshold: $\frac{\text{count}}{2^B} > 6.5$.
   - The runtime allocates a new bucket array of size $2^{B+1}$ (double the capacity).
2. **Same-Size Growth (Defragmentation):**
   - Occurs when many items are inserted and deleted, creating a chain of sparse overflow buckets.
   - The runtime allocates a new bucket array of the **same size** $2^B$ to pack sparse elements together and release overflow buckets.

### Incremental Evacuation (No Stop-The-World Rehash):
Unlike Java's `HashMap` (which rehashes all buckets synchronously, creating latency spikes during resize), Go uses **incremental evacuation**:
- `oldbuckets` points to the old bucket array.
- As new writes and deletes occur, Go migrates (evacuates) **at most 2 buckets** from `oldbuckets` to `buckets`.
- Lookups check `oldbuckets` if the target bucket has not yet been evacuated.

---

## 4. The Memory Retention Trap: Buckets Never Shrink

### The Problem:
`delete(m, key)` zeroes out the key/value slots in the bucket and decrements `hmap.count`, **but it never frees the underlying bucket array**.
- If a map grows to 10,000,000 items (allocating hundreds of megabytes of bucket storage), deleting all 10,000,000 items leaves `len(m) == 0`, **but the map still holds hundreds of megabytes of RAM**!

### The Production Solution:
For long-lived caches or worker pools that experience traffic spikes:
```go
// Replace the map periodically to let the Garbage Collector reclaim old buckets
if needsPruning {
    newMap := make(map[K]V, expectedSize)
    for k, v := range oldMap {
        if shouldRetain(k, v) {
            newMap[k] = v
        }
    }
    oldMap = newMap // Old hmap and all its buckets are now eligible for GC!
}
```

---

## 5. Comparison: Go vs. Java vs. Python

| Dimension | Go | Java (`HashMap`) | Python (`dict`) |
|---|---|---|---|
| **Iteration Order** | **Deliberately randomized** on every run | Undefined (often appears stable, but not guaranteed) | **Strictly preserves insertion order** (since Python 3.7) |
| **Deterministic Order** | Sort keys manually into slice | Use `LinkedHashMap` or `TreeMap` | Built into default `dict` |
| **Rehashing Strategy** | Incremental evacuation (2 buckets/op) | Synchronous rehash (latency spike on resize) | Synchronous resize |
| **Memory Deallocation on Delete** | Buckets never deallocated | Table array never shrinks until rebuild | Resize occurs if table becomes sparse |
| **HashDoS Defense** | Per-map randomized seed (`hash0`) | Red-black tree bins if collisions $> 8$ | SipHash with randomized process seed |
