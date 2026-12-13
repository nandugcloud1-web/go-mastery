# Exercise Set 6.3: String/Byte Conversions, Allocation Costs, and Zero-Allocation Techniques

## Objective
Master standard memory-copying conversions, compiler-level map lookup optimizations, and Go 1.20+ zero-allocation unsafe conversion primitives.

---

### Exercise 1: Zero-Allocation Map Lookup with Byte Slices (Beginner)
**Problem**:
High-performance network services process raw byte buffers off TCP sockets, but configuration and routing tables are keyed by `string`. Naive conversions like `strKey := string(rawKey)` allocate memory for every single packet.

**Requirements**:
Implement `FastLookup(m map[string]int, keyBytes []byte) (val int, found bool)`:
1. Lookup `keyBytes` in `m` using the Go compiler's built-in zero-allocation idiom `m[string(b)]`.
2. Do not allocate any heap memory.
3. Return the value and boolean found status.

---

### Exercise 2: Idiomatic Go 1.20+ Zero-Copy Conversions (Intermediate)
**Problem**:
Build production-grade zero-allocation converters using the modern `unsafe` package primitives without using deprecated `reflect.SliceHeader` or `reflect.StringHeader`.

**Requirements**:
Implement:
1. `BytesToStringZeroAlloc(b []byte) string`:
   - Use `unsafe.String` and `unsafe.SliceData`.
   - If `len(b) == 0`, return `""`.
2. `StringToBytesZeroAlloc(s string) []byte`:
   - Use `unsafe.Slice` and `unsafe.StringData`.
   - If `len(s) == 0`, return `nil` or an empty slice.
3. Both functions must execute with strictly `0.0` allocations per operation, verified via `testing.AllocsPerRun`.

---

### Exercise 3: Defensive Buffer Lifecycles & Header Parsing (Advanced)
**Problem**:
In a network proxy, an HTTP header parser processes reusable ring-buffers. If you store zero-copy strings into a long-lived cache, the next incoming request that overwrites the ring-buffer will silently corrupt the cached strings!

**Requirements**:
Implement `ParseHeaders(raw []byte, cloneStrings bool) map[string]string`:
1. Parse lines delimited by `\r\n` (or `\n`) formatted as `Key: Value`.
2. Trim leading/trailing whitespace around keys and values.
3. If `cloneStrings` is `false`: use zero-copy conversions (`BytesToStringZeroAlloc`) for maximum throughput in ephemeral, single-turn requests.
4. If `cloneStrings` is `true`: use `string(key)` and `string(val)` (or `strings.Clone`) to create independent heap allocations safe for caching.
5. Demonstrate that mutating the input `raw` buffer after parsing alters the map values when `cloneStrings == false`, but leaves them untouched when `cloneStrings == true`.
