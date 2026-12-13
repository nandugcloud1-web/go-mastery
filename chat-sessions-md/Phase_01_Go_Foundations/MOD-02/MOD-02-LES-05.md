# Module 2, Lesson 5: Characters and Memory Primitives — `byte`, `rune`, UTF-8, and `uintptr`

---

### A. Lesson Identification
- **Module Number:** `02` (Variables, Constants and Primitive Data Types)
- **Lesson Number:** `MOD-02-LES-05`
- **Topic:** Characters and Memory Primitives: `byte` (uint8), `rune` (int32 / Unicode Code Point), UTF-8 Encoding Mechanics, and `uintptr`
- **Difficulty Level:** Foundational
- **Prerequisites:** `MOD-02-LES-01` through `MOD-02-LES-04`
- **Learning Objectives:**
  1. Understand the difference between `byte` (8-bit raw data) and `rune` (32-bit Unicode code point).
  2. Master character literals using single quotes (`'A'`, `'世'`, `'🚀'`) vs. string literals (`"A"`).
  3. Understand UTF-8 variable-length encoding (1 to 4 bytes per character).
  4. Understand the critical **`len()` string trap** (why `len("世界")` is 6, not 2).
  5. Use `unicode/utf8.RuneCountInString` to accurately count Unicode characters.
  6. Understand the purpose of `uintptr` in low-level memory operations.

---

### B. Real-World Problem
In modern distributed software, text processing is inherently multilingual:

- **In Java:** The primitive `char` type is a 16-bit unsigned integer based on **UTF-16** (a historical decision from the 1990s). This design breaks on modern Unicode: characters like emojis (`🚀`, `🎉`) or Asian historical scripts cannot fit in 16 bits and require two separate surrogate `char`s. A Java string containing a single emoji reports `.length() == 2`, causing substring indexing and string truncation bugs in production.
- **In Python:** Python 3 abstracts strings as sequences of Unicode characters, but converting between raw byte streams from network sockets (`bytes`) and `str` requires continuous `.encode()` and `.decode()` operations with potential runtime `UnicodeDecodeError` crashes.
- **In C/C++:** A `char` is simply an 8-bit byte. Multibyte text processing easily suffers from truncation bugs that slice a 3-byte character in half, corrupting data.

Go’s creators (including Ken Thompson, who co-invented **UTF-8**) designed Go with **native UTF-8 support from the ground up**:
- Go introduces **`byte`** for raw 8-bit octets.
- Go introduces **`rune`** for 32-bit Unicode code points.
- Go source code itself is **guaranteed to be valid UTF-8**.

---

### C. Why the Concept Exists
1. **Accurate Internationalization:** A 32-bit `rune` can represent any Unicode character in human history (including emojis) in a single value without surrogate pairs.
2. **Efficient Storage:** Go strings are stored in memory as compact **UTF-8 byte sequences** (ASCII characters take only 1 byte, rather than 2 or 4 bytes as in Java or Python).
3. **Explicit Data vs. Text:** Go clearly separates raw bytes (`[]byte`) used for network I/O from Unicode characters (`rune`).

---

### D. Mental Model: `byte` vs. `rune`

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

#### Single Quotes vs. Double Quotes:
- **Single quotes (`'A'`, `'世'`, `'🚀'`):** A character literal. Its type is a `rune` (integer code point).
- **Double quotes (`"A"`):** A string literal. A read-only sequence of bytes.

```go
var r rune = 'A'   // r is integer 65 (int32)
var s string = "A" // s is a string (1-byte sequence [65])
```

---

### E. Syntax and Language Rules

#### 1. UTF-8 Byte Variable Sizing
UTF-8 encodes Unicode characters into 1 to 4 bytes:
- ASCII characters (`'A'`, `'1'`) take **1 byte**.
- Accented Latin, Greek, Arabic take **2 bytes**.
- Chinese, Japanese Kanji, Hindi Devanagari take **3 bytes**.
- Emojis (`'🚀'`) take **4 bytes**.

#### 2. The String `len()` Trap: Bytes vs. Runes
In Go, **`len(string)` returns the number of BYTES**, not characters!

```go
greeting := "Hello, 世界!"
```
- `"Hello, "` = 7 bytes (7 characters × 1 byte)
- `"世界"` = 6 bytes (2 characters × 3 bytes each in UTF-8)
- `"!"` = 1 byte
- Total bytes = **14 bytes**!

```go
fmt.Println(len(greeting)) // PRINTS 14, NOT 10!
```

#### 3. Counting Real Characters: `utf8.RuneCountInString`
To count the actual number of user-visible characters, use the standard library package `unicode/utf8`:

```go
import "unicode/utf8"

charCount := utf8.RuneCountInString(greeting)
fmt.Println(charCount) // PRINTS 10!
```

