// Package main demonstrates toolchain introspection and binary location.
package main

import (
	"fmt"
	"os"
	"runtime"
)

func main() {
	fmt.Println("==================================================")
	fmt.Println("  Go Mastery — Lesson 02: Toolchain Architecture")
	fmt.Println("==================================================")

	// 1. Toolchain details
	fmt.Printf("Compiler Toolchain: %s\n", runtime.Compiler)
	fmt.Printf("Go Version:         %s\n", runtime.Version())
	fmt.Printf("GOROOT (Standard):  %s\n", runtime.GOROOT())

	// 2. Binary execution path
	// Notice: If run with 'go run', this path points to a temp cache folder.
	// If compiled with 'go build', this path points to your actual binary!
	execPath, err := os.Executable()
	if err != nil {
		fmt.Printf("Error resolving executable path: %v\n", err)
		return
	}
	fmt.Printf("Executing Binary:   %s\n", execPath)

	fmt.Println("==================================================")
	fmt.Println("Process PID:       ", os.Getpid())
}
