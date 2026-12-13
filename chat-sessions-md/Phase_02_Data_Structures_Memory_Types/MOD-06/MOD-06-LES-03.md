### A. Lesson Identification
- **Module:** `Module 6: Strings, Unicode and Byte Processing`
- **Lesson ID:** `MOD-06-LES-03`
- **Topic:** String/byte-slice conversions, allocation costs, and zero-allocation techniques
- **Difficulty Level:** Advanced
- **Prerequisites:** `MOD-06-LES-01` (String immutability and 16-byte header), `MOD-05-LES-02` (Slice anatomy: 24-byte header)
- **Learning Objectives:**
  1. Understand why standard conversions `string(b)` and `[]byte(s)` perform memory copying and heap allocations.
  2. Leverage built-in compiler AST optimizations that eliminate allocations (e.g. `m[string(b)]` and `string(b) == "..."`).
  3. Master modern Go 1.20+ zero-allocation conversion primitives using `unsafe.String`, `unsafe.StringData`, `unsafe.Slice`, and `unsafe.SliceData`.
  4. Understand the dangers and undefined behavior of mutating the backing array of a zero-copy string.
  5. Measure and benchmark allocations programmatically using `testing.AllocsPerRun`.

---

### B. Real-World Problem

In high-throughput distributed systems (such as an API gateway, Kafka message consumer, or Redis proxy), network data arrives over TCP sockets as raw byte slices (`[]byte`).

However, routing tables, cache keys, and protobuf field models are keyed by `string`. If your gateway naively converts every incoming byte buffer into a string using `route := string(buf)`, Go allocates a brand-new byte array on the heap and copies every byte. At 100,000 requests per second, this generates gigabytes of heap garbage per minute, forcing the Go garbage collector into frequent GC cycles and spiking p99 tail latency.

How can high-performance Go services look up strings or extract fields with **zero memory allocations** without risking data corruption?

---

### C. Why the Concept Exists

1. **Why do standard conversions copy memory?**
   - A `string` is **strictly immutable**.
   - A `[]byte` slice is **mutable**.
   If `s := string(b)` shared the exact same memory without copying, any subsequent modification like `b[0] = 'X'` would mutate `s`. This would break the immutability invariant, corrupt concurrent goroutines, and wreck map hash tables. Hence, the language specification mandates a deep copy.
2. **Why provide zero-allocation alternatives?**
   Systems engineers often have read-only byte buffers (e.g., parsing a JSON key or checking a header token) that will be discarded before the next operation. Copying bytes that will only be inspected for 2 microseconds is pure waste. Go 1.20 introduced safe, GC-cooperative unsafe primitives to eliminate this overhead.

---

### D. Mental Model

#### 1. Standard Conversion `s := string(b)` (Deep Copy)
```
b ([]byte, mutable):
[Data: 0x1000] ---------> [ 'a' ][ 'b' ][ 'c' ] (Buffer in memory)
                             |
s (string, immutable):       | COPIED to new memory! (1 heap allocation)
[Data: 0x2000] ---------> [ 'a' ][ 'b' ][ 'c' ] (Independent copy)
```

#### 2. Modern Zero-Copy `unsafe.String` (Go 1.20+)
```
b ([]byte, mutable):
[Data: 0x1000] ---------> [ 'a' ][ 'b' ][ 'c' ] (Shared buffer in memory)
                             ^
zeroStr (string):            |
[Data: 0x1000] --------------+ (Points directly to b's data! 0 allocations)
```

---

### E. Syntax and Language Rules

1. **Standard Conversions:**
   - `s := string(b)`: Copies bytes from `b`. Allocates heap memory if `s` escapes.
   - `b := []byte(s)`: Copies bytes from `s` into a new slice.
2. **Compiler Optimization: `m[string(b)]`:**
   - The Go compiler recognizes `string(b)` inside a map index expression `m[string(b)]`.
   - It performs the hash calculation and key comparison directly on `b`'s bytes without allocating a temporary string on the heap!
3. **Go 1.20+ `unsafe` Primitives:**
   - `unsafe.String(ptr *byte, len int) string`: Constructs a string header from a pointer and length.
   - `unsafe.StringData(str string) *byte`: Retrieves the pointer to the underlying byte array of a string.
   - `unsafe.Slice(ptr *T, len int) []T`: Constructs a slice header from a pointer and length.
   - `unsafe.SliceData(slice []T) *T`: Retrieves the pointer to the underlying array of a slice.
