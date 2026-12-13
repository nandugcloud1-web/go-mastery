# Exercise Set 6.1: String Immutability, Header Structure, and UTF-8 Validation

## Objective
Solidify your understanding of Go's string memory layout, immutability guarantees, UTF-8 encoding mechanics, and safety validation for untrusted payloads.

---

### Exercise 1: String Metrics & ASCII Fast-Path Detection (Beginner)
**Problem**:
In high-performance networking pipelines, detecting pure ASCII strings allows bypassing expensive UTF-8 decoders and regex engines.

**Requirements**:
Implement `InspectStringMetrics(s string) (byteCount int, runeCount int, isValidUTF8 bool, isASCII bool)`:
1. `byteCount`: Total bytes in `s` (using built-in `len()`).
2. `runeCount`: Total Unicode code points (using `utf8.RuneCountInString()`).
3. `isValidUTF8`: Whether `s` contains structurally valid UTF-8 (using `utf8.ValidString()`).
4. `isASCII`: Return `true` if and only if all bytes in `s` are ASCII (`<= 127`). If `s` is pure ASCII, `byteCount == runeCount` and every byte has its high bit cleared.

---

### Exercise 2: Untrusted Ingestion Sanitizer (Intermediate)
**Problem**:
An API gateway receives telemetry text from legacy devices. Occasionally, corrupt non-UTF-8 bytes (like lone `0xFF` or incomplete multi-byte sequences) arrive in strings.

**Requirements**:
Implement `SanitizeAndAudit(input string) (clean string, invalidCount int)`:
1. If `input` is completely valid UTF-8 (`utf8.ValidString(input)`), return `(input, 0)` immediately with zero allocations.
2. If `input` contains invalid UTF-8 bytes:
   - Traverse the string. Replace each invalid byte sequence with the Unicode replacement character `\uFFFD` (`utf8.RuneError`).
   - Track and return `invalidCount` (the number of invalid byte sequences detected).
   - Return the sanitized UTF-8 string.

---

### Exercise 3: Zero-Copy String Slicing & Header Verification (Advanced)
**Problem**:
High-throughput parsers rely on string sub-slicing `s[low:high]` because it guarantees $O(1)$ zero-copy memory reuse. Verify this invariant programmatically.

**Requirements**:
Implement `VerifyZeroCopySubSlice(parent string, low, high int) (sub string, isZeroCopy bool, err error)`:
1. Validate bounds: if `low < 0`, `high < low`, or `high > len(parent)`, return an `errors.New("bounds error")`.
2. Extract sub-slice: `sub = parent[low:high]`.
3. Verify memory sharing:
   - Using `unsafe.StringData(parent)` and `unsafe.StringData(sub)`, check if `unsafe.StringData(sub)` points directly to the `low` offset of `parent`'s backing array:
     `uintptr(unsafe.Pointer(unsafe.StringData(parent))) + uintptr(low) == uintptr(unsafe.Pointer(unsafe.StringData(sub)))`
   - If `len(sub) > 0`, this pointer comparison must be `true`.
4. Return `(sub, isZeroCopy, nil)`.
