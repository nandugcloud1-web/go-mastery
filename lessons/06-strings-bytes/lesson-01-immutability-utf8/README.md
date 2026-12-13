# Lesson 6.1: String Immutability, Header Structure, UTF-8 Encoding, and Validation

## Concept Overview

In Go, a `string` is a **read-only sequence of arbitrary bytes**.

Unlike many languages where strings are arrays of 16-bit or 32-bit characters, Go strings are inherently byte-oriented at the language specification level. By strong convention and standard library design, Go source code and text strings are encoded using **UTF-8**.

### 1. Internal Memory Representation: The 16-Byte String Header

Under the hood on a 64-bit architecture, a Go string is a lightweight 2-word (16 bytes) value type consisting of:
1. `Data unsafe.Pointer` (8 bytes): A pointer to the first byte in the backing byte array.
2. `Len int` (8 bytes): The number of **bytes** in the string.

```
String Value (16 bytes)
+-----------------------+-----------------------+
|  Data (8 bytes)       |  Len (8 bytes)        |
+-----------+-----------+-----------------------+
            |
            v
Backing Byte Array (read-only in .rodata or heap):
['H', 'e', 'l', 'l', 'o', ',', ' ', 0xE4, 0xB8, 0x96, 0xE7, 0x95, 0x8C]
```

#### Why Strings Have No `Cap` (Capacity)
Notice the difference between a slice header (24 bytes: `Data`, `Len`, `Cap`) and a string header (16 bytes: `Data`, `Len`). Because strings are strictly immutable:
- A string cannot be dynamically grown or modified in-place.
- It will never be appended to directly.
- Therefore, tracking capacity is unnecessary overhead.

### 2. Immutability Guarantees

Once created, the bytes backing a Go string can **never be modified**:
```go
s := "hello"
s[0] = 'H' // COMPILE ERROR: cannot assign to s[0]
```

#### Architectural Advantages of Immutability:
- **Thread Safety**: Any string can be shared across arbitrary goroutines concurrently without mutexes, read-locks, or synchronization.
- **Zero-Copy Slicing**: Slicing a string `sub := s[0:5]` does NOT copy the underlying byte data! It merely constructs a new 16-byte header pointing to the same backing byte array offset with a smaller `Len`. This is an $O(1)$ operation that allocates 0 bytes of memory.
- **Map Keys**: Because strings cannot mutate, their hash code remains stable across the lifetime of the program.

### 3. UTF-8 Encoding Essentials

UTF-8 is a variable-length encoding system designed by Ken Thompson and Rob Pike (the creators of Go and Unix):
- **ASCII characters (U+0000 to U+007F)**: Occupy exactly **1 byte** (high bit `0`).
- **Latin/Cyrillic/Greek/Hebrew/Arabic (U+0080 to U+07FF)**: Occupy **2 bytes**.
- **Asian scripts (CJK), math symbols (U+0800 to U+FFFF)**: Occupy **3 bytes**.
- **Emojis and historic scripts (U+10000 to U+10FFFF)**: Occupy **4 bytes**.

#### Critical Rule: `len(s)` Returns Bytes, Not Characters
```go
s := "Café"
fmt.Println(len(s)) // 5 (not 4! 'é' takes 2 bytes: 0xC3 0xA9)

emoji := "🚀"
fmt.Println(len(emoji)) // 4 bytes!
```
To count Unicode code points (runes), use the standard library:
```go
utf8.RuneCountInString("Café") // Returns 4
```

### 4. UTF-8 Validation

While Go strings usually contain UTF-8, the language specification allows a string to hold *arbitrary byte sequences*, including invalid UTF-8.
When reading untrusted input from network sockets, disks, or foreign systems, always validate:
```go
import "unicode/utf8"

if !utf8.ValidString(untrustedInput) {
    // Reject or sanitize corrupted bytes
}
```
When iterating over malformed UTF-8 with `range`, Go decodes any invalid byte sequence as the Unicode replacement character `utf8.RuneError` (`\uFFFD`, printed as ).

---

## Comparison: Go vs. Java vs. Python

| Dimension | Go | Java (`java.lang.String`) | Python 3 (`str`) |
|---|---|---|---|
| **Underlying Representation** | Read-only UTF-8 byte sequence (`16-byte` header) | UTF-16 code units or Compact Strings (Latin-1/UTF-16 `byte[]` + coder byte) | Flexible String Representation (PEP 393: 1, 2, or 4 bytes per code point) |
| **Header Size** | 16 bytes (flat value type on stack) | 24+ bytes object header + reference on heap | 48-80 bytes PyObject header on heap |
| **Sub-string Slicing** | $O(1)$ zero-copy, zero-allocation (`s[a:b]`) | Java 7u6+ copies backing array ($O(N)$ memory) | $O(N)$ memory copy ($O(N)$ allocation) |
| **Indexing (`s[i]`)** | Returns $i$-th **byte** (`uint8`) | `charAt(i)` returns 16-bit UTF-16 code unit | Returns 1-character Unicode substring |
| **Length (`len(s)`)** | Returns count of **bytes** | `length()` returns UTF-16 code units | `len()` returns count of Unicode code points |
| **Thread Safety** | 100% immutable & thread-safe | 100% immutable & thread-safe | 100% immutable & thread-safe |
