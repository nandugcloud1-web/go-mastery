# Lesson 6.4: String Processing with `strings`, `bytes`, `strconv`, and `strings.Builder`

## 1. High-Performance Concatenation: `strings.Builder`

### Why `+` Concatenation in Loops is an Anti-Pattern
In Go, strings are immutable. Evaluating `s = s + item` in a loop of $N$ items creates an $O(N^2)$ quadratic allocation storm:
- Every iteration allocates a new string.
- All previously copied bytes are recopied into the new allocation.
- In a loop of 1,000 strings, $1,000$ intermediate string allocations are created and abandoned to the garbage collector.

### `strings.Builder` Design & Internals
`strings.Builder` was introduced in Go 1.10 as the standard, optimal accumulator for building strings:
- Accumulates bytes into an internal `[]byte` buffer.
- `Grow(n)` pre-allocates buffer capacity so only **1 single heap allocation** occurs for the entire build process.
- **Zero-Copy Extraction:** `sb.String()` returns the constructed `string` **without copying memory**! It uses an internal unsafe pointer conversion to construct the string header directly pointing to `sb`'s internal slice.

### The `noCopy` Value-Copy Trap
`strings.Builder` contains a self-referential pointer (`addr *Builder`).
If you copy a `strings.Builder` **by value** after calling any write method:
```go
var b1 strings.Builder
b1.WriteString("hello")
b2 := b1 // COPIED BY VALUE!
b2.WriteString(" world") // PANIC!
```
**Runtime Panic:** `strings: illegal use of non-zero Builder copied by value`.
**RULE:** Always pass `*strings.Builder` by pointer!

---

## 2. Standard Library Symmetry: `strings` vs. `bytes`

Go provides an almost 1-to-1 mirror between operations in the `strings` package and the `bytes` package:

| Operation | `strings` Package | `bytes` Package | Purpose |
|---|---|---|---|
| Prefix / Suffix | `strings.HasPrefix(s, p)` | `bytes.HasPrefix(b, p)` | Check beginning/ending |
| Trimming | `strings.TrimSpace(s)` | `bytes.TrimSpace(b)` | Remove whitespace |
| Strip Affixes | `strings.TrimPrefix(s, p)` | `bytes.TrimPrefix(b, p)` | Strip prefix if present |
| Substring Check | `strings.Contains(s, sub)` | `bytes.Contains(b, sub)` | Boyer-Moore-Horspool search |
| Splitting | `strings.Split(s, sep)` | `bytes.Split(b, sep)` | Split into slice |
| Joining | `strings.Join(slice, sep)` | `bytes.Join(slice, sep)` | Concatenate with separator |
| Replacement | `strings.ReplaceAll(s, o, n)` | `bytes.ReplaceAll(b, o, n)` | Global substring replacement |
| Memory Retention Fix | `strings.Clone(s)` | `bytes.Clone(b)` | Allocates independent copy |

### The Power of `strings.Clone(s)`
If you slice a tiny 4-byte token out of a 10MB HTTP response body (`token := largeBody[10:14]`), `token` holds a reference to the entire 10MB backing array, preventing it from being garbage collected.
Using `token := strings.Clone(largeBody[10:14])` allocates an independent 4-byte copy, allowing the 10MB body to be freed immediately.

---

## 3. High-Throughput Conversion: `strconv`

Never use `fmt.Sprintf` for high-throughput string conversions!
- `fmt.Sprintf("%d", n)` uses runtime reflection, parses the formatting format string at runtime, and boxes `n` into an `any` (`interface{}`), allocating heap memory.
- `strconv` provides zero-reflection, highly optimized assembly algorithms.

### Key `strconv` Functions
- **Integer Parsing:** `strconv.Atoi(s)` (ASCII to int), `strconv.ParseInt(s, base, bitSize)`.
- **Integer Formatting:** `strconv.Itoa(n)` (int to ASCII), `strconv.FormatInt(n, base)`.
- **Float Operations:** `strconv.ParseFloat(s, bitSize)`, `strconv.FormatFloat(f, 'f', prec, bitSize)`.
- **Zero-Allocation Buffer Appending:**
  ```go
  buf := make([]byte, 0, 64)
  buf = strconv.AppendInt(buf, 42, 10)     // Appends "42" without allocating!
  buf = strconv.AppendFloat(buf, 3.14, 'f', 2, 64)
  ```

---

## 4. Comparison: Go vs. Java vs. Python

| Capability | Go | Java | Python |
|---|---|---|---|
| **String Builder** | `strings.Builder` (zero-copy `.String()`, pre-allocation with `.Grow()`) | `StringBuilder` (copies internal buffer on `.toString()` in modern JVMs) | `''.join(list)` (pre-allocates total buffer) |
| **Value Copying** | Panics if copied by value | Objects always referenced on heap | Objects always referenced on heap |
| **Number Parsing** | `strconv.ParseInt(s, 10, 64)` returns explicit `error` | `Integer.parseInt(s)` throws `NumberFormatException` | `int(s)` raises `ValueError` |
| **Zero-Alloc Appending** | `strconv.AppendInt(dst, n, 10)` | Not available via standard library | Not available |
