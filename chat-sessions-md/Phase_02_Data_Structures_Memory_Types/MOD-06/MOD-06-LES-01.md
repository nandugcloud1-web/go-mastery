### A. Lesson Identification
- **Module:** `Module 6: Strings, Unicode and Byte Processing`
- **Lesson ID:** `MOD-06-LES-01`
- **Topic:** String immutability, header structure, UTF-8 encoding, and UTF-8 validation
- **Difficulty Level:** Intermediate
- **Prerequisites:** `MOD-02-LES-05` (Characters & memory: byte, rune), `MOD-05-LES-02` (Slice anatomy: slice header Data, Len, Cap)
- **Learning Objectives:**
  1. Master the internal 16-byte `stringHeader` (`Data unsafe.Pointer`, `Len int`) on 64-bit systems.
  2. Understand why strings have zero capacity (`Cap`) and how immutability guarantees lock-free cross-goroutine safety.
  3. Master UTF-8 variable-length byte layout (1 to 4 bytes per code point).
  4. Understand why `len(s)` returns raw bytes and how to safely count runes with `utf8.RuneCountInString`.
  5. Validate and sanitize untrusted, corrupted byte streams entering Go programs using the `unicode/utf8` package.

---

### B. Real-World Problem

Imagine designing a high-throughput API gateway or financial message parser that handles 100,000 JSON or FIX payloads per second across hundreds of worker goroutines.

In languages where strings copy memory on sub-string slicing (like modern Java or Python), parsing headers, tokens, or IDs produces massive allocation churn, leading to aggressive Garbage Collector stop-the-world pauses. Furthermore, external clients frequently send malformed byte sequences (truncated UTF-8 or corrupted legacy encodings) over TCP sockets. If your system assumes strings are arrays of uniform characters, attempting to slice or index multi-byte Unicode strings will split characters in half, generating corrupted text, database errors, or panics.

Go solves this with two foundational designs:
1. **Immutable string headers (16 bytes)** that enable zero-copy sub-slicing ($O(1)$ time and 0 heap allocations).
2. **Native UTF-8 byte orientation**, decoupling raw storage bytes from Unicode code points (runes).

---

### C. Why the Concept Exists

1. **Why are strings immutable in Go?**
   If strings could be mutated in-place, passing a string to another goroutine would require a full copy or a mutex lock to avoid data races. Immutability makes strings naturally thread-safe and allows string constants to reside in read-only memory (`.rodata`).
2. **Why does string have no `cap` field?**
   Unlike a slice (which has `Data`, `Len`, `Cap`), strings can never be appended to in-place or grown dynamically. Omitting `Cap` saves 8 bytes on every string instance in memory (16 bytes vs. 24 bytes).
3. **Why UTF-8 by default?**
   UTF-8 was co-created by Ken Thompson and Rob Pike (the creators of Go). It is backwards-compatible with ASCII, endian-neutral, self-synchronizing, and avoids the 2x memory waste of UTF-16 for ASCII-heavy protocols.

---

### D. Mental Model

A Go string is a **read-only view over a sequence of bytes**.

```
String Value in Stack Frame (16 bytes)
+-----------------------+-----------------------+
|  Data (8 bytes)       |  Len (8 bytes)        |
+-----------+-----------+-----------------------+
            |
            v
Backing Byte Array (read-only in .rodata or heap):
+----+----+----+----+----+----+----+------+------+------+------+------+------+------+
| 'H'| 'e'| 'l'| 'l'| 'o'| ','| ' '| 0xE4 | 0xB8 | 0x96 | 0xE7 | 0x95 | 0x8C | '!'  |
+----+----+----+----+----+----+----+------+------+------+------+------+------+------+
  0    1    2    3    4    5    6    7      8      9     10     11     12    13
|<---------- ASCII (1B each) ------>|<-- '世' (3B) ------>|<-- '界' (3B) ------>|
```

When you slice a string:
```go
sub := orig[0:5] // "Hello"
```
Go creates a brand-new 16-byte header whose `Data` pointer points to the exact same memory address as `orig`, with `Len = 5`. **Zero bytes are copied. Zero memory is allocated.**

---

### E. Syntax and Language Rules

1. **String Literal Types:**
   - Interpreted string literals: `"Hello\nWorld"` (supports escape sequences like `\n`, `\t`, `\xHH`, `\uXXXX`).
   - Raw string literals: `` `C:\Users\data\file.txt` `` (enclosed in backticks; ignores escape characters, can span multiple lines, retains carriage returns).
