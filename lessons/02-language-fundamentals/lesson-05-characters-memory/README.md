# Module 2, Lesson 5: Characters and Memory Primitives — byte, rune, UTF-8, and uintptr

- **Identifier:** `MOD-02-LES-05`
- **Difficulty:** Foundational
- **Prerequisites:** `MOD-02-LES-01` through `MOD-02-LES-04`
- **Estimated Study Time:** 25-30 minutes

---

## 1. Real-World Engineering Problem

In modern distributed software, text processing is inherently international and multivariant:

- In **Java**: The primitive `char` type is a 16-bit unsigned integer based on **UTF-16**. This design from the 1990s breaks on modern Unicode: characters like emojis (`🚀`, `🎉`) or rare historical scripts cannot fit into 16 bits and require two separate surrogate `char`s. A string containing a single emoji reports `.length() == 2`, causing substring and character truncation bugs.
- In **Python**: Python 3 abstracts strings as sequences of Unicode characters, but converting between raw byte streams (`bytes`) from network sockets and `str` objects requires continuous `.encode()` and `.decode()` operations with potential `UnicodeDecodeError` runtime exceptions.
- In **C/C++**: A `char` is simply an 8-bit byte. Multibyte Unicode text easily suffers from boundary-splitting bugs where string truncation cuts a character in half, corrupting data.

Go’s creators (including Ken Thompson, who co-invented **UTF-8**) designed Go with **native UTF-8 support from the ground up**:
- Go introduces **`byte`** for raw 8-bit octets.
- Go introduces **`rune`** for 32-bit Unicode code points.
- Go source code itself is **guaranteed to be valid UTF-8**.

---

## 2. The Two Character Types: `byte` vs. `rune`

Go provides two built-in type aliases specifically for character and text processing:

```text
┌─────────────────────────────────────────────────────────────┐
│                 Go Character Primitives                     │
└──────────────────────────────┬──────────────────────────────┘
                               │
       ┌───────────────────────┴───────────────────────┐
       ▼                                               ▼
[ byte ] (Alias for uint8)                   [ rune ] (Alias for int32)
- Size: 1 byte (8 bits)                      - Size: 4 bytes (32 bits)
- Range: 0 to 255                            - Range: Any Unicode code point
- Used for: Raw data, network packets,       - Used for: Individual characters,
  I/O buffers, and ASCII text.                 international text, emojis.
```

### Single Quotes vs. Double Quotes
In Go, quotes have distinct meanings:
- **Single quotes (`'A'`, `'世'`, `'🚀'`):** A character literal. Its type is an untyped integer / `rune`.
- **Double quotes (`"A"`):** A string literal. A read-only sequence of bytes.

```go
var r rune = 'A'   // r is integer 65 (int32)
var s string = "A" // s is a string (1-byte sequence [65])
```

---

## 3. The UTF-8 Variable-Length Encoding Reality

UTF-8 encodes Unicode characters using **1 to 4 bytes**:

| Character | Description | Unicode Code Point | UTF-8 Byte Count |
|---|---|---|---|
| `'A'` | English ASCII | `U+0041` | **1 byte** |
| `'é'` | Latin accented | `U+00E9` | **2 bytes** |
| `'世'` | Chinese Kanji | `U+4E16` | **3 bytes** |
| `'🚀'` | Rocket Emoji | `U+1F680` | **4 bytes** |

---

## 4. The Critical `len()` Trap: Bytes vs. Characters

One of the most common mistakes developers make when coming from Python or Java to Go is assuming `len(str)` returns the number of characters:

```go
greeting := "Hello, 世界!"
```

If you call `len(greeting)`:
```go
fmt.Println(len(greeting)) // PRINTS 14, NOT 10!
```
Why? In Go, **`len(string)` returns the number of BYTES**, not characters!
- `"Hello, "` = 7 bytes (7 ASCII chars × 1 byte)
- `"世界"` = 6 bytes (2 characters × 3 bytes each)
- `"!"` = 1 byte
- **Total = 14 bytes.**

### The Correct Way to Count Unicode Characters:
To count the actual number of user-visible Unicode characters (runes), use the standard library package `unicode/utf8`:

```go
import "unicode/utf8"

charCount := utf8.RuneCountInString("Hello, 世界!")
fmt.Println(charCount) // PRINTS 10!
```

---

## 5. The Memory Primitive: `uintptr`

Go provides an integer type named `uintptr`:
- It is an unsigned integer large enough to store the uninterpreted memory address of any pointer.
- On a 32-bit system, `uintptr` is 32 bits (4 bytes).
- On a 64-bit system, `uintptr` is 64 bits (8 bytes).

### Why does `uintptr` exist?
In normal, safe Go, you cannot perform arithmetic on memory pointers (e.g., `ptr + 4` is forbidden).  
However, when writing low-level systems code (interacting with the Windows API, memory allocators, or hardware drivers via `unsafe.Pointer`), Go allows converting a pointer to `uintptr` to perform integer offset calculations.

**Rule of Thumb:** You will almost never use `uintptr` in application-level Go. It exists strictly for low-level runtime and systems libraries.

---

## 6. Java and Python Comparison

| Feature | Go | Java | Python |
|---|---|---|---|
| **Character type** | `rune` (32-bit int32 code point) | `char` (16-bit UTF-16, broken for emojis) | None (single-character `str`) |
| **Raw byte type** | `byte` (alias for `uint8`) | `byte` (signed -128 to 127!) | `bytes` / `bytearray` |
| **`len(string)`** | Returns count of **bytes** | `.length()` returns count of UTF-16 code units | `len()` returns count of Unicode code points |
| **Encoding** | Strings are natively UTF-8 byte slices | Strings are UTF-16 arrays internally | Strings are variable-width Unicode arrays |
