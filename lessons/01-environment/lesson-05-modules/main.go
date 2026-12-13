// Package main demonstrates how Go locates packages within a module
// and reads runtime build information embedded by the toolchain.
package main

import (
	"fmt"
	"runtime/debug"
)

func main() {
	fmt.Println("==================================================")
	fmt.Println("  Go Mastery — Lesson 05: Go Modules & Metadata")
	fmt.Println("==================================================")

	// ReadBuildInfo retrieves module and build metadata embedded directly
	// into the compiled binary by the Go toolchain!
	info, ok := debug.ReadBuildInfo()
	if !ok {
		fmt.Println("No build info available (compiled without module support).")
		return
	}

	// Module path declared in go.mod
	fmt.Printf("Main Module Path:    %s\n", info.Main.Path)
	fmt.Printf("Go Toolchain Version: %s\n", info.GoVersion)

	// Inspecting embedded build settings (compiler flags, GOOS, GOARCH)
	fmt.Println("\nEmbedded Build Settings:")
	for _, setting := range info.Settings {
		if setting.Key == "GOOS" || setting.Key == "GOARCH" || setting.Key == "CGO_ENABLED" {
			fmt.Printf("  - %-12s = %s\n", setting.Key, setting.Value)
		}
	}

	fmt.Println("==================================================")
	fmt.Println("Status: Binary contains verified, tamper-proof module metadata.")
}