2. **Byte Indexing Rule:**
   - `s[i]` accesses the $i$-th **byte** (`uint8`), NOT the $i$-th character:
     ```go
     s := "世界"
     fmt.Println(s[0]) // Prints 228 (0xE4, the first byte of '世'), NOT '世'
     ```
3. **Immutability Invariant:**
   - Attempting `s[0] = 'h'` is a **compile-time error**: `cannot assign to s[0]`.
4. **UTF-8 Code Point (Rune) Lengths:**
   - 1 byte: Standard 7-bit ASCII (`0x00` – `0x7F`).
   - 2 bytes: Latin, Greek, Hebrew, Arabic (`0x80` – `0x7FF`).
   - 3 bytes: Chinese, Japanese, Korean, Devanagari (`0x800` – `0xFFFF`).
   - 4 bytes: Emojis, mathematical symbols, historic scripts (`0x10000` – `0x10FFFF`).
5. **Length Calculation:**
   - `len(s)`: Built-in function, evaluates in $O(1)$ time by reading `Len` from the string header. It measures **bytes**.
   - `utf8.RuneCountInString(s)`: Traverses the string in $O(N)$ time, validating and counting individual Unicode runes.

---

### F. Minimal Runnable Example

Available in the workspace at `lessons/06-strings-bytes/lesson-01-immutability-utf8/main.go`:

```go
package main

import (
	"fmt"
	"unicode/utf8"
	"unsafe"
)

type stringHeader struct {
	Data unsafe.Pointer
	Len  int
}

func main() {
	orig := "Hello, 世界 🚀"
	hdr := (*stringHeader)(unsafe.Pointer(&orig))

	fmt.Printf("String: %q\n", orig)
	fmt.Printf("Sizeof string: %d bytes\n", unsafe.Sizeof(orig)) // 16 bytes
	fmt.Printf("Data pointer:  %p\n", hdr.Data)
	fmt.Printf("Byte length:   %d bytes (len())\n", len(orig))
	fmt.Printf("Rune length:   %d runes (RuneCount)\n", utf8.RuneCountInString(orig))

	// Zero-copy sub-slicing
	sub := orig[0:5] // "Hello"
	subHdr := (*stringHeader)(unsafe.Pointer(&sub))
	fmt.Printf("Sub-string:    %q\n", sub)
	fmt.Printf("Sub pointer:   %p (Same address: %t)\n", subHdr.Data, hdr.Data == subHdr.Data)
}
```

Run command:
```powershell
go run lessons/06-strings-bytes/lesson-01-immutability-utf8/main.go
```

Output:
```text
String: "Hello, 世界 🚀"
Sizeof string: 16 bytes
Data pointer:  0x7ff6c01ba9cc
Byte length:   18 bytes (len())
Rune length:   10 runes (RuneCount)
Sub-string:    "Hello"
Sub pointer:   0x7ff6c01ba9cc (Same address: true)
```

---

### G. Internal Execution

1. **Compiler Optimization for String Slicing:**
   When you write `sub := s[2:8]`, the Go compiler produces 2 machine instructions on x86-64 / ARM64:
   - Add `2` to the base data pointer register.
   - Set the length register to `6` ($8 - 2$).
   No heap allocation or GC tracking is triggered.
2. **String Constants in Binaries:**
   String constants defined in code (e.g. `"Hello, 世界"`) are compiled directly into the binary's read-only data segment (`.rodata`). Their `Data` pointer points directly to static memory, living for the entire process duration.
3. **Invalid UTF-8 Representation:**
   The Go language specification does *not* mandate that strings must be valid UTF-8. A string is permitted to hold arbitrary binary bytes. If an invalid UTF-8 byte is decoded (e.g. via `for range` or `utf8.DecodeRuneInString`), the runtime substitutes `utf8.RuneError` (`\uFFFD`, replacement character ``) and consumes 1 byte.

---

### H. Practical Implementation

Ingesting untrusted external payloads and verifying UTF-8 integrity:

```go
package main

import (
	"errors"
	"fmt"
	"unicode/utf8"
)

func ProcessUserPayload(raw string) (string, error) {
	// Fast validation before passing to internal pipelines
	if !utf8.ValidString(raw) {
		return "", errors.New("security error: payload contains malformed UTF-8 byte sequences")
	}

	// Fast ASCII-check optimization
	if len(raw) == utf8.RuneCountInString(raw) {
		// Pure ASCII payload: fast-path processing
		return raw, nil
	}

	// Multi-byte Unicode payload
	return raw, nil
}
```

---

### I. Incorrect versus Correct Implementation

