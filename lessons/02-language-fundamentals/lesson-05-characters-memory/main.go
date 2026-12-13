// Package main demonstrates characters and memory primitives:
// byte (uint8), rune (int32 / Unicode code point), UTF-8 encoding, and uintptr.
package main

import (
	"fmt"
	"unicode/utf8"
	"unsafe"
)

func main() {
	fmt.Println("==================================================")
	fmt.Println("  Go Mastery — Module 2, Lesson 5: Bytes & Runes")
	fmt.Println("==================================================")

	// 1. Byte (uint8): ASCII character & raw byte
	var asciiChar byte = 'A' // Single quotes define a character literal
	fmt.Printf("Byte value:   %d (ASCII '%c', Type: %T, Size: %d byte)\n",
		asciiChar, asciiChar, asciiChar, unsafe.Sizeof(asciiChar))

	// 2. Rune (int32): A Unicode Code Point
	// A rune can represent any Unicode character in the world (up to 4 bytes UTF-8)
	var kanjiRune rune = '世' // Unicode code point U+4E16 (decimal 19990)
	var emojiRune rune = '🚀' // Unicode code point U+1F680 (decimal 128640)

	fmt.Printf("Rune '世':    %d (Unicode: %U, Type: %T, Size: %d bytes)\n",
		kanjiRune, kanjiRune, kanjiRune, unsafe.Sizeof(kanjiRune))
	fmt.Printf("Rune '🚀':    %d (Unicode: %U, Type: %T, Size: %d bytes)\n",
		emojiRune, emojiRune, emojiRune, unsafe.Sizeof(emojiRune))

	// 3. The String len() Trap: Bytes vs. Runes
	greeting := "Hello, 世界!" // English letters + Chinese characters

	// len(greeting) returns the number of BYTES, NOT characters!
	// 'Hello, ' = 7 bytes
	// '世界'   = 6 bytes (3 bytes each in UTF-8)
	// '!'       = 1 byte
	// Total     = 14 bytes
	fmt.Printf("\nString:                  %q\n", greeting)
	fmt.Printf("len(greeting) (Bytes):   %d\n", len(greeting))

	// utf8.RuneCountInString returns the actual number of Unicode CHARACTERS:
	fmt.Printf("RuneCount (Characters):  %d\n", utf8.RuneCountInString(greeting))

	// 4. Memory Primitive: uintptr
	// uintptr is an unsigned integer large enough to hold the raw memory address
	// of any pointer (8 bytes on 64-bit systems). Used strictly for low-level memory operations.
	var ptr uintptr = 0xDEADBEEF
	fmt.Printf("\nuintptr value:           0x%X (Size: %d bytes on amd64)\n",
		ptr, unsafe.Sizeof(ptr))
	fmt.Println("==================================================")
}
