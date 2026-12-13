### A. Lesson Identification
- **Module:** `Module 7: Maps`
- **Lesson ID:** `MOD-07-LES-03`
- **Topic:** Iteration non-determinism, runtime hash tables, buckets, and evacuation
- **Difficulty Level:** Advanced
- **Prerequisites:** `MOD-07-LES-01` (Map anatomy and `hmap`), `MOD-07-LES-02` (Lookup, deletion, and `clear`)
- **Learning Objectives:**
  1. Understand why Go deliberately randomizes map iteration order on every `for range` loop.
  2. Implement the idiomatic sorted keys pattern (`slices.Sort`) for deterministic output.
  3. Master internal runtime architecture: `hmap`, `bmap` buckets, `tophash` arrays, and `hash0` anti-HashDoS seeds.
  4. Understand incremental evacuation and why Go never rehashes buckets synchronously.
  5. Identify and resolve the "bucket memory retention leak" where `delete()` does not release heap memory.

---

### B. Real-World Problem

Imagine developing an authentication service that generates an HMAC-SHA256 signature over incoming API query parameters to verify webhook integrity:
```go
params := map[string]string{"user": "alice", "action": "transfer", "amount": "100"}
signature := Sign(params) // Hashes payload string
```
If you iterate over `params` using `for k, v := range params` to concatenate the string before hashing, the webhook will fail verification intermittently! Why? In Go, iterating over the exact same map produces different key sequences across iterations. Run 1 might hash `action+amount+user`, while Run 2 hashes `user+action+amount`.

Furthermore, in long-lived caching services that experience morning traffic spikes of 5,000,000 entries, deleting expired entries in the afternoon reduces `len(m)` to 0, yet the process continues to consume hundreds of megabytes of RAM because the Go runtime **never frees allocated bucket arrays via `delete()`**.

---

### C. Why the Concept Exists

1. **Why does Go deliberately randomize map iteration?**
   In early Go releases, map iteration started at bucket 0. Developers wrote code and unit tests that implicitly depended on that specific hash order. Whenever the Go team upgraded the compiler or optimized the hash algorithm, existing codebases broke. To enforce language portability, the Go runtime actively picks a random starting bucket on every `for range` invocation.
2. **Why incremental evacuation instead of bulk rehash?**
   In Java, when a `HashMap` exceeds its load factor, the entire hash table is reallocated and rehashed in a single blocking step, creating latency spikes (tail latency jitter). Go resizes by copying at most 2 buckets per subsequent write or delete, spreading reallocation overhead smoothly over time.
3. **Why do buckets not shrink on `delete()`?**
   Constantly shrinking and re-allocating buckets when maps oscillate around thresholds causes severe heap allocation thrashing. Instead, Go marks deleted slots as reusable and preserves bucket capacity.

---

### D. Mental Model

#### 1. Deliberate Randomization via `mapiterinit`
```
Map Buckets in Memory:  [ Bucket 0 ] [ Bucket 1 ] [ Bucket 2 ] [ Bucket 3 ]
Iteration Run 1:        Starts at Bucket 2  ->  2, 3, 0, 1
Iteration Run 2:        Starts at Bucket 0  ->  0, 1, 2, 3
Iteration Run 3:        Starts at Bucket 3  ->  3, 0, 1, 2
```

#### 2. The Internal Bucket (`bmap`) Architecture
```
bmap (Single Bucket): Holds exactly 8 entries
+---------------------------------------------------------------+
| tophash:   [ 8 x 1-byte high hash prefixes ]                  |
| keys:      [ 8 x KeyType ] (grouped together for alignment)   |
| values:    [ 8 x ValType ] (grouped together for alignment)   |
| overflow:  *bmap (pointer to linked bucket if collisions > 8) |
+---------------------------------------------------------------+
```
When looking up a key, Go first compares the 8-bit `tophash`. Only if `tophash` matches does it evaluate the full key equality `k1 == k2`.

---

### E. Syntax and Language Rules