#### 4. The Memory Primitive: `uintptr`
- `uintptr` is an unsigned integer large enough to store a raw memory address (8 bytes on 64-bit systems).
- In normal Go code, you never need `uintptr`. It exists exclusively for low-level packages (like `syscall` and `unsafe`) that need to perform pointer arithmetic when interacting with the operating system kernel or C libraries.

---

### F. Minimal Runnable Example

We have placed this demonstration in `lessons/02-language-fundamentals/lesson-05-characters-memory/main.go`:

```go
package main

import (
	"fmt"
	"unicode/utf8"
	"unsafe"
)

func main() {
	var asciiChar byte = 'A'
	var kanjiRune rune = '世'
	var emojiRune rune = '🚀'

	fmt.Printf("Byte value:   %d (ASCII '%c', Size: %d byte)\n",
		asciiChar, asciiChar, unsafe.Sizeof(asciiChar))
	fmt.Printf("Rune '世':    %d (Unicode: %U, Size: %d bytes)\n",
		kanjiRune, kanjiRune, unsafe.Sizeof(kanjiRune))
	fmt.Printf("Rune '🚀':    %d (Unicode: %U, Size: %d bytes)\n",
		emojiRune, emojiRune, unsafe.Sizeof(emojiRune))

	// The len() trap:
	text := "Hello, 世界!"
	fmt.Printf("\nString:                  %q\n", text)
	fmt.Printf("len(text) (Bytes):       %d\n", len(text))
	fmt.Printf("RuneCount (Characters):  %d\n", utf8.RuneCountInString(text))
}
```

#### Run with:
```powershell
go run .\lessons\02-language-fundamentals\lesson-05-characters-memory\main.go
```

#### Output:
```text
Byte value:   65 (ASCII 'A', Size: 1 byte)
Rune '世':    19990 (Unicode: U+4E16, Size: 4 bytes)
Rune '🚀':    128640 (Unicode: U+1F680, Size: 4 bytes)

String:                  "Hello, 世界!"
len(text) (Bytes):       14
RuneCount (Characters):  10
```

---

### G. Hands-On Exercises

Your exercise workspace has been created at:
- **Exercise Spec:** `exercises/02-language-fundamentals/lesson-05-characters-memory/exercise.md`
- **Starter File:** `exercises/02-language-fundamentals/lesson-05-characters-memory/main.go`

#### Exercise 1: Character Literals & Sizes
In `exercises/02-language-fundamentals/lesson-05-characters-memory/main.go`:
1. Declare an ASCII character `var initial byte = 'Z'` using single quotes.
2. Declare an international Unicode character `var symbol rune = '🎯'` (target emoji) or `'日'` (sun/day) using single quotes.
3. For both variables, print their integer value (`%d`), character representation (`%c`), and size in bytes using `unsafe.Sizeof(...)`.

#### Exercise 2: String Byte Count vs. Character Count
1. Declare: `var message = "Go 🚀 语言"`
2. Print `len(message)` (total byte length).
3. Print `utf8.RuneCountInString(message)` (total Unicode character count).
4. Explain in your comments or response:
   - How many bytes does the emoji `'🚀'` take?
   - How many bytes do `'语'` and `'言'` take?
   - Why does `len()` report a significantly higher number than `RuneCountInString()`?

#### Exercise 3: Quotes and Type Rules (Code Reading)
Examine these two lines. Which one fails to compile, and why?
```go
1: var ch1 byte = 'A'
2: var ch2 byte = "A"
```
What is the fundamental difference in Go between `'A'` and `"A"`?

---

### H. Knowledge Verification
1. **`byte` vs. `rune`:** What underlying Go primitive types do `byte` and `rune` alias? What is the size in bytes of each?
2. **String Length:** If a user submits their name in a form as `"José"`, what will `len("José")` return and what will `utf8.RuneCountInString("José")` return? Why?
3. **`uintptr`:** What is `uintptr` used for, and why is it rarely used in standard business logic applications?

---

### I. Summary
- **Key Takeaways:** `byte` is an alias for `uint8` (1 byte). `rune` is an alias for `int32` (4 bytes, representing any Unicode code point). Single quotes (`'A'`) denote a character/rune; double quotes (`"A"`) denote a string. `len(string)` returns byte count; `utf8.RuneCountInString` returns character count.
- **Rule of Thumb:** Use `byte` for binary/network I/O; use `rune` when iterating or processing user-facing international text.
- **What Comes Next:** `MOD-02-LES-06`: Defined Types vs. Type Aliases (`type Celsius float64` vs. `type ID = string`).

---

**Next step:** Implement the exercises in `exercises/02-language-fundamentals/lesson-05-characters-memory/main.go`, test them with `go run`, and reply with your answers to the Knowledge Verification and code-reading questions!