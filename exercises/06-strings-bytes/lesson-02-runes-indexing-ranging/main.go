package main

import (
	"errors"
	"fmt"
	"unicode/utf8"
)

// Exercise 1: Zero-Allocation Rune Lookup by Index
//
// Locate the rune at targetRuneIndex (0-based) and its byte offset in s.
// Return error if targetRuneIndex is out of bounds (< 0 or >= total runes).
// Must not allocate []rune(s).
func RuneAt(s string, targetRuneIndex int) (r rune, byteOffset int, err error) {
	// TODO: Implement using range or utf8.DecodeRuneInString
	return 0, -1, nil
}

// Exercise 2: Rune-Safe Text Truncation
//
// Truncate s to at most maxRunes, appending suffix if truncated.
// Must never split a multi-byte UTF-8 rune.
// If total runes <= maxRunes, return s unchanged.
func RuneSafeTruncate(s string, maxRunes int, suffix string) string {
	// TODO: Implement according to requirements
	return s
}

// Exercise 3: Zero-Copy Rune Range Slicing
//
// Extract the sub-string of runes from [startRune, endRune) in s.
// Bounds: 0 <= startRune <= endRune <= total runes.
// Return error if invalid bounds.
// Slice s using byte offsets s[startByte:endByte] for zero-copy slicing.
func SubStringByRuneRange(s string, startRune, endRune int) (string, error) {
	// TODO: Implement according to requirements
	return "", nil
}

func main() {
	fmt.Println("=== Exercises 6.2: Runes, Indexing & Ranging ===")

	// --- Test Exercise 1 ---
	fmt.Println("\nTesting Exercise 1: RuneAt...")
	text := "Go 语言 🚀"
	// Runes: 0:'G'(0), 1:'o'(1), 2:' '(2), 3:'语'(3), 4:'言'(6), 5:' '(9), 6:'🚀'(10)
	r, offset, err := RuneAt(text, 3) // '语'
	if err == nil && r == '语' && offset == 3 {
		fmt.Println("  [PASS] Correctly found '语' at byte offset 3")
	} else {
		fmt.Printf("  [FAIL] RuneAt(text, 3): got r=%c, offset=%d, err=%v\n", r, offset, err)
	}

	rEmoji, offsetEmoji, errEmoji := RuneAt(text, 6) // '🚀'
	if errEmoji == nil && rEmoji == '🚀' && offsetEmoji == 10 {
		fmt.Println("  [PASS] Correctly found '🚀' at byte offset 10")
	} else {
		fmt.Printf("  [FAIL] RuneAt(text, 6): got r=%c, offset=%d, err=%v\n", rEmoji, offsetEmoji, errEmoji)
	}

	_, _, errOOB := RuneAt(text, 7)
	if errOOB != nil {
		fmt.Println("  [PASS] Out of bounds rejected")
	} else {
		fmt.Println("  [FAIL] Out of bounds not rejected")
	}

	// --- Test Exercise 2 ---
	fmt.Println("\nTesting Exercise 2: RuneSafeTruncate...")
	longText := "Hello, 世界 🚀! Have a great day."
	truncated := RuneSafeTruncate(longText, 10, "...")
	// First 10 runes: 'H','e','l','l','o',',',' ','世','界',' ' -> "Hello, 世界 ..."
	expected := "Hello, 世界 ..."
	if truncated == expected && utf8.ValidString(truncated) {
		fmt.Printf("  [PASS] Rune-safe truncation: %q\n", truncated)
	} else {
		fmt.Printf("  [FAIL] RuneSafeTruncate: got %q (expected %q)\n", truncated, expected)
	}

	shortText := "Hi 🚀"
	if RuneSafeTruncate(shortText, 10, "...") == "Hi 🚀" {
		fmt.Println("  [PASS] Short text untouched")
	} else {
		fmt.Println("  [FAIL] Short text was incorrectly truncated")
	}

	// --- Test Exercise 3 ---
	fmt.Println("\nTesting Exercise 3: SubStringByRuneRange...")
	snippet, errRange := SubStringByRuneRange(text, 3, 5) // Runes 3 and 4: "语言"
	if errRange == nil && snippet == "语言" {
		fmt.Printf("  [PASS] SubStringByRuneRange [3, 5): %q\n", snippet)
	} else {
		fmt.Printf("  [FAIL] got %q, err=%v (expected %q)\n", snippet, errRange, "语言")
	}

	_, errInvalid := SubStringByRuneRange(text, 5, 2)
	if errInvalid != nil {
		fmt.Println("  [PASS] Invalid range [5, 2) rejected")
	} else {
		fmt.Println("  [FAIL] Invalid range [5, 2) was not rejected")
	}

	_ = errors.New
	_ = utf8.RuneCountInString("")
}
