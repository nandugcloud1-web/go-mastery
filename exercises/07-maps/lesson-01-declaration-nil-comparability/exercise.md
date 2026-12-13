# Exercise Set 7.1: Map Declaration, Nil Maps, and Key Comparability

## Objective
Master map initialization semantics, nil map defenses, composite comparable keys (structs and arrays), and engineering patterns for caching using non-comparable data.

---

### Exercise 1: Nil Map Defense & Lazy Initialization (Beginner)
**Problem**:
In configuration loaders and optional components, maps often start as uninitialized `nil` fields. Attempting to populate them causes fatal runtime panics.

**Requirements**:
Implement:
1. `SafeRead(m map[string]int, key string) int`:
   - Safely read `key` from `m`. Even if `m == nil`, it must return `0` without panicking.
2. `EnsureInitialized(m *map[string]int) bool`:
   - If `*m == nil`, initialize it with `make(map[string]int)` and return `true`.
   - If `*m != nil`, do nothing and return `false`.

---

### Exercise 2: Composite Keys with Structs and Fixed-Size Arrays (Intermediate)
**Problem**:
Network monitoring agents group latency metrics by multi-dimensional keys: IPv4 addresses, ports, and HTTP endpoints.

**Requirements**:
Implement a `NetworkTracker`:
1. Define `EndpointKey` struct with comparable fields: `Service string`, `Endpoint string`, `StatusCode int`.
2. Define a map inside `NetworkTracker`: `map[EndpointKey]int64`.
3. Define `IPKey`: `[4]byte` (IPv4) + `uint16` (port). Define a map for tracking bytes per host: `map[IPKey]int64`.
4. Implement methods:
   - `RecordEndpoint(key EndpointKey, count int64)`
   - `GetEndpointCount(key EndpointKey) int64`
   - `RecordHostTraffic(ip [4]byte, port uint16, bytes int64)`
   - `GetHostTraffic(ip [4]byte, port uint16) int64`

---

### Exercise 3: Caching with Non-Comparable Slice Keys (Advanced)
**Problem**:
A search query proxy caches results based on a list of query tags: `[]string{"category:books", "lang:en", "in_stock:true"}`. In Go, `map[[]string]string` is a compile-time error because slices are not comparable.

**Requirements**:
Implement `SliceCache`:
1. Implement `SerializeSliceKey(tokens []string) string`:
   - Deterministically joins tokens into a canonical comparable string key (delimited by a null byte `\x00` or sorted tokens).
2. Implement:
   - `Set(tokens []string, result string)`
   - `Get(tokens []string) (string, bool)`
3. Ensure that passing slices with the same elements in the exact same order retrieves the cached item.
