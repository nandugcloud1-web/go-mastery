### A. Lesson Identification
- **Module:** `Module 6: Strings, Unicode and Byte Processing`
- **Lesson ID:** `MOD-06-LES-04`
- **Topic:** String processing with `strings`, `bytes`, `strconv`, and `strings.Builder`
- **Difficulty Level:** Intermediate
- **Prerequisites:** `MOD-06-LES-01` (String immutability and header), `MOD-06-LES-03` (String/byte conversions & allocation costs)
- **Learning Objectives:**
  1. Master `strings.Builder` for $O(N)$ string accumulation and zero-copy string extraction.
  2. Avoid the $O(N^2)$ quadratic allocation penalty of `+` concatenation in loops.
  3. Understand the `noCopy` self-referential safety mechanism that prevents copying `strings.Builder` by value.
  4. Leverage standard library symmetry between the `strings` and `bytes` packages (`Trim`, `Split`, `Join`, `Contains`, `Clone`).
  5. Use `strconv` for high-performance, zero-reflection numeric and boolean conversions over `fmt.Sprintf`.

---

### B. Real-World Problem

Imagine a telemetry ingestion service receiving 500,000 metrics per second from microservices across a cluster. Each metric needs to be serialized into a wire format (like InfluxDB Line Protocol or Prometheus format):
`http_requests_total,method=POST,status=200 count=45000i,latency=14.20`

If an engineer formats this using `fmt.Sprintf` or `+` concatenation:
```go
out := metricName
for k, v := range tags {
    out += "," + k + "=" + v // O(N^2) memory churn!
}
out += " count=" + fmt.Sprintf("%d", count) + "i" // Reflection and boxing allocation!
```
At scale, this creates millions of ephemeral heap allocations per second, degrading CPU cache locality and sending GC pauses into tens of milliseconds.

By using `strings.Builder` with `Grow()` and `strconv`, the entire serialization executes with **exactly 1 heap allocation** and zero reflection overhead.

---

### C. Why the Concept Exists

1. **Why `strings.Builder` instead of `bytes.Buffer`?**
   Historically, Go developers used `bytes.Buffer` to accumulate strings. However, calling `buf.String()` on a `bytes.Buffer` copies the internal byte slice into a newly allocated string ($O(N)$ copy). `strings.Builder` was introduced in Go 1.10 specifically to eliminate this copy: its `.String()` method performs a zero-copy cast directly into a string header.
2. **Why `strings` and `bytes` symmetry?**
   Go avoids forcing you to convert `[]byte` to `string` just to search for a delimiter or strip whitespace. Almost every operation in `strings` has an exact equivalent in `bytes` (`strings.TrimSpace` vs `bytes.TrimSpace`).
3. **Why `strconv` instead of `fmt`?**
   `fmt.Sprintf` accepts `...any`, which boxes primitives onto the heap and parses format strings (`%d`, `%f`) via runtime reflection. `strconv` functions are compiled directly into assembly algorithms with zero reflection.

---

### D. Mental Model

#### The Concatenation Trap ($O(N^2)$ Churn)
```
Loop 1: "a" + "b"       -> Allocates 2 bytes ("ab")
Loop 2: "ab" + "c"      -> Allocates 3 bytes ("abc"), abandons "ab"
Loop 3: "abc" + "d"     -> Allocates 4 bytes ("abcd"), abandons "abc"
Total Memory Allocated: 2 + 3 + 4 + ... + N = O(N^2)
```

#### The `strings.Builder` Pattern ($O(N)$ Single Allocation)
```
1. Calculate total length: 64 bytes
2. sb.Grow(64)          -> Allocates 1 backing slice of 64 bytes on heap
3. sb.WriteString(...)  -> Appends in-place via slice append (0 new allocations)
4. sb.String()          -> Zero-copy returns 16-byte string header pointing to internal slice!
```

---

### E. Syntax and Language Rules

1. **`strings.Builder` API:**
   - `sb.WriteString(s string)`: Appends a string.
   - `sb.WriteByte(c byte)`: Appends a single byte.
   - `sb.WriteRune(r rune)`: Encodes and appends a UTF-8 rune.
   - `sb.Write(p []byte)`: Appends a byte slice.
   - `sb.Grow(n int)`: Pre-allocates buffer capacity for at least `n` additional bytes.
   - `sb.String()`: Materializes the string without copying memory.
   - `sb.Reset()`: Clears the accumulator for reuse.
