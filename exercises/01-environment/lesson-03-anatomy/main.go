// Exercise workspace for MOD-01-LES-03: Anatomy of a Go Program.
package main

import (
	"fmt"
	"os"
)

// TODO: Add an init() function for Exercise 2
func init() {
	fmt.Println("[BOOT] Checking system configuration...")
}

func main() {
	fmt.Println("[RUNNING] Application started.")
	// TODO: Implement Exercise 1 and 2
	fmt.Printf("Program %s\n", os.Args[0])
	fmt.Printf("Arguments passed: %d\n", len(os.Args)-1)
	if len(os.Args) > 1 {
		fmt.Printf("First argument: %s\n", os.Args[1])
	}
}
