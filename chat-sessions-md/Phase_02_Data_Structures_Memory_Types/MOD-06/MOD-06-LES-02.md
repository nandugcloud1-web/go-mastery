### A. Lesson Identification
- **Module:** `Module 6: Strings, Unicode and Byte Processing`
- **Lesson ID:** `MOD-06-LES-02`
- **Topic:** Bytes vs. runes vs. grapheme clusters; indexing vs. ranging over strings
- **Difficulty Level:** Intermediate
- **Prerequisites:** `MOD-06-LES-01` (String immutability, header structure, UTF-8 encoding)
- **Learning Objectives:**
  1. Distinguish between the three tiers of text: `byte` (storage), `rune` (Unicode code point), and `grapheme cluster` (user-perceived visual character).
  2. Master the difference between byte indexing (`s[i]`) and Unicode ranging (`for idx, r := range s`).
  3. Recognize and avoid the "byte offset jumping trap" in `range` loops.
  4. Understand combining accents, Zero-Width Joiners (ZWJ), and Unicode normalization (NFC vs. NFD).
  5. Avoid heap allocation hazards when extracting runes (`[]rune(s)` vs. streaming decoders).

---

### B. Real-World Problem

Consider a notification system that truncates user bios or headlines to fit within SMS or push notification limits:
```go
title := "Order Confirmed: Café 🥐"
preview := title[:20] // BUG: What happens here?
```
If `'🥐'` (a 4-byte UTF-8 emoji: `0xF0 0x9F 0xA5 0x90`) begins at byte index 18, slicing at byte index 20 splits the emoji in half, leaving two orphaned bytes. When transmitted over JSON or written to a database, this corrupted payload triggers parsing errors or displays broken replacement glyphs ().

Similarly, if you search for the character at position 4 in `"Café 🥐"` by indexing `title[4]`, you get the byte `0xA9` (the trailing continuation byte of `'é'`), rather than a meaningful character.

---

### C. Why the Concept Exists

High-level languages like Python 3 hide the multi-byte nature of UTF-8 by indexing by Unicode code point automatically. While convenient, this incurs performance costs:
- Indexing into variable-length text requires $O(N)$ scanning or internal multi-tier index trees (PEP 393).
- In systems and backend programming, protocol serialization, hashing, and wire protocols operate strictly on **raw bytes**.

Go intentionally separates:
1. **Raw byte operations** (`s[i]`, `len(s)`): Fast $O(1)$ byte-level hardware access.
2. **Code point operations** (`for range`, `utf8` package): Explicit, conscious Unicode decoding.

---

### D. Mental Model

```
[ Tier 1: Bytes ]              -> uint8 / byte
    The physical 8-bit octets in memory.
    
[ Tier 2: Runes ]              -> int32 / rune
    A single Unicode Code Point (e.g. U+0047 'G', U+4E16 '世', U+1F680 '🚀').
    Occupies 1 to 4 bytes in UTF-8.

[ Tier 3: Grapheme Clusters ]  -> User-perceived visual glyphs
    What a human reader considers a single character.
    Can be composed of MULTIPLE runes (e.g. base letter + combining accent, or emoji + skin modifier + ZWJ).
```

#### Indexing vs. Ranging Mechanics
Given `s := "Go 世"`:
- **Indexing (`s[i]`):**
  ```
  Bytes:   [ 0x47 ][ 0x6F ][ 0x20 ][ 0xE4 ][ 0xB8 ][ 0x96 ]
  Indices:   0       1       2       3       4       5
  s[3] yields byte 0xE4 (not '世'!)
  ```
- **Ranging (`for idx, r := range s`):**
  ```
  Decoded Runes: 'G'      'o'      ' '      '世'
  Rune Type:     int32    int32    int32    int32
  idx Yielded:   0        1        2        3 (jumps over bytes 4 and 5!)
  ```

---

### E. Syntax and Language Rules

1. **`s[i]` Indexing:**
   - Evaluates in $O(1)$ time.
   - Type returned is `byte` (`uint8`).
   - If $i < 0$ or $i \ge \text{len}(s)$, panics at runtime with `index out of range`.
2. **`for idx, r := range s` Ranging:**
   - In each iteration, Go decodes one UTF-8 rune.
   - `r` is of type `rune` (`int32`).
   - `idx` is the **starting byte offset** of the rune in `s`, **NOT** the rune count (0, 1, 2, ...).
   - If invalid UTF-8 bytes are encountered, `r` is assigned `utf8.RuneError` (`\uFFFD`) and `idx` advances by 1 byte.
