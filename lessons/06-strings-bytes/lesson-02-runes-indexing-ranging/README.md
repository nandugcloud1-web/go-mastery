# Lesson 6.2: Bytes vs. Runes vs. Grapheme Clusters; Indexing vs. Ranging

## 1. The Three Tiers of Text Abstraction

To write bug-free string processing logic in Go, you must distinguish between three fundamentally different concepts that are often conflated in higher-level languages:

```
[ Tier 1: Bytes ]              -> uint8 / byte
    Physical representation in RAM. Go strings are raw byte sequences.
    
[ Tier 2: Runes ]              -> int32 / rune
    Unicode Code Points (e.g. U+0041 'A', U+4E16 '世', U+1F680 '🚀').
    One rune maps to 1 to 4 bytes in UTF-8.

[ Tier 3: Grapheme Clusters ]  -> User-perceived visual characters
    What a human sees as a single character on screen.
    May consist of multiple runes (e.g. base character + combining accent marks, or emojis joined by Zero-Width Joiners).
```

### Example Comparison
| Text | Visual Appearance | Bytes (`len`) | Runes (`utf8.RuneCount`) | Grapheme Clusters |
|---|---|---|---|---|
| `"Go"` | 2 characters | 2 bytes | 2 runes | 2 graphemes |
| `"Café"` (NFC) | 4 characters | 5 bytes (`é` = 2B) | 4 runes | 4 graphemes |
| `"Cafe\u0301"` (NFD) | 4 characters | 6 bytes (`e` + accent) | 5 runes | 4 graphemes |
| `"👨‍👩‍👧‍👦"` (Family) | 1 character | 25 bytes | 7 runes | 1 grapheme |

---

## 2. Indexing vs. Ranging

Go provides two built-in ways to iterate over strings, each operating at a completely different tier of abstraction:

### Tier 1: String Indexing (`s[i]`) -> BYTES
```go
s := "Go 世界"
for i := 0; i < len(s); i++ {
    b := s[i] // b is of type byte (uint8)
}
```
- Accesses raw bytes.
- $O(1)$ constant time.
- If the string contains multi-byte UTF-8 sequences, indexing inside a multi-byte sequence yields an incomplete, meaningless byte fragment.

### Tier 2: Range Loop (`for idx, r := range s`) -> RUNES
```go
for byteOffset, r := range s {
    // r is of type rune (int32)
    // byteOffset is the STARTING BYTE OFFSET of r in s
}
```
- Go's `range` keyword decodes UTF-8 code points automatically.
- `r` is a decoded 32-bit `rune`.
- **CRITICAL TRAP:** `byteOffset` does **NOT** increment by 1! It increments by the byte width of `r` (1, 2, 3, or 4).
  For `"Go 世界"`:
  - 'G' -> byteOffset = 0
  - 'o' -> byteOffset = 1
  - ' ' -> byteOffset = 2
  - '世' -> byteOffset = 3 (length 3 bytes)
  - '界' -> byteOffset = 6 (length 3 bytes)

---

## 3. The `[]rune(s)` Allocation Hazard

A common beginner pattern when needing random access by character position is:
```go
runes := []rune(s)
firstChar := runes[0]
```
### Performance Reality:
- `[]rune(s)` allocates a new slice of 4-byte integers on the heap.
- For an 8MB string, `[]rune(s)` allocates between 8MB and 32MB of heap memory and incurs GC scan pressure.
- Prefer streaming with `range` or `utf8.DecodeRuneInString` whenever possible to maintain zero heap allocations.

---

## 4. Manual Decoding: `utf8.DecodeRuneInString`

For zero-allocation streaming parsers:
```go
for len(s) > 0 {
    r, size := utf8.DecodeRuneInString(s)
    // Process r...
    s = s[size:] // Sub-slicing strings allocates 0 bytes!
}
```
If `s` begins with an invalid UTF-8 sequence:
- `r` is set to `utf8.RuneError` (`\uFFFD`).
- `size` is set to `1` (advancing by 1 byte to allow recovery).

---

## 5. String Comparison & Unicode Normalization Pitfall

In Go, string equality `a == b` compares **raw bytes** using `runtime.memequal`.
Go does **not** perform Unicode canonical equivalence:
```go
nfc := "é"        // UTF-8 bytes: [0xC3, 0xA9]
nfd := "e\u0301"   // UTF-8 bytes: [0x65, 0xCC, 0x81]

fmt.Println(nfc == nfd) // FALSE!
```
When canonical Unicode matching is required across systems, normalize strings to NFC using `golang.org/x/text/unicode/norm`.