4. **The Critical Invariant:**
   - You must **never** modify the underlying bytes of a string created via zero-copy while the string is reachable. Doing so is undefined behavior and breaks map lookups and concurrent goroutines.

---

### F. Minimal Runnable Example

Available in the workspace at `lessons/06-strings-bytes/lesson-03-conversions-allocations/main.go`:

```go
package main

import (
	"fmt"
	"testing"
	"unsafe"
)

func BytesToStringZeroCopy(b []byte) string {
	return unsafe.String(unsafe.SliceData(b), len(b))
}

func main() {
	buf := []byte("Gopher")

	// 1. Zero-copy string construction
	zeroStr := BytesToStringZeroCopy(buf)
	fmt.Printf("buf pointer:     %p\n", unsafe.SliceData(buf))
	fmt.Printf("zeroStr pointer: %p (Identical address!)\n", unsafe.StringData(zeroStr))

	// 2. Empirical allocation verification
	allocs := testing.AllocsPerRun(1000, func() {
		_ = BytesToStringZeroCopy(buf)
	})
	fmt.Printf("Allocations per operation: %.1f\n", allocs) // 0.0 allocs/op
}
```

Run command:
```powershell
go run lessons/06-strings-bytes/lesson-03-conversions-allocations/main.go
```

Output:
```text
buf pointer:     0x75326b00ba
zeroStr pointer: 0x75326b00ba (Identical address!)
Allocations per operation: 0.0
```

---

### G. Internal Execution

1. **Escape Analysis on Conversions:**
   When you do `s := string(b)`, the compiler checks if `s` escapes the stack frame.
   - If `s` does not escape (e.g. `println(string(b))`), the compiler may allocate the copy buffer directly on the stack ($O(1)$ fast bump-pointer).
   - If `s` escapes (returned, stored in a struct, passed to an interface like `fmt.Println`), the copy is allocated on the heap.
2. **Evolution of Zero-Copy in Go:**
   - **Go 1.0 – 1.19:** Engineers used `*(*string)(unsafe.Pointer(&b))` via `reflect.StringHeader`. This was dangerous because `reflect.StringHeader.Data` was a `uintptr`, which does not count as a live pointer to the Garbage Collector, occasionally causing premature collection if code was rearranged by the compiler.
   - **Go 1.20+:** `unsafe.String` and `unsafe.Slice` take real Go pointers (`*byte`), ensuring the Garbage Collector correctly tracks the lifetime of the underlying object.

---

### H. Practical Implementation

High-throughput router with zero-allocation byte slice lookups:

```go
package main

import (
	"fmt"
	"unsafe"
)

type Router struct {
	routes map[string]func() string
}

func (r *Router) Dispatch(pathBytes []byte) string {
	// Idiomatic zero-allocation map lookup
	// The Go compiler optimizes m[string(b)] so no heap allocation occurs!
	if handler, ok := r.routes[string(pathBytes)]; ok {
		return handler()
	}
	return "404 Not Found"
}

func (r *Router) FastLogPath(pathBytes []byte) {
	// For transient read-only logging inside the call:
	pathStr := unsafe.String(unsafe.SliceData(pathBytes), len(pathBytes))
	fmt.Printf("[AUDIT LOG] Handling request for: %s\n", pathStr)
}
```

---

### I. Incorrect versus Correct Implementation

#### Anti-Pattern: Mutating Backing Array After Zero-Copy
```go
// INCORRECT: Corrupting an immutable string and map state
func ProcessBuffer(buf []byte, cache map[string]int) {
    strKey := unsafe.String(unsafe.SliceData(buf), len(buf))
    cache[strKey] = 42

    // BUG: Reusing buf for the next network read!
    buf[0] = 'Z' 
    // Now strKey inside the map has been mutated to "Z..." without rehashing!
    // cache[strKey] will now fail or return corrupted hash bucket results!
}
```

#### Correct Implementation: Clone When Escaping Scope
```go
// CORRECT: Clone strings when they outlive the ephemeral buffer
import "strings"

func ProcessBufferSafe(buf []byte, cache map[string]int) {
    // If strKey must persist in a cache, create an independent copy
    strKey := string(buf) // or strings.Clone(zeroCopyStr)
    cache[strKey] = 42

    // Now buf can safely be recycled or mutated
    buf[0] = 'Z'
}
```