1. **Iteration Non-Determinism Invariant:**
   - Never write code that assumes map iteration order is stable.
   - For deterministic output (e.g. JSON, signatures, formatting), sort the keys explicitly:
     ```go
     keys := make([]string, 0, len(m))
     for k := range m {
         keys = append(keys, k)
     }
     slices.Sort(keys)
     ```
2. **Load Factor Rule:**
   - Doubling growth is triggered when the load factor exceeds **6.5 entries per bucket**:
     $$\frac{\text{count}}{2^B} > 6.5$$
3. **Memory Retention Invariant:**
   - `delete(m, k)` frees the key/value slots, but **retains all allocated bucket memory**.
   - To free bucket memory to the Garbage Collector, you must re-allocate the map: `m = nil; m = make(...)`.

---

### F. Minimal Runnable Example

Available in the workspace at `lessons/07-maps/lesson-03-internals-iteration/main.go`:

```go
package main

import (
	"fmt"
	"runtime"
	"slices"
)

func main() {
	m := map[string]int{"a": 1, "b": 2, "c": 3, "d": 4, "e": 5}

	// 1. Observe iteration randomization
	fmt.Print("Run 1: ")
	for k := range m { fmt.Printf("%s ", k) }
	fmt.Print("\nRun 2: ")
	for k := range m { fmt.Printf("%s ", k) }
	fmt.Println()

	// 2. Deterministic sorted iteration
	keys := make([]string, 0, len(m))
	for k := range m { keys = append(keys, k) }
	slices.Sort(keys)
	fmt.Printf("Sorted: %v\n", keys)

	// 3. Memory retention demonstration
	largeMap := make(map[int]int)
	for i := 0; i < 100000; i++ { largeMap[i] = i }
	for i := 0; i < 100000; i++ { delete(largeMap, i) }

	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	fmt.Printf("Heap with 0 items remaining: %.2f MB (Buckets retained!)\n", float64(stats.Alloc)/(1024*1024))
}
```

Run command:
```powershell
go run lessons/07-maps/lesson-03-internals-iteration/main.go
```

Output:
```text
Run 1: c d e a b 
Run 2: a b c d e 
Sorted: [a b c d e]
Heap with 0 items remaining: 2.25 MB (Buckets retained!)
```

---

### G. Internal Execution

1. **How `runtime.mapiterinit` enforces Randomization:**
   ```go
   // Inside runtime/map.go:
   r := uintptr(fastrand())
   it.startBucket = r & bucketMask(h.B)
   it.offset = uint8(r >> h.B & (bucketCnt - 1))
   ```
   The runtime generates a random integer, masks it with $2^B-1$ to choose the starting bucket, and shifts it to choose an initial index between 0 and 7.
2. **Incremental Evacuation Mechanics:**
   - During doubling growth ($B \to B+1$), `hmap.oldbuckets` points to the old bucket array.
   - The map enters an "evacuating" state.
   - Every time a key is inserted or deleted, the runtime checks `hmap.nevacuate` and evacuates up to **2 old buckets** into the new array.
   - Each old bucket splits its 8 entries between bucket $i$ and bucket $i + 2^B$ based on the new hash bit.

---

### H. Practical Implementation

Self-compacting cache that reclaims bucket memory when eviction ratio is high:

```go
package main

type PrunableCache struct {
	data map[string]string
}

func (c *PrunableCache) CompactIfSparse(expiredKeys []string) {
	// If more than 50% of the map is expired, reallocate to drop bucket memory
	if len(expiredKeys) > len(c.data)/2 {
		survivingCount := len(c.data) - len(expiredKeys)
		newMap := make(map[string]string, survivingCount)

		expiredSet := make(map[string]struct{}, len(expiredKeys))
		for _, k := range expiredKeys {
			expiredSet[k] = struct{}{}
		}

		for k, v := range c.data {
			if _, expired := expiredSet[k]; !expired {
				newMap[k] = v
			}
		}
		c.data = newMap // Old hmap and all its buckets are now freed for GC!
	} else {
		for _, k := range expiredKeys {
			delete(c.data, k)
		}
	}
}
```

---

### I. Incorrect versus Correct Implementation

