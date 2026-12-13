// Exercise workspace for MOD-01-LES-05: Go Modules & Metadata.
package main

import (
	"fmt"
	"runtime/debug"
)

func main() {
	fmt.Println("=== Module Metadata Drill ===")

	info, ok := debug.ReadBuildInfo()
	if !ok {
		fmt.Println("Error: Build information not available.")
		return
	}

	fmt.Printf("Main Module Path:     '%s'\n", info.Main.Path)
	fmt.Printf("Go Toolchain Version: %s\n", info.GoVersion)
	fmt.Println("=============================")
}
