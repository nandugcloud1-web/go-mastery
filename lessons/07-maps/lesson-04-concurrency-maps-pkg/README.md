# Lesson 7.4: Map Concurrency Restrictions, Read/Write Race Detection, and the `maps` Package

## 1. Why Go Maps are Not Thread-Safe

In Go, standard maps are **NOT safe for concurrent modification**.
- **Concurrent Reads:** Multiple goroutines reading simultaneously from a map is 100% safe.
- **Concurrent Read + Write OR Concurrent Write + Write:** Triggers a fatal runtime crash:
  ```
  fatal error: concurrent map read and map write
  fatal error: concurrent map writes
  ```

### The Fatal Non-Recoverable Crash
Unlike regular runtime panics (which can be caught with `recover()`), concurrent map violations call the internal runtime function `runtime.throw()`.
- **`recover()` CANNOT intercept it.**
- The entire operating system process crashes immediately and dumps a stack trace.

### Why Did Go Choose Not to Synchronize Maps by Default?
1. **Performance for Common Case:** The vast majority of map lookups in Go happen within a single goroutine (e.g. JSON decoders, local symbol tables, request parsers). Adding internal mutex locking to every map operation would penalize 95% of programs with unnecessary locking overhead.
2. **Explicit Concurrency Control:** When concurrency is required, different applications need different concurrency primitives (e.g. channel pipelines, `sync.RWMutex`, or sharded partition locks). Go prefers giving engineers the freedom to choose the optimal synchronization strategy.

### How the Runtime Detects Races:
Inside `runtime.hmap`, the `flags` field contains a bit:
- `hashWriting = 4`
When a goroutine writes or deletes, it sets `h.flags |= hashWriting`.
If another goroutine attempts to read or write while `hashWriting` is set, the runtime immediately throws a fatal error.

---

## 2. Synchronization Patterns

### Pattern 1: `sync.RWMutex` (The Standard Production Pattern)
When reads significantly outnumber writes:
```go
type SafeStore struct {
    mu    sync.RWMutex
    items map[string]string
}

func (s *SafeStore) Get(key string) (string, bool) {
    s.mu.RLock()
    defer s.mu.RUnlock()
    val, ok := s.items[key]
    return val, ok
}

func (s *SafeStore) Set(key, val string) {
    s.mu.Lock()
    defer s.mu.Unlock()
    s.items[key] = val
}
```

### Pattern 2: `sync.Map` (Standard Library Specialized Cache)
`sync.Map` is an alternative built-in concurrent map type. However, it is optimized only for two specific scenarios:
1. When an entry for a given key is **written once but read many times** (stable caches).
2. When multiple goroutines read, write, and overwrite entries for **disjoint sets of keys**.
For general-purpose concurrent map usage, `sync.RWMutex` with a standard map is faster, type-safe, and consumes less memory.

### Pattern 3: Sharded / Partitioned Maps (High-Throughput Write Scaling)
When lock contention on a single mutex becomes a bottleneck (thousands of concurrent writes):
- Divide the key space into $N$ shards (e.g. 32 or 64 shards).
- Hash the key to determine which shard owns it: `shardIndex = hash(key) % N`.
- Lock only the specific shard's mutex during read/write.

---

## 3. Detecting Data Races with `-race`

The Go toolchain includes an integrated ThreadSanitizer race detector.
Always run tests and benchmarks with the race detector enabled during development and CI/CD:
```powershell
go test -race ./...
go run -race main.go
```
The race detector instruments all memory reads and writes, detecting unsynchronized concurrent access even if the fatal `concurrent map writes` crash didn't trigger during that specific execution run.

---

## 4. The Standard Library `maps` Package (Go 1.21+)

Go 1.21 introduced the generic `maps` package, providing utility algorithms for maps without third-party libraries:

### 1. `maps.Clone(m)`
Creates a shallow copy of a map:
```go
orig := map[string]int{"a": 1, "b": 2}
clone := maps.Clone(orig)
```
- Returns a new map with identical keys and values.
- If `orig == nil`, returns `nil`.

### 2. `maps.Copy(dst, src)`
Copies all key/value pairs from `src` into `dst`:
```go
maps.Copy(dst, src) // Overwrites existing keys in dst!
```

### 3. `maps.Equal(m1, m2)` and `maps.EqualFunc(m1, m2, eq)`
Compares two maps for equality:
```go
maps.Equal(m1, m2) // Checks len and compares all keys and values with '=='
```
`maps.EqualFunc` allows custom comparison logic (e.g. case-insensitive string comparison or comparing structs containing slices).

### 4. `maps.DeleteFunc(m, del)`
Deletes entries in-place based on a predicate function:
```go
// Remove all inactive users
maps.DeleteFunc(users, func(id string, u User) bool {
    return !u.IsActive
})
```

---

## 5. Comparison: Go vs. Java vs. Python

| Dimension | Go | Java | Python |
|---|---|---|---|
| **Default Map Thread-Safety** | Not thread-safe (fatal process crash on race) | Not thread-safe (`ConcurrentModificationException` or silent corruption) | Thread-safe for atomic ops due to GIL (but logical races exist) |
| **Concurrent Map Primitive** | `sync.RWMutex` + `map[K]V` or `sync.Map` | `ConcurrentHashMap<K, V>` (lock-free CAS + bucket locks) | Thread locks / `threading.Lock` |
| **Crash Severity** | Non-recoverable fatal crash (`runtime.throw`) | Exception thrown (catchable) | Exception or stale read |
| **Built-in Race Detector** | Native compiler flag: `go run -race` | Requires external tools (JCStress, ThreadSanitizer) | Not natively integrated into CPython |
| **Map Utilities** | Generic standard package: `maps.Clone`, `maps.DeleteFunc` | `Map.copyOf()`, Streams API | `dict.copy()`, dictionary comprehensions |