---

### J. Java and Python Comparison

| Dimension | Go | Java | Python 3 |
|---|---|---|---|
| **`[]byte` to `string`** | `string(b)` deep copies; `unsafe.String` zero copies | `new String(bytes, charset)` decodes & copies | `bytes.decode('utf-8')` decodes & copies |
| **`string` to `[]byte`** | `[]byte(s)` deep copies; `unsafe.Slice` zero copies | `s.getBytes(charset)` allocates & copies | `s.encode('utf-8')` allocates & copies |
| **Zero-Allocation Map Lookup** | Built-in compiler optimization: `m[string(b)]` | Requires custom `ByteArrayWrapper` with custom `.equals()`/`.hashCode()` | Requires custom dict or byte-based keys |
| **Memory Safety Boundary** | Explicit: requires `unsafe` package | Strictly impossible via standard JVM APIs | Requires C extensions / `ctypes` |

---

### K. Engineering Decisions

- **Use Standard Conversions (`string(b)` / `[]byte(s)`):**
  - In 99% of application code.
  - Whenever the resulting string or slice escapes into long-lived structs, caches, or background goroutines.
  - When safety and maintainability outweigh sub-microsecond latency gains.
- **Use Compiler Optimization (`m[string(b)]`):**
  - Always when checking if a byte slice exists in a string map or set.
- **Use `unsafe.String` / `unsafe.Slice`:**
  - In performance-critical hot paths (e.g. serialization, deserialization, network packet parsing, database drivers).
  - ONLY when the byte slice lifetime is strictly bounded to the function scope and is never mutated during or after use.

---

### L. Hands-on Exercises

Starter code and automated tests are initialized in `exercises/06-strings-bytes/lesson-03-conversions-allocations/main.go`:

1. **Exercise 1 (Beginner):** Implement `FastLookup(m map[string]int, keyBytes []byte) (val int, found bool)` leveraging the compiler's zero-allocation map indexing.
2. **Exercise 2 (Intermediate):** Implement `BytesToStringZeroAlloc(b []byte) string` and `StringToBytesZeroAlloc(s string) []byte` using Go 1.20+ `unsafe.String` and `unsafe.SliceData`.
3. **Exercise 3 (Advanced):** Implement `ParseHeaders(raw []byte, cloneStrings bool) map[string]string` demonstrating the defensive distinction between ephemeral zero-copy views and persistent cloned strings.

---

### M. Knowledge Verification

Please answer these 3 conceptual and code-reading questions:

1. **Memory Allocation:** Why does `s := string(b)` allocate heap memory when `s` escapes, but `val := m[string(b)]` does not allocate any heap memory?
2. **Predict the Bug:**
   ```go
   b := []byte("apple")
   s := unsafe.String(unsafe.SliceData(b), len(b))
   m := map[string]int{s: 100}
   b[0] = 'b'
   fmt.Println(m["apple"])
   fmt.Println(m["bpple"])
   ```
   What will the lookups print, and why does mutating `b` corrupt the map?
3. **Evolution of Go:** Why did the Go team introduce `unsafe.String` and `unsafe.Slice` in Go 1.20 instead of encouraging developers to continue using `reflect.StringHeader`?

---

### N. Summary

- Standard `string(b)` and `[]byte(s)` conversions copy data to protect string immutability.
- The compiler optimizes `m[string(b)]` to perform zero-allocation read-only lookups.
- Go 1.20+ provides `unsafe.String` and `unsafe.Slice` as official, GC-safe zero-copy converters.
- Modifying the backing memory of a zero-copy string violates language invariants and leads to corrupted data.
- **Next Topic:** `MOD-06-LES-04: String processing with strings, bytes, strconv, and strings.Builder`.

---

**Available Actions:**
- Reply with answers to **Knowledge Verification** and `REVIEW MY CODE` to evaluate exercise solutions.
- Or reply `SKIP_NEXT` to advance to **MOD-06-LES-04**.
- Or use `REVISIT_EXERCISE` / `REVISIT_EXERCISE_ALL` to return to earlier exercises from Modules 4, 5, or 6.