### A. Lesson Identification
- **Module:** `Module 7: Maps`
- **Lesson ID:** `MOD-07-LES-04`
- **Topic:** Map concurrency restrictions, read/write race detection, and the `maps` package
- **Difficulty Level:** Advanced
- **Prerequisites:** `MOD-07-LES-01` (Map memory model), `MOD-07-LES-03` (Runtime hash tables & evacuation)
- **Learning Objectives:**
  1. Understand why Go maps are **not thread-safe** and why concurrent map access causes a fatal, unrecoverable crash (`runtime.throw`).
  2. Implement thread-safe synchronization using `sync.RWMutex` and snapshot isolation.
  3. Recognize when to use `sync.Map` versus `sync.RWMutex` versus sharded/partitioned maps.
  4. Detect map data races using the integrated race detector (`go test -race`, `go run -race`).
  5. Master the generic standard library `maps` package introduced in Go 1.21 (`Clone`, `Copy`, `Equal`, `DeleteFunc`).

---

### B. Real-World Problem

Imagine an HTTP session store or live WebSocket connection counter deployed in production. Under load, 50 goroutines handle incoming HTTP requests and record request timestamps into a shared map:
```go
var activeUsers = make(map[string]time.Time)

// Inside HTTP handler running across goroutines:
activeUsers[userID] = time.Now() // FATAL CRASH!
```
Under concurrent traffic, the server immediately crashes with:
`fatal error: concurrent map writes`

Crucially, **`recover()` CANNOT catch this error**. The Go runtime bypasses standard panic handling and aborts the OS process directly with `runtime.throw()`. The entire service terminates abruptly.

To build production-grade Go services, you must master map synchronization patterns and generic map manipulation tools.

---

### C. Why the Concept Exists

1. **Why didn't Go make maps thread-safe by default?**
   In the vast majority of real-world code (local JSON parsing, AST parsing, configuration loaders, single-goroutine pipelines), maps are accessed by only one thread. Embedding an internal mutex inside every map would penalize 95% of programs with unnecessary synchronization overhead and CPU cache locking.
2. **Why does it crash fatally instead of panicking?**
   Corrupted hash tables cause silent memory corruption, infinite loops during bucket traversal, and arbitrary memory reads. Rather than allowing compromised state to persist, the Go runtime chooses to crash immediately to guarantee safety.
3. **Why the `maps` package in Go 1.21?**
   Before Go 1.21 (and generics), cloning or filtering maps required boilerplate loops or reflection. The standard `maps` package provides zero-overhead, type-safe generic utilities.

---

### D. Mental Model

#### 1. The Race Detection Flag (`hashWriting`)
```
hmap.flags: uint8
[ Bit 2: hashWriting (0x04) ]

Goroutine 1 (Writer):  Sets hashWriting = 1 ────┐
                                                │ RACE DETECTED!
Goroutine 2 (Reader):  Checks hashWriting ──────┴──> runtime.throw("concurrent map read and map write")
                                                     (Process terminates immediately)
```

#### 2. Synchronized Access with `sync.RWMutex`
```
                    Shared Map (map[string]int)
                                ^
                                │ Guarded by sync.RWMutex
       ┌────────────────────────┴────────────────────────┐
       │                                                 │
[ Multiple Readers ]                               [ Single Writer ]
Acquire RLock() simultaneously                     Acquires exclusive Lock()
(Zero contention between readers)                  (Blocks all readers and writers)
```

---

### E. Syntax and Language Rules

1. **Concurrency Invariants:**
   - **Concurrent reads** from multiple goroutines: **100% safe**.
   - **Concurrent read + write** or **write + write**: **Fatal process termination**.
   - `recover()` cannot intercept concurrent map crashes.
2. **`sync.RWMutex` Pattern:**
   - Always call `mu.RLock()` / `defer mu.RUnlock()` for reads.
   - Always call `mu.Lock()` / `defer mu.Unlock()` for writes or deletes.
3. **Standard `maps` Package (Go 1.21+):**
   - `maps.Clone(m)`: Shallow copy of map into a new hash table.
   - `maps.Copy(dst, src)`: Overwrites/merges keys from `src` into `dst`.
   - `maps.Equal(m1, m2)`: Returns `true` if lengths match and all key/value pairs evaluate to `==`.
   - `maps.DeleteFunc(m, del)`: Deletes any entry where `del(k, v) == true` in-place.

