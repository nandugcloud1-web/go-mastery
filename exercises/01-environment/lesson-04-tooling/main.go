package main

import (
	"fmt"
	"os"
)

// Version is the build version string
var Version = "0.1.0-alpha"

func main() {
	fmt.Println("=== Tooling Drill Workspace ===")
	fmt.Printf("App Version: %s\n", Version)
	pid := os.Getpid()
	// BUG FOR GO VET TO CATCH: %s used for an integer (pid)
	fmt.Printf("Process ID: %d\n", pid)
}
