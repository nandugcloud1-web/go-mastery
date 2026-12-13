// Exercise workspace for MOD-01-LES-02: Toolchain Architecture.
// This program inspects the executing binary location and Go environment.
package main

import (
	"fmt"
	"os"
	"runtime"
)

func main() {
	fmt.Println("==================================================")
	fmt.Println("  Toolchain Drill: Binary Location & Environment")
	fmt.Println("==================================================")

	fmt.Printf("Go Version:       %s\n", runtime.Version())
	fmt.Printf("GOROOT:           %s\n", runtime.GOROOT())

	// os.Executable() returns the path of the current running binary
	execPath, err := os.Executable()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error acquiring executable path: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Executing Binary: %s\n", execPath)
	fmt.Println("==================================================")
}