---

### F. Minimal Runnable Example

Available in the workspace at `lessons/07-maps/lesson-04-concurrency-maps-pkg/main.go`:

```go
package main

import (
	"fmt"
	"maps"
	"sync"
)

type SafeStore struct {
	mu   sync.RWMutex
	data map[string]int
}

func (s *SafeStore) Set(k string, v int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[k] = v
}

func (s *SafeStore) Get(k string) (int, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	val, ok := s.data[k]
	return val, ok
}

func main() {
	// 1. Thread-safe map usage
	store := &SafeStore{data: make(map[string]int)}
	store.Set("concurrency", 1)
	val, _ := store.Get("concurrency")
	fmt.Printf("Thread-safe get: %d\n", val)

	// 2. Generic maps package operations (Go 1.21+)
	m := map[string]int{"a": 10, "b": 2, "c": 30}
	cloned := maps.Clone(m)
	fmt.Printf("Maps Equal: %t\n", maps.Equal(m, cloned))

	// In-place filtering with DeleteFunc
	maps.DeleteFunc(m, func(k string, v int) bool {
		return v < 10 // Delete entries with value < 10
	})
	fmt.Printf("Filtered map: %v\n", m) // map[a:10 c:30]
}
```

Run command:
```powershell
go run lessons/07-maps/lesson-04-concurrency-maps-pkg/main.go
```

Output:
```text
Thread-safe get: 1
Maps Equal: true
Filtered map: map[a:10 c:30]
```

---

### G. Internal Execution

1. **How the Go Runtime Enforces Map Safety:**
   In `runtime/map.go`:
   ```go
   func mapassign(t *maptype, h *hmap, key unsafe.Pointer) unsafe.Pointer {
       if h.flags&hashWriting != 0 {
           fatal("concurrent map writes")
       }
       h.flags ^= hashWriting // Set writing bit
       // ... insert/rehash logic ...
       h.flags &^= hashWriting // Clear writing bit
   }
   ```
   If a reader (`mapaccess`) or another writer inspects `h.flags` and finds `hashWriting` set, it immediately aborts.
2. **Snapshot Isolation Pattern:**
   If a background goroutine needs to export or iterate over a thread-safe map, holding `mu.RLock()` for 5 seconds while processing elements starves all writer goroutines!
   The idiomatic solution is **snapshot isolation**:
   ```go
   func (s *SafeStore) Snapshot() map[string]int {
       s.mu.RLock()
       defer s.mu.RUnlock()
       return maps.Clone(s.data) // Hold lock only for fast memory copy!
   }
   ```

---

### H. Practical Implementation

High-throughput sharded map to eliminate single-mutex lock contention:

```go
package main

import (
	"hash/fnv"
	"sync"
)

const NumShards = 16

type Shard struct {
	mu   sync.RWMutex
	data map[string]string
}

type PartitionedMap struct {
	shards [NumShards]*Shard
}

func NewPartitionedMap() *PartitionedMap {
	pm := &PartitionedMap{}
	for i := 0; i < NumShards; i++ {
		pm.shards[i] = &Shard{data: make(map[string]string)}
	}
	return pm
}

func (pm *PartitionedMap) getShard(k string) *Shard {
	h := fnv.New32a()
	_, _ = h.Write([]byte(k))
	return pm.shards[h.Sum32()%NumShards]
}

func (pm *PartitionedMap) Get(key string) (string, bool) {
	shard := pm.getShard(key)
	shard.mu.RLock()
	defer shard.mu.RUnlock()
	val, ok := shard.data[key]
	return val, ok
}

func (pm *PartitionedMap) Set(key, val string) {
	shard := pm.getShard(key)
	shard.mu.Lock()
	defer shard.mu.Unlock()
	shard.data[key] = val
}
```

---

### I. Incorrect versus Correct Implementation

#### Anti-Pattern 1: Unsynchronized Concurrent Access
```go
// INCORRECT: Unsynchronized concurrent writes crash the application
func RecordVisits(m map[string]int, users []string) {
    for _, u := range users {
        go func(name string) {
            m[name]++ // FATAL CRASH: concurrent map writes!
        }(u)
    }
}
```

