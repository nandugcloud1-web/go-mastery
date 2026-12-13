# Exercise Set 6.2: Bytes vs. Runes vs. Grapheme Clusters; Indexing vs. Ranging

## Objective
Master Unicode-aware string navigation, zero-allocation character extraction, rune-safe truncation, and byte-offset slice indexing.

---

### Exercise 1: Zero-Allocation Rune Lookup by Index (Beginner)
**Problem**:
Converting a large string to `[]rune(s)` to read the $N$-th character allocates a 4-byte slice on the heap. In performance-critical code, this creates unnecessary memory pressure.

**Requirements**:
Implement `RuneAt(s string, targetRuneIndex int) (r rune, byteOffset int, err error)`:
1. Traverse `s` using `range` or `utf8.DecodeRuneInString` without converting `s` to `[]rune`.
2. Return the rune at 0-based index `targetRuneIndex` and its starting byte offset in `s`.
3. If `targetRuneIndex < 0` or is greater than or equal to the total number of runes in `s`, return `(0, -1, errors.New("rune index out of bounds"))`.

---

### Exercise 2: Rune-Safe Text Truncation (Intermediate)
**Problem**:
Truncating user messages or titles using raw byte slicing `s[:maxBytes]` risks cutting multi-byte UTF-8 sequences (such as accented characters, Chinese characters, or emojis) in half, resulting in invalid UTF-8 strings.

**Requirements**:
Implement `RuneSafeTruncate(s string, maxRunes int, suffix string) string`:
1. If `maxRunes <= 0`, return `suffix` (or empty string if suffix is empty).
2. If total runes in `s` is `<= maxRunes`, return `s` untouched.
3. Otherwise, find the byte offset corresponding to the end of the `maxRunes`-th rune, sub-slice `s` at that exact byte boundary, and append `suffix`.
4. Ensure the resulting string is strictly valid UTF-8 and never splits a multi-byte code point.

---

### Exercise 3: Zero-Copy Rune Range Slicing (Advanced)
**Problem**:
You are building an editor buffer or search snippet generator. Given rune-based boundaries `[startRune, endRune)`, extract the sub-string using Go's zero-copy string slicing `s[lowByte:highByte]` without allocating an intermediate `[]rune` slice.

**Requirements**:
Implement `SubStringByRuneRange(s string, startRune, endRune int) (string, error)`:
1. Validate bounds:
   - `0 <= startRune <= endRune <= totalRunesInString`
   - If invalid, return `("", errors.New("invalid rune range"))`.
2. If `startRune == endRune`, return `("", nil)`.
3. Find `startByteOffset` and `endByteOffset` by iterating over `s`.
4. Return `s[startByteOffset:endByteOffset]` and `nil`.