3. **`[]rune(s)` Conversion:**
   - Unpacks the UTF-8 bytes into a new slice of 32-bit integers (`[]int32`).
   - **Cost:** Allocates heap memory proportional to $4 \times \text{RuneCount}$ bytes.
4. **String Equality (`==`):**
   - Go compares raw bytes with `runtime.memequal`.
   - Composed `"é"` (U+00E9, 2 bytes) and decomposed `"e\u0301"` ('e' + combining accent U+0301, 3 bytes) are visually identical, but `"é" == "e\u0301"` evaluates to **`false`**!

---

### F. Minimal Runnable Example

Available in the workspace at `lessons/06-strings-bytes/lesson-02-runes-indexing-ranging/main.go`:

```go
package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	str := "Go 世界 🚀"

	// 1. Indexing (Byte by Byte)
	fmt.Println("--- Indexing (bytes) ---")
	for i := 0; i < len(str); i++ {
		fmt.Printf("Index %2d: byte 0x%02X (%c)\n", i, str[i], str[i])
	}

	// 2. Ranging (Runes & Byte Offsets)
	fmt.Println("\n--- Ranging (runes) ---")
	for byteOffset, r := range str {
		fmt.Printf("Byte Offset: %2d | Rune: %c | UTF-8 bytes: %d\n",
			byteOffset, r, utf8.RuneLen(r))
	}
}
```

Run command:
```powershell
go run lessons/06-strings-bytes/lesson-02-runes-indexing-ranging/main.go
```

Output:
```text
--- Indexing (bytes) ---
Index  0: byte 0x47 (G)
Index  1: byte 0x6F (o)
Index  2: byte 0x20 ( )
Index  3: byte 0xE4 (ä)
Index  4: byte 0xB8 (¸)
Index  5: byte 0x96 ()
...

--- Ranging (runes) ---
Byte Offset:  0 | Rune: G | UTF-8 bytes: 1
Byte Offset:  1 | Rune: o | UTF-8 bytes: 1
Byte Offset:  2 | Rune:   | UTF-8 bytes: 1
Byte Offset:  3 | Rune: 世 | UTF-8 bytes: 3
Byte Offset:  6 | Rune: 界 | UTF-8 bytes: 3
Byte Offset:  9 | Rune:   | UTF-8 bytes: 1
Byte Offset: 10 | Rune: 🚀 | UTF-8 bytes: 4
```

---

### G. Internal Execution

1. **How `range` over string works in the compiler:**
   The compiler transforms `for i, r := range s` into a low-level loop calling `runtime.decoderune`:
   ```go
   for i := 0; i < len(s); {
       r, size := utf8.DecodeRuneInString(s[i:])
       // user loop body with (i, r)
       i += size
   }
   ```
   This guarantees that advancing to the next rune is $O(1)$ per code point and performs **zero heap allocations**.
2. **Grapheme Clusters & Unicode Annex #29:**
   The Go standard library (`unicode` and `unicode/utf8`) operates at the **rune** (code point) level. It does not parse complex multi-rune grapheme clusters (such as emoji sequences `👨‍👩‍👧‍👦` joined by U+200D ZWJ or flag emojis composed of two Regional Indicator symbols). For visual glyph counting or text editing cursor movements, Go engineers rely on dedicated libraries such as `golang.org/x/exp/shiny/text` or `github.com/rivo/uniseg`.

---

### H. Practical Implementation

Zero-allocation Unicode-safe sub-slicing by character limit:

```go
package main

import (
	"fmt"
	"unicode/utf8"
)

// SafeTruncate cuts a string to at most maxRunes without splitting any multi-byte UTF-8 character.
// It performs 0 heap allocations for the slice operation itself.
func SafeTruncate(s string, maxRunes int, ellipsis string) string {
	if maxRunes <= 0 {
		return ellipsis
	}
	if utf8.RuneCountInString(s) <= maxRunes {
		return s
	}

	runeCount := 0
	for byteOffset := range s {
		if runeCount == maxRunes {
			return s[:byteOffset] + ellipsis
		}
		runeCount++
	}
	return s
}

func main() {
	msg := "Breaking News: 🚀 SpaceX successfully launched Starship!"
	fmt.Println(SafeTruncate(msg, 20, "..."))
}
```

---

### I. Incorrect versus Correct Implementation