#### Correct Implementation: Guard with Mutex
```go
// CORRECT: Mutex synchronization
func RecordVisits(m map[string]int, mu *sync.Mutex, users []string) {
    for _, u := range users {
        go func(name string) {
            mu.Lock()
            m[name]++
            mu.Unlock()
        }(u)
    }
}
```

---

### J. Java and Python Comparison

| Dimension | Go | Java | Python |
|---|---|---|---|
| **Default Map Concurrency** | Not thread-safe (fatal crash on race) | Not thread-safe (`ConcurrentModificationException` or silent corruption) | Thread-safe for basic operations due to GIL |
| **Concurrent Map Type** | `sync.RWMutex` + `map[K]V` or `sync.Map` | `ConcurrentHashMap` (lock-free CAS + striped bucket locking) | Explicit `threading.Lock` |
| **Crash Severity** | Non-recoverable fatal abort | Catchable runtime exception | Stale reads or lock errors |
| **Race Detector** | Native compiler flag: `go test -race` | External tools (JCStress) | External debuggers |
| **Standard Utilities** | `maps.Clone`, `maps.DeleteFunc` | Streams / `Map.copyOf` | `dict.copy()` |

---

### K. Engineering Decisions

- **When to use `sync.RWMutex` + `map[K]V`:** 90% of concurrent map use cases. Provides full type-safety, minimal memory footprint, and high read concurrency.
- **When to use `sync.Map`:** Only when key sets are largely static (written once, read millions of times) or when goroutines operate on disjoint key sets.
- **When to use Sharded Maps:** High-write concurrent systems (>100,000 writes/sec) where a single mutex becomes a CPU bottleneck.
- **Always run `-race`:** Add `go test -race ./...` to your CI pipeline to catch latent map concurrency bugs before they hit production.

---

### L. Hands-on Exercises

Starter code and automated tests are initialized in `exercises/07-maps/lesson-04-concurrency-maps-pkg/main.go`:

1. **Exercise 1 (Beginner):** Implement `FilterByThreshold` with `maps.DeleteFunc` and `MergeAndClone` using `maps.Clone` and `maps.Copy`.
2. **Exercise 2 (Intermediate):** Implement `ConcurrentCounter` with `sync.RWMutex` and non-blocking snapshot isolation via `maps.Clone`.
3. **Exercise 3 (Advanced):** Implement `ShardedMap[V]` with 16 FNV-1a hashed shards to eliminate mutex contention across concurrent writers.

---

### M. Knowledge Verification

Please answer these 3 conceptual and code-reading questions:

1. **Failure Modes:** Why is a concurrent map read/write crash in Go non-recoverable with `recover()`? What engineering rationale led the Go authors to use `runtime.throw` instead of `panic`?
2. **`sync.Map` Trade-offs:** Why does the Go documentation advise against using `sync.Map` for general-purpose map access, recommending `sync.RWMutex` instead?
3. **Snapshot Isolation:** If a background worker goroutine iterates over a shared map holding `sync.RWMutex.RLock()`, how does this affect writer goroutines attempting to acquire `Lock()`? How does `maps.Clone` solve this?

---

### N. Summary

- Standard Go maps are **not thread-safe**; concurrent access triggers an immediate, unrecoverable fatal process abort.
- `sync.RWMutex` is the idiomatic synchronization wrapper for concurrent map access.
- `maps.Clone` enables **snapshot isolation**, allowing long iterations without starving writer goroutines.
- Sharded maps partition keys across independent mutexes to scale high-write workloads.
- The standard `maps` package (Go 1.21+) provides generic algorithms: `Clone`, `Copy`, `Equal`, and `DeleteFunc`.
- **Next Topic:** **Module 8: Structs and Composite Data Modeling** (`MOD-08-LES-01: Struct declarations, field initialization, zero values, and struct comparability`).

---

**Available Actions:**
- Reply with answers to **Knowledge Verification** and `REVIEW MY CODE` to evaluate exercise solutions.
- Or reply `SKIP_NEXT` to complete Module 7 and advance to **Module 8: Structs and Composite Data Modeling**.
- Or use `REVISIT_EXERCISE` / `REVISIT_EXERCISE_ALL` to return to earlier exercises from Modules 4, 5, 6, or 7.