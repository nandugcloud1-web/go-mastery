// Package main demonstrates Go's lexical elements: identifiers,
// the 25 keywords, numeric and string literals, and semicolon rules.
package main

import (
	"fmt"
)

// AppName is an EXPORTED identifier (starts with capital 'A').
// In Go, capitalization replaces public/private access modifiers!
const AppName = "LexicalInspector"

// appVersion is an UNEXPORTED identifier (starts with lowercase 'a').
// It is visible only within package main.
const appVersion = "2.1.0"

func main() {
	fmt.Println("==================================================")
	fmt.Println("  Go Mastery — Module 2, Lesson 1: Lexical Rules")
	fmt.Println("==================================================")

	// 1. Identifiers & Exported vs Unexported Visibility
	fmt.Printf("Exported Identifier (AppName):   %s\n", AppName)
	fmt.Printf("Unexported Identifier (version): %s\n", appVersion)

	// 2. Numeric Literals & Digit Separators (Readability)
	million := 1_000_000 // Underscore separators make large numbers readable
	binaryVal := 0b1010  // Binary literal for 10
	hexVal := 0xFF       // Hexadecimal literal for 255
	octalVal := 0o755    // Modern octal literal for 493

	fmt.Printf("Decimal Literal:                 %d\n", million)
	fmt.Printf("Binary Literal (0b1010):         %d\n", binaryVal)
	fmt.Printf("Hex Literal (0xFF):              %d\n", hexVal)
	fmt.Printf("Octal Literal (0o755):           %d\n", octalVal)

	// 3. String Literals: Interpreted vs. Raw
	// Interpreted: Double quotes ("..."), respects escape sequences like \n, \t
	interpreted := "Line 1\nLine 2\t(Tabbed)"

	// Raw: Backticks (`...`), multiline, ignores escape sequences
	raw := `Path: C:\Users\Go
Query: SELECT * FROM users
WHERE active = true;`

	fmt.Println("\n--- Interpreted String Literal ---")
	fmt.Println(interpreted)

	fmt.Println("\n--- Raw String Literal (Backticks) ---")
	fmt.Println(raw)
	fmt.Println("==================================================")
}
