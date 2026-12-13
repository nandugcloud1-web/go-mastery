// Package main demonstrates the essential Go CLI developer tools:
// go doc, gofmt, go vet, and compilation flags.
package main

import (
	"fmt"
	"os"
	"runtime"
)

// Version represents the application version injected at compile time
// or defaulted at runtime.
var Version = "1.0.0-dev"

func main() {
	fmt.Println("==================================================")
	fmt.Println("  Go Mastery — Lesson 04: Developer Tooling")
	fmt.Println("==================================================")

	// Displaying binary details
	fmt.Printf("Application Version: %s\n", Version)
	fmt.Printf("Compiler Runtime:    %s\n", runtime.Version())
	fmt.Printf("Process ID:          %d\n", os.Getpid())

	// Formatting with various verbs:
	// %s -> string
	// %d -> integer
	// %T -> type of expression
	fmt.Printf("Type of Version:     %T\n", Version)
	fmt.Printf("Type of Process ID:  %T\n", os.Getpid())
	fmt.Println("==================================================")
}