2. **The `noCopy` Safety Invariant:**
   - `strings.Builder` contains an internal check (`addr *Builder`).
   - If a `strings.Builder` is passed by value (copied) after any write operation, subsequent calls **panic**: `strings: illegal use of non-zero Builder copied by value`.
   - **Rule:** Always pass `*strings.Builder` by pointer!
3. **`strings.Clone(s)` (Go 1.18+):**
   - Returns a fresh copy of `s` backed by a newly allocated byte array.
   - Solves the slice memory retention leak when retaining small substrings from massive buffers.
4. **`strconv` Rule:**
   - `strconv.Atoi(s)` and `strconv.ParseInt(...)` return an `error` if parsing fails; never ignore this error in production.

---

### F. Minimal Runnable Example

Available in the workspace at `lessons/06-strings-bytes/lesson-04-string-processing/main.go`:

```go
package main

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
)

func main() {
	// 1. Single-allocation string building
	var sb strings.Builder
	sb.Grow(32) // Pre-allocate
	sb.WriteString("Host: ")
	sb.WriteString("127.0.0.1:")
	sb.WriteString(strconv.Itoa(8080))

	fmt.Printf("Built string: %q\n", sb.String())

	// 2. Allocation verification
	allocs := testing.AllocsPerRun(1000, func() {
		var b strings.Builder
		b.Grow(32)
		b.WriteString("Host: ")
		b.WriteString("127.0.0.1:")
		b.WriteString(strconv.Itoa(8080))
		_ = b.String()
	})
	fmt.Printf("Allocations per operation: %.1f\n", allocs) // Exactly 1.0
}
```

Run command:
```powershell
go run lessons/06-strings-bytes/lesson-04-string-processing/main.go
```

Output:
```text
Built string: "Host: 127.0.0.1:8080"
Allocations per operation: 1.0
```

---

### G. Internal Execution

1. **How `sb.String()` achieves Zero-Copy:**
   Inside `strings.Builder`, the `String()` method is implemented essentially as:
   ```go
   func (b *Builder) String() string {
       return unsafe.String(unsafe.SliceData(b.buf), len(b.buf))
   }
   ```
   Because `b` owns `b.buf` and knows it will not mutate existing bytes after conversion, it directly casts the slice pointer into a string header.
2. **How `strings.Join` is implemented:**
   `strings.Join(elems, sep)` calculates `totalLen := sum(len(elem)) + (n-1)*len(sep)` first, calls `b.Grow(totalLen)`, appends each element, and returns `b.String()`. That is why `strings.Join` executes in exactly **1 heap allocation**.

---

### H. Practical Implementation

High-throughput, zero-reflection metrics formatter:

```go
package main

import (
	"strconv"
	"strings"
)

type Metric struct {
	Name    string
	Count   int64
	Latency float64
}

func (m Metric) Serialize() string {
	var sb strings.Builder
	// Pre-estimate size: name + delimiters + number widths
	sb.Grow(len(m.Name) + 40)

	sb.WriteString(m.Name)
	sb.WriteString(" count=")
	sb.WriteString(strconv.FormatInt(m.Count, 10))
	sb.WriteString("i,latency=")
	sb.WriteString(strconv.FormatFloat(m.Latency, 'f', 2, 64))

	return sb.String()
}
```

---

### I. Incorrect versus Correct Implementation

#### Anti-Pattern: Passing `strings.Builder` by Value
```go
// INCORRECT: strings.Builder copied by value!
func AppendHeader(b strings.Builder, key, val string) string {
    b.WriteString(key)
    b.WriteString(": ")
    b.WriteString(val)
    return b.String()
}

func main() {
    var sb strings.Builder
    sb.WriteString("HTTP/1.1 200 OK\r\n")
    _ = AppendHeader(sb, "Content-Type", "application/json") // PANIC at runtime!
}
```

