# Lesson 6.3: String/Byte-Slice Conversions, Allocation Costs, and Zero-Allocation Techniques

## 1. Why Standard Conversions Copy Memory

In Go:
- A `string` is strictly **immutable** (16-byte header: `Data`, `Len`).
- A `[]byte` slice is **mutable** (24-byte header: `Data`, `Len`, `Cap`).

Because of this fundamental difference in mutability contracts:
1. `s := string(b)`: Allocates a new backing byte array and copies all bytes from `b`. If it didn't copy, modifying `b[0] = 'X'` later would mutate the "immutable" string `s`!
2. `b := []byte(s)`: Allocates a new slice and copies all bytes from `s`. If it didn't copy, the caller could mutate the bytes backing `s`.

```
Standard Conversion s := string(b)
b ([]byte, mutable):
[Data pointer] --------> [ 0x61 ][ 0x62 ][ 0x63 ]  (Heap/Stack buffer)
                            ^
s (string, immutable):      |  COPIED (New Allocation)
[Data pointer] --------> [ 0x61 ][ 0x62 ][ 0x63 ]  (Independent copy)
```

In high-throughput microservices (e.g. decoding millions of JSON tokens, Kafka messages, or HTTP headers), performing millions of string copies generates substantial GC allocation overhead.

---

## 2. Compiler Optimization: Zero-Allocation Idioms

The Go compiler contains specific AST pattern-matching optimizations where standard conversions do **NOT** allocate:

### A. Map Key Lookup with Byte Slice
```go
m := make(map[string]int)
var b []byte = ...

// The compiler recognizes this pattern and performs a ZERO-ALLOCATION read-only lookup!
val, exists := m[string(b)] 
```
The compiler verifies that `string(b)` is only evaluated as a temporary key during the lookup and does not escape. It reads directly from `b`'s backing array without allocating heap memory.

### B. String Comparison
```go
if string(b) == "Bearer" { // 0 allocations in modern Go!
    // ...
}
```

---

## 3. Modern Zero-Allocation Techniques (Go 1.20+)

Historically, Go developers used hacky unsafe pointer casts with `reflect.StringHeader` and `reflect.SliceHeader`. In Go 1.20, the Go team introduced official, compiler-blessed, type-safe primitives in the `unsafe` package:

### 1. Converting `[]byte` to `string` (0 Allocations)
```go
import "unsafe"

func BytesToString(b []byte) string {
    return unsafe.String(unsafe.SliceData(b), len(b))
}
```
- `unsafe.SliceData(b)` returns `*byte` pointing to the first element (or nil if empty).
- `unsafe.String(ptr, len)` constructs a 16-byte string header pointing directly to `b`'s backing array.
- **Cost:** Exactly 0 allocations, $O(1)$ time.

### 2. Converting `string` to `[]byte` (0 Allocations)
```go
func StringToBytes(s string) []byte {
    return unsafe.Slice(unsafe.StringData(s), len(s))
}
```
- `unsafe.StringData(s)` returns `*byte` pointing to the string's backing bytes.
- `unsafe.Slice(ptr, len)` constructs a 24-byte slice header (`Len=len`, `Cap=len`).
- **Cost:** Exactly 0 allocations, $O(1)$ time.

---

## 4. The Mutation Hazard & Safety Invariants

### ⚠️ DANGER: Violating Immutability
If you convert `b` to `s` using `unsafe.String` and subsequently modify `b`:
```go
b := []byte("hello")
s := BytesToString(b)
b[0] = 'H' // DISASTER: 's' now reads "Hello"!
```

### The Production Hazards:
1. **Corrupted Map Invariants:** If `s` was inserted into a `map[string]T`, mutating `b` changes the string under the map's hood without rehashing, causing subsequent lookups to fail or corrupting the map bucket.
2. **Data Races:** If `s` is shared across goroutines while another goroutine writes to `b`, the Go race detector (`-race`) will flag a data race.
3. **Segmentation Faults:** If `s` was created from a string constant in `.rodata` (read-only memory) and cast to `[]byte`, attempting `b[0] = 'X'` will cause an OS-level segmentation fault (SIGSEGV / Access Violation).

### 🛡️ Production Rule:
Only use zero-copy conversions when:
- The byte slice is **ephemeral** and never modified after the conversion.
- The string is used purely for read-only transient parsing (e.g. hashing, regex matching, or validator inspection) within the same function scope.
- When in doubt, prefer standard `string(b)` for safety!
