# Exercise Set 7.3: Iteration Non-Determinism, Runtime Hash Tables, and Memory Compaction

## Objective
Master deterministic map sorting patterns, implement canonical serializations immune to iteration randomization, and engineer self-compacting maps that solve the hash table memory retention trap.

---

### Exercise 1: Deterministic Key-Value Extraction (Beginner)
**Problem**:
Because map iteration is non-deterministic, generating configuration dumps or reports directly from a map produces varying output across test runs.

**Requirements**:
Implement `SortedKeysAndValues(m map[string]int) (sortedKeys []string, orderedValues []int)`:
1. Extract all keys from `m`.
2. Sort keys alphabetically using `slices.Sort(keys)`.
3. Construct `orderedValues` matching the sorted key sequence.
4. Return `(sortedKeys, orderedValues)`. If `len(m) == 0`, return empty slices.

---

### Exercise 2: Canonical Deterministic JSON Serializer (Intermediate)
**Problem**:
When generating digital signatures (HMAC) or content hashes (SHA-256) over API payloads, keys must appear in strict canonical alphabetical order. Standard `json.Marshal` on `map[string]string` is deterministic, but learning the manual pattern using `strings.Builder` is essential for custom protocols.

**Requirements**:
Implement `CanonicalJSON(payload map[string]string) string`:
1. If `len(payload) == 0`, return `"{}"`.
2. Extract and sort keys alphabetically.
3. Build the JSON string using `strings.Builder`:
   Format: `{"key1":"val1","key2":"val2"}` (no whitespace).
4. Ensure the output is strictly deterministic regardless of runtime map iteration order.

---

### Exercise 3: Self-Compacting Cache to Prevent Memory Leaks (Advanced)
**Problem**:
In high-throughput services, a cache experiences a surge of 1,000,000 entries. Over time, 95% of entries expire. Calling `delete()` removes the keys, but the Go runtime **never releases the bucket memory**.

**Requirements**:
Implement `CompactingCache`:
1. Define entry struct: `type CacheItem struct { Val string; ExpiresAt int64 }`.
2. Holds `store map[string]CacheItem`.
3. Implement `Set(key string, val string, expiresAt int64)`.
4. Implement `Get(key string, now int64) (string, bool)`: returns value if found and `ExpiresAt > now`.
5. Implement `PruneAndCompact(now int64) (prunedCount int, reallocated bool)`:
   - Identify all expired items (`ExpiresAt <= now`).
   - If expired items exceed 50% of `len(store)`:
     - Allocate a brand-new map with a capacity hint equal to the surviving items.
     - Copy surviving items to the new map.
     - Assign `c.store = newMap` to allow the Garbage Collector to reclaim old bucket memory.
     - Set `reallocated = true`.
   - Otherwise, simply call `delete(c.store, key)` on expired items and set `reallocated = false`.
   - Return `(prunedCount, reallocated)`.
