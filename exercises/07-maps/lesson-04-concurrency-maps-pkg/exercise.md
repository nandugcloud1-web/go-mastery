# Exercise Set 7.4: Map Concurrency Restrictions, Read/Write Race Detection, and the `maps` Package

## Objective
Master concurrent map synchronization using `sync.RWMutex`, learn snapshot isolation with `maps.Clone`, implement partition sharding to eliminate mutex contention, and utilize the standard `maps` generic package.

---

### Exercise 1: Standard `maps` Package Operations (Beginner)
**Problem**:
Write generic data manipulation helpers using Go 1.21+ `maps` package functions.

**Requirements**:
Implement:
1. `FilterByThreshold(m map[string]int, minVal int)`:
   - Use `maps.DeleteFunc` to remove in-place any keys whose value is strictly less than `minVal`.
2. `MergeAndClone(base, overrides map[string]int) map[string]int`:
   - Create a clone of `base` using `maps.Clone`.
   - Copy all entries from `overrides` into the clone using `maps.Copy`.
   - Ensure neither `base` nor `overrides` is mutated.
   - Return the combined map.

---

### Exercise 2: Thread-Safe Counter with Snapshot Isolation (Intermediate)
**Problem**:
A real-time metrics collector records event counts across dozens of worker goroutines and periodically exports all metrics to an external Prometheus scraper.

**Requirements**:
Implement `ConcurrentCounter`:
1. Guard an internal `map[string]int64` with a `sync.RWMutex`.
2. Implement `Incr(key string, delta int64)`: acquires write lock, increments count.
3. Implement `Get(key string) int64`: acquires read lock, returns count.
4. Implement `Snapshot() map[string]int64`:
   - Acquires read lock.
   - Uses `maps.Clone` to create a safe, independent copy.
   - Releases lock and returns the snapshot so callers can iterate without holding the mutex!

---

### Exercise 3: Sharded Partitioned Map (Advanced)
**Problem**:
At 500,000 concurrent operations per second, a single `sync.RWMutex` suffers from CPU cache-line bouncing and lock contention. A sharded map divides keys across $N$ independent sub-maps.

**Requirements**:
Implement `ShardedMap[V any]`:
1. Define 16 independent shards (`[16]*Shard[V]`), where each `Shard[V]` contains its own `sync.RWMutex` and `map[string]V`.
2. Implement a 32-bit FNV-1a hash function to route keys: `shardIdx = fnv1a(key) % 16`.
3. Implement:
   - `Set(key string, val V)`: locks only the designated shard.
   - `Get(key string) (V, bool)`: read-locks only the designated shard.
   - `Count() int`: locks all 16 shards, sums counts, and returns the total.
