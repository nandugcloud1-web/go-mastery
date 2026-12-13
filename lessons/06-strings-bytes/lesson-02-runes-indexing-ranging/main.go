package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	fmt.Println("=== MOD-06-LES-02: Bytes vs Runes vs Grapheme Clusters ===")
	fmt.Println()

	str := "Go 世界 🚀"

	// 1. Indexing (Byte-by-Byte)
	fmt.Println("--- 1. String Indexing (s[i]) -> BYTES (uint8) ---")
	fmt.Printf("String: %q (len = %d bytes)\n", str, len(str))
	for i := 0; i < len(str); i++ {
		fmt.Printf("Index %2d: byte 0x%02X (%3d) -> char representation: %c\n",
			i, str[i], str[i], str[i])
	}
	fmt.Println()

	// 2. Ranging (for idx, r := range str) -> RUNES (int32)
	fmt.Println("--- 2. Range Loop over String -> RUNES & BYTE OFFSETS ---")
	for byteOffset, r := range str {
		runeSize := utf8.RuneLen(r)
		fmt.Printf("Byte Offset: %2d | Rune: %-4c | Unicode: U+%04X | Rune Size: %d byte(s)\n",
			byteOffset, r, r, runeSize)
	}
	fmt.Println()

	// 3. The Byte Offset Trap
	fmt.Println("--- 3. The Byte Offset Jumping Trap ---")
	fmt.Println("Notice how byteOffset jumps: 0 -> 1 -> 2 -> 3 -> 6 -> 9 -> 10!")
	fmt.Println("It does NOT increment by 1. It increments by the byte width of each UTF-8 rune.")
	fmt.Println()

	// 4. Low-Level Manual Rune Decoding (utf8.DecodeRuneInString)
	fmt.Println("--- 4. Manual UTF-8 Decoding with utf8.DecodeRuneInString ---")
	s := "Hi, 🌍!"
	for len(s) > 0 {
		r, size := utf8.DecodeRuneInString(s)
		fmt.Printf("Decoded rune: %c (U+%04X), size: %d bytes\n", r, r, size)
		s = s[size:] // Advance slice by rune size
	}
	fmt.Println()

	// 5. Grapheme Clusters: When 1 Visible Character != 1 Rune
	fmt.Println("--- 5. Runes vs. Grapheme Clusters (Combining Characters) ---")
	// "e" + combining acute accent (U+0301) vs "é" (U+00E9, precomposed)
	composed := "é"            // Precomposed (NFC): U+00E9
	decomposed := "e\u0301"     // Decomposed (NFD): 'e' (U+0065) + combining acute (U+0301)

	fmt.Printf("Composed   %q: len = %d bytes | runes = %d | visual = %s\n",
		composed, len(composed), utf8.RuneCountInString(composed), composed)
	fmt.Printf("Decomposed %q: len = %d bytes | runes = %d | visual = %s\n",
		decomposed, len(decomposed), utf8.RuneCountInString(decomposed), decomposed)
	fmt.Printf("Are they byte-equal (==)? %t\n", composed == decomposed)

	// Family emoji: 4 emojis + 3 Zero-Width Joiners (\u200D) = 7 runes, 25 bytes, but 1 visible glyph!
	family := "👨‍👩‍👧‍👦"
	fmt.Printf("Family Emoji %s: len = %d bytes | runes = %d | visible glyphs = 1\n",
		family, len(family), utf8.RuneCountInString(family))
}