#### Anti-Pattern: Using Range Loop Index as a Counter
```go
// INCORRECT: Assuming the first range variable is 0, 1, 2, 3...
func GetNthRune(s string, n int) rune {
    for idx, r := range s {
        if idx == n { // BUG! In "世界", idx goes 0, 3. If n == 1, it will NEVER match!
            return r
        }
    }
    return 0
}
```

#### Correct Implementation: Track Rune Counter Separately
```go
// CORRECT: Count runes explicitly
func GetNthRune(s string, n int) rune {
    currentRune := 0
    for _, r := range s {
        if currentRune == n {
            return r
        }
        currentRune++
    }
    return 0
}
```

---

### J. Java and Python Comparison

| Dimension | Go | Java (`java.lang.String`) | Python 3 (`str`) |
|---|---|---|---|
| **Element Type on Indexing** | `byte` (`uint8`) via `s[i]` | `char` (16-bit UTF-16 code unit) via `charAt(i)` | 1-character `str` via `s[i]` |
| **`for` Loop Semantics** | Iterates over 32-bit `rune`s with byte offsets | Iterates over 16-bit `char`s (splits astral emojis!) | Iterates over Unicode code points |
| **Multi-byte Emoji Support** | `rune` natively holds 32-bit emoji (1 code point) | Emojis span 2 surrogate `char`s (`char` pair) | `str` holds full code point |
| **String Equality (`==`)** | Byte-by-byte memory comparison | Content comparison via `.equals()` | Codepoint sequence comparison |

---

### K. Engineering Decisions

- **When to index `s[i]`:** Protocol parsers, ASCII delimiters (commas, spaces, colons), HTTP headers, hex decoders.
- **When to range `for _, r := range s`:** Parsing human text, counting words, checking Unicode categories (`unicode.IsDigit`, `unicode.IsLetter`), building search tokens.
- **When to convert to `[]rune(s)`:** Only when you strictly require repeated random access ($O(1)$) by character index across a small, bounded string. Avoid on large buffers to prevent GC allocation churn.

---

### L. Hands-on Exercises

Starter code and automated tests are initialized in `exercises/06-strings-bytes/lesson-02-runes-indexing-ranging/main.go`:

1. **Exercise 1 (Beginner):** Implement `RuneAt(s string, targetRuneIndex int) (r rune, byteOffset int, err error)` with zero allocations.
2. **Exercise 2 (Intermediate):** Implement `RuneSafeTruncate(s string, maxRunes int, suffix string) string` ensuring multi-byte characters are never severed.
3. **Exercise 3 (Advanced):** Implement `SubStringByRuneRange(s string, startRune, endRune int) (string, error)` that uses byte offsets to produce $O(1)$ zero-copy slices.

---

### M. Knowledge Verification

Please answer these 3 conceptual and code-reading questions:

1. **Byte Offset Stepping:** If `s := "世界"`, what are the exact values of `i` and `r` in each iteration of `for i, r := range s`?
2. **Combining Characters:** Explain why `len("e\u0301")` is 3 bytes and `utf8.RuneCountInString("e\u0301")` is 2 runes, yet it renders visually on screen as 1 single character `é`.
3. **Predict the Bug:** What is wrong with the following code snippet?
   ```go
   func Reverse(s string) string {
       runes := []rune(s)
       for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
           runes[i], runes[j] = runes[j], runes[i]
       }
       return string(runes)
   }
   ```
   What happens if `s` contains combining characters like `"e\u0301"`?

---

### N. Summary

- **Bytes** (`byte`/`uint8`) are physical storage; **runes** (`rune`/`int32`) are Unicode code points; **grapheme clusters** are visual characters.
- `s[i]` accesses raw bytes in $O(1)$; `for _, r := range s` decodes runes and yields byte offsets.
- In `range s`, the index variable increments by the byte width of each rune, not by 1.
- `[]rune(s)` allocates a 4-byte slice on the heap — prefer streaming decoders for zero-allocation performance.
- **Next Topic:** `MOD-06-LES-03: String/byte-slice conversions, allocation costs, and zero-allocation techniques`.

---

**Available Actions:**
- Reply with your answers to **Knowledge Verification** and `REVIEW MY CODE` to evaluate exercise solutions.
- Or reply `SKIP_NEXT` to advance to **MOD-06-LES-03**.
- Or use `REVISIT_EXERCISE` / `REVISIT_EXERCISE_ALL` to return to earlier exercises.