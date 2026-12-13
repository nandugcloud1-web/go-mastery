// Package main demonstrates the minimal anatomy of an idiomatic Go program
// and inspects the execution environment directly via the standard library.
package main

import (
	"fmt"
	"runtime"
	"time"
)

func main() {
	fmt.Println("==================================================")
	fmt.Println("  Go Mastery — Lesson 01: System Environment Probe")
	fmt.Println("==================================================")

	// Report runtime information provided directly by the Go runtime package
	fmt.Printf("Go Version:        %s\n", runtime.Version())
	fmt.Printf("Host OS / Arch:    %s / %s\n", runtime.GOOS, runtime.GOARCH)
	fmt.Printf("Logical CPUs:      %d\n", runtime.NumCPU())
	fmt.Printf("Active Goroutines: %d\n", runtime.NumGoroutine())
	fmt.Printf("Timestamp (UTC):   %s\n", time.Now().UTC().Format(time.RFC3339))
	fmt.Println("==================================================")
	fmt.Println("Status: Native binary executing without external VM or interpreter.")
}
