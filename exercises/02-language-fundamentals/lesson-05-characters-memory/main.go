// Exercise workspace for MOD-02-LES-05: Bytes, Runes, and Character Encoding.
package main

import (
	"fmt"
	"unicode/utf8"
	"unsafe"
)

func main() {
	fmt.Println("=== Module 2, Lesson 5: Characters & Runes Workspace ===")

	// --- Exercise 1: Character Literals & Sizes ---
	// TODO: Declare initial byte = 'Z'
	var initial byte = 'Z'
	fmt.Printf("%v (%c) %v bytes\n", initial, initial, unsafe.Sizeof(initial))
	// TODO: Declare symbol rune = '🎯' (or '日')
	var symbol rune = '🎯'
	// TODO: Print value (%d), character (%c), and size in bytes (unsafe.Sizeof)
	fmt.Printf("%v (%c) %v bytes\n", symbol, symbol, unsafe.Sizeof(symbol))
	// --- Exercise 2: String Byte Count vs. Character Count ---
	// TODO: Declare message = "Go 🚀 语言"
	var message string = "Go 🚀 语言"
	// TODO: Print len(message) and utf8.RuneCountInString(message)
	fmt.Printf("len(message) = %v, utf8.RuneCountInString(message) = %v\n", len(message), utf8.RuneCountInString(message))
	// Keep compiler happy until implemented:
	_ = utf8.RuneError
	_ = unsafe.Sizeof(0)
}