#### Correct Implementation: Pass by Pointer
```go
// CORRECT: Always pass *strings.Builder by pointer
func AppendHeader(b *strings.Builder, key, val string) {
    b.WriteString(key)
    b.WriteString(": ")
    b.WriteString(val)
}
```

---

### J. Java and Python Comparison

| Feature | Go | Java | Python |
|---|---|---|---|
| **String Accumulator** | `strings.Builder` (zero-copy `.String()`, pre-allocation `.Grow()`) | `StringBuilder` (copies internal array on `.toString()` in modern JVMs) | `"".join(list)` (pre-calculates size) |
| **Pass-by-Value Semantics** | Struct value on stack (detected and panicked by `noCopy`) | Always heap object reference | Always heap object reference |
| **Number Parsing** | `strconv.ParseInt` (returns explicit error) | `Integer.parseInt` (throws `NumberFormatException`) | `int()` (raises `ValueError`) |
| **Formatting Overhead** | `strconv` has 0 reflection; `fmt.Sprintf` uses reflection | `String.format` uses reflection | `f-strings` compiled to `BUILD_STRING` bytecode |

---

### K. Engineering Decisions

- **Use `+` concatenation:** Only for single-line, compile-time constants or combining 2–3 variables outside loops.
- **Use `strings.Join`:** When concatenating an existing slice of strings with a delimiter (`strings.Join(parts, "/")`).
- **Use `strings.Builder`:** In any loop, stream, or dynamic document generation. Always call `.Grow()` if total capacity can be estimated.
- **Use `bytes.Buffer`:** When the output target is an `io.Writer` (e.g. streaming directly to an HTTP response or file) rather than extracting an in-memory `string`.
- **Use `strconv`:** For all numeric parsing and formatting in hot backend paths.

---

### L. Hands-on Exercises

Starter code and automated tests are initialized in `exercises/06-strings-bytes/lesson-04-string-processing/main.go`:

1. **Exercise 1 (Beginner):** Implement `BuildCSVRow(fields []string) string` with exact `sb.Grow()` pre-allocation to guarantee $\le 1.0$ heap allocation.
2. **Exercise 2 (Intermediate):** Implement `ParseQueryString(raw string) (map[string]string, error)` using `strings` package functions (`TrimPrefix`, `Split`, `Cut`, `ReplaceAll`).
3. **Exercise 3 (Advanced):** Implement `FormatMetric(name string, count int64, latency float64, tags map[string]string) string` producing sorted, formatted metric line protocols with zero-reflection `strconv` formatting.

---

### M. Knowledge Verification

Please answer these 3 conceptual and code-reading questions:

1. **Builder Internals:** Why does calling `sb.String()` on a `strings.Builder` perform zero heap allocations, whereas calling `buf.String()` on a `bytes.Buffer` duplicates memory?
2. **Safety Panic:** Why does Go deliberately trigger a runtime panic if you copy a `strings.Builder` by value after writing to it? What runtime bug is this protecting against?
3. **Memory Leaks:** If a function reads a 50MB log file into a string `logContent` and extracts a 10-byte transaction ID `txID := logContent[100:110]`, what happens to the 50MB in memory if `txID` is kept in a global map? How does `strings.Clone(txID)` solve this?

---

### N. Summary

- `strings.Builder` eliminates quadratic string concatenation churn; `.Grow()` achieves a single allocation.
- Never copy `strings.Builder` by value; always pass by pointer (`*strings.Builder`).
- `strings` and `bytes` packages provide complete, symmetric APIs for zero-conversion manipulation.
- Use `strings.Clone()` to release large backing strings held by small substrings.
- Prefer `strconv` over `fmt.Sprintf` for high-throughput numeric conversions.
- **Next Topic:** **Module 7: Maps** (`MOD-07-LES-01: Map declaration, initialization, nil maps, and key comparability constraints`).

---

**Available Actions:**
- Reply with answers to **Knowledge Verification** and `REVIEW MY CODE` to evaluate exercise solutions.
- Or reply `SKIP_NEXT` to complete Module 6 and advance to **Module 7: Maps**.
- Or use `REVISIT_EXERCISE` / `REVISIT_EXERCISE_ALL` to return to earlier exercises from Modules 4, 5, or 6.