#### Anti-Pattern: Assuming Map Iteration Order in Serialization
```go
// INCORRECT: Produces non-deterministic JSON signatures!
func BuildSignature(params map[string]string) string {
    var s string
    for k, v := range params { // BUG: Non-deterministic order!
        s += k + "=" + v + "&"
    }
    return Hash(s)
}
```

#### Correct Implementation: Sort Keys Deterministically
```go
// CORRECT: Deterministic sorted serialization
func BuildSignature(params map[string]string) string {
    keys := make([]string, 0, len(params))
    for k := range params {
        keys = append(keys, k)
    }
    slices.Sort(keys)

    var b strings.Builder
    for _, k := range keys {
        b.WriteString(k)
        b.WriteByte('=')
        b.WriteString(params[k])
        b.WriteByte('&')
    }
    return Hash(b.String())
}
```

---

### J. Java and Python Comparison

| Dimension | Go | Java (`HashMap`) | Python (`dict`) |
|---|---|---|---|
| **Iteration Order** | **Deliberately randomized** on every run | Undefined (often appears stable, but not guaranteed) | **Strictly preserves insertion order** (since Python 3.7) |
| **Sorted Traversal** | Extract keys into slice & `slices.Sort()` | Use `TreeMap` | Use `sorted(d.keys())` |
| **Rehash Strategy** | Incremental evacuation (2 buckets/op) | Synchronous rehash (stop-the-world latency spike) | Synchronous resize |
| **Memory Reclamation** | Buckets never deallocated on `delete()` | Bucket array retained until map is rebuilt | Table array is resized down if sparse |

---

### K. Engineering Decisions

- **Always sort keys** before:
  - Marshaling to deterministic serialization formats (canonical JSON, cryptographic signatures).
  - Comparing maps in unit tests (`reflect.DeepEqual` handles this, but printing diffs requires sorted keys).
  - Formatting configuration dumps.
- **Always reallocate maps (`m = make(...)`)** in long-running services when an ephemeral spike of entries has been deleted to prevent permanent memory retention.

---

### L. Hands-on Exercises

Starter code and automated tests are initialized in `exercises/07-maps/lesson-03-internals-iteration/main.go`:

1. **Exercise 1 (Beginner):** Implement `SortedKeysAndValues(m map[string]int)` providing deterministic key-value extraction using `slices.Sort`.
2. **Exercise 2 (Intermediate):** Implement `CanonicalJSON(payload map[string]string)` constructing deterministic JSON output regardless of iteration order.
3. **Exercise 3 (Advanced):** Implement `CompactingCache` with `PruneAndCompact()` to solve the hash table memory retention trap when items expire.

---

### M. Knowledge Verification

Please answer these 3 conceptual and code-reading questions:

1. **Language Design:** Why did the Go designers deliberately inject randomization into `runtime.mapiterinit` instead of iterating in internal hash bucket order?
2. **Internal Evacuation:** How does Go's incremental evacuation strategy prevent tail-latency spikes compared to Java's `HashMap.resize()`?
3. **Memory Leaks:** A service has a `map[int][]byte` that stores 1,000,000 session tokens during peak load. During off-peak hours, it calls `delete(sessions, k)` on 999,000 sessions. Why does `runtime.ReadMemStats` still show high heap memory usage, and how do you fix it?

---

### N. Summary

- Map iteration is **intentionally randomized**; sort keys explicitly when order matters.
- Internally, `hmap` manages $2^B$ `bmap` buckets, each holding 8 key/value pairs with a 1-byte `tophash` filter.
- Resizing uses **incremental evacuation** (up to 2 buckets per operation) to eliminate latency spikes.
- `delete()` removes items but **does not deallocate buckets**; reallocate maps to reclaim memory.
- **Next Topic:** `MOD-07-LES-04: Map concurrency restrictions, read/write race detection, and the maps package`.

---

**Available Actions:**
- Reply with answers to **Knowledge Verification** and `REVIEW MY CODE` to evaluate exercise solutions.
- Or reply `SKIP_NEXT` to advance to **MOD-07-LES-04**.
- Or use `REVISIT_EXERCISE` / `REVISIT_EXERCISE_ALL` to return to earlier exercises from Modules 4, 5, 6, or 7.