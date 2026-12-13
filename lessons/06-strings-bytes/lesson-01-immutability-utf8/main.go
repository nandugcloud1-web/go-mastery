package main

import (
	"fmt"
	"unicode/utf8"
	"unsafe"
)

// stringHeader mirrors the internal 16-byte runtime layout of a Go string on 64-bit platforms.
type stringHeader struct {
	Data unsafe.Pointer
	Len  int
}

func main() {
	fmt.Println("=== MOD-06-LES-01: String Immutability, Header & UTF-8 ===")
	fmt.Println()

	// 1. String Header Anatomy & 16-Byte Footprint
	orig := "Hello, 世界 🚀"
	hdr := (*stringHeader)(unsafe.Pointer(&orig))

	fmt.Println("--- 1. String Header Anatomy ---")
	fmt.Printf("String value:         %q\n", orig)
	fmt.Printf("sizeof(string):       %d bytes (Pointer + int)\n", unsafe.Sizeof(orig))
	fmt.Printf("Data pointer:         %p\n", hdr.Data)
	fmt.Printf("Length (in bytes):    %d\n", hdr.Len)
	fmt.Printf("unsafe.StringData():  %p\n", unsafe.StringData(orig))
	fmt.Println()

	// 2. Zero-Copy String Slicing (O(1) Memory Reuse)
	sub := orig[0:5] // "Hello"
	subHdr := (*stringHeader)(unsafe.Pointer(&sub))

	fmt.Println("--- 2. Zero-Copy Sub-Slicing ---")
	fmt.Printf("Sub-string:           %q\n", sub)
	fmt.Printf("Sub Data pointer:     %p (exact match to orig!)\n", subHdr.Data)
	fmt.Printf("Sub Length:           %d bytes\n", subHdr.Len)
	fmt.Printf("Same address?         %t\n", hdr.Data == subHdr.Data)
	fmt.Println()

	// 3. Immutability Guarantee
	fmt.Println("--- 3. Immutability Guarantee ---")
	fmt.Println("In Go, strings are read-only byte slices.")
	fmt.Println("Attempting `orig[0] = 'h'` is a COMPILE-TIME ERROR: 'cannot assign to orig[0]'")
	fmt.Println("This guarantees complete thread-safety: strings can be passed across goroutines without mutexes.")
	fmt.Println()

	// 4. UTF-8 Byte Length vs. Character Count
	fmt.Println("--- 4. UTF-8 Byte Layout & Rune Counting ---")
	testCases := []string{
		"ASCII",     // 5 chars, 5 bytes (1 byte each)
		"Café",      // 4 chars: 'é' is 2 bytes (0xC3, 0xA9) -> 5 bytes
		"€100",      // 4 chars: '€' is 3 bytes (0xE2, 0x82, 0xAC) -> 6 bytes
		"Go 语言",   // 5 chars: '语' (3B), '言' (3B) -> 2 + 1 + 3 + 3 = 9 bytes
		"Hello 🚀",  // 7 chars: Rocket emoji is 4 bytes (0xF0, 0x9F, 0x9A, 0x80) -> 6 + 4 = 10 bytes
	}

	for _, s := range testCases {
		byteLen := len(s)                              // Built-in len() returns BYTES, never characters!
		runeLen := utf8.RuneCountInString(s)           // Rune count inspects UTF-8 code points
		fmt.Printf("%-12q -> len() = %2d bytes | RuneCount = %2d runes | Valid UTF-8 = %t\n",
			s, byteLen, runeLen, utf8.ValidString(s))
	}
	fmt.Println()

	// 5. UTF-8 Validation and Corrupted Byte Streams
	fmt.Println("--- 5. UTF-8 Validation & Malformed Byte Sequences ---")
	validStr := "Valid UTF-8 string"
	// Create an invalid UTF-8 string from raw corrupted bytes (e.g., lone 0xFF or broken continuation byte)
	invalidBytes := []byte{'H', 'e', 'l', 'l', 'o', 0xFF, 'W', 'o', 'r', 'l', 'd'}
	invalidStr := string(invalidBytes)

	fmt.Printf("validStr:   %q | ValidString: %t\n", validStr, utf8.ValidString(validStr))
	fmt.Printf("invalidStr: %q | ValidString: %t\n", invalidStr, utf8.ValidString(invalidStr))

	// Inspecting runes in invalid UTF-8:
	// Go decodes invalid UTF-8 bytes as utf8.RuneError (U+FFFD: '')
	fmt.Print("Decoded runes in invalid string: ")
	for i, r := range invalidStr {
		if r == utf8.RuneError {
			fmt.Printf("[Byte offset %d: INVALID UTF-8 (utf8.RuneError)] ", i)
		} else {
			fmt.Printf("%c", r)
		}
	}
	fmt.Println()
}