#### Anti-Pattern: Truncating Strings by Byte Index
```go
// INCORRECT: Blindly truncating multi-byte strings by byte slicing
func TruncateTo10(s string) string {
    if len(s) > 10 {
        return s[:10] // DANGER: Can split a 3-byte or 4-byte UTF-8 character mid-sequence!
    }
    return s
}
// Truncating "Hello 🚀 World" at byte 9 splits '🚀' (0xF0 0x9F 0x9A 0x80) into an invalid sequence!
```

#### Correct Implementation: Rune-Aware or Validated Truncation
```go
// CORRECT: Truncate by counting runes to respect character boundaries
func TruncateTo10Runes(s string) string {
    runes := []rune(s)
    if len(runes) > 10 {
        return string(runes[:10])
    }
    return s
}
```

---

### J. Java and Python Comparison

| Feature | Go | Java (`String`) | Python 3 (`str`) |
|---|---|---|---|
| **Underlying Representation** | Raw UTF-8 bytes | UTF-16 code units (or Compact Strings Latin-1/UTF-16 `byte[]` in Java 9+) | Variable-width Unicode buffer (PEP 393: 1, 2, or 4 bytes per code point) |
| **Header Overhead** | 16 bytes value type (`Data`, `Len`) | 24+ bytes object header + reference on heap | 48 to 80 bytes `PyASCIIObject` / `PyCompactUnicodeObject` |
| **Sub-string Slicing** | $O(1)$ zero-copy, zero-allocation | $O(N)$ copies byte array since Java 7u6 | $O(N)$ memory copy ($O(N)$ allocation) |
| **Indexing (`s[i]`)** | Returns $i$-th **byte** (`byte`/`uint8`) | `charAt(i)` returns UTF-16 code unit | Returns 1-character Unicode string |
| **`len(s)`** | Number of **bytes** | Number of UTF-16 code units | Number of Unicode code points |

---

### K. Engineering Decisions

- **When to use `len(s)`:** When calculating memory sizes, HTTP `Content-Length`, network packet buffer boundaries, or when string is guaranteed pure ASCII.
- **When to use `utf8.RuneCountInString(s)`:** When calculating UI display widths, character count limits (e.g. database column constraints for text), or human-readable length.
- **When to use `utf8.ValidString(s)`:** Always when accepting strings from untrusted network endpoints, external files, or legacy database drivers before persisting or decoding.

---

### L. Hands-on Exercises

Starter code and automated tests are initialized in `exercises/06-strings-bytes/lesson-01-immutability-utf8/main.go`:

1. **Exercise 1 (Beginner):** Implement `InspectStringMetrics(s string) (byteCount int, runeCount int, isValidUTF8 bool, isASCII bool)`.
2. **Exercise 2 (Intermediate):** Implement `SanitizeAndAudit(input string) (clean string, invalidCount int)` to sanitize malformed UTF-8 inputs with `\uFFFD`.
3. **Exercise 3 (Advanced):** Implement `VerifyZeroCopySubSlice(parent string, low, high int) (sub string, isZeroCopy bool, err error)` verifying shared backing pointer addresses via `unsafe.StringData`.

---

### M. Knowledge Verification

Please answer these 3 conceptual and code-reading questions:

1. **Memory & Slicing:** A Go string is sliced: `sub := s[10:50]`. How many bytes of heap memory does this operation allocate? Why?
2. **Predict the Output:**
   ```go
   msg := "Go 🚀"
   fmt.Println(len(msg))
   fmt.Println(utf8.RuneCountInString(msg))
   fmt.Printf("%c\n", msg[len(msg)-1])
   ```
   What does each line print, and why does the third line not print `🚀`?
3. **Validation & Security:** Why does Go allow a `string` variable to contain invalid UTF-8 byte sequences instead of rejecting them at assignment or compilation time?

---

### N. Summary

- Go strings are **16-byte value types** containing a pointer to a read-only backing byte array and a byte count (`Len`).
- Immutability guarantees zero-copy slicing ($O(1)$) and lock-free thread safety.
- `len(s)` returns **bytes**, while `utf8.RuneCountInString(s)` returns **runes**.
- Never assume external strings are valid UTF-8: validate with `utf8.ValidString`.
- **Next Topic:** `MOD-06-LES-02: Bytes vs. runes vs. grapheme clusters; indexing vs. ranging over strings`.

---

**Available Actions:**
- Reply with answers to the **Knowledge Verification** questions and `REVIEW MY CODE` to solve the exercises.
- Or reply `SKIP_NEXT` to advance to **MOD-06-LES-02**.
- Or use `REVISIT_EXERCISE` / `REVISIT_EXERCISE_ALL` to address skipped exercises from Modules 4 and 5.