// Milestone 1: Portable System Information CLI (sysinfo)
// Complete this application to demonstrate mastery of Module 1.
package main

import (
	"fmt"
	"os"
	"runtime"
	"strings"
)

// Version is injected at build time using:
// go build -ldflags="-X main.Version=v1.0.0"
var Version = "v0.1.0-dev"

func init() {
	// TODO: Startup check (e.g. ensure runtime.NumCPU() >= 1)
	if runtime.NumCPU() < 1 {
		fmt.Println("[BOOT] Insufficient CPU cores detected.")
		os.Exit(1)
	}
}

func main() {
	// TODO: Inspect os.Args
	// 1. If len(os.Args) < 2 or os.Args[1] == "--help", print help guide.
	// 2. If os.Args[1] == "--version", print Version and runtime.Version().
	// 3. If os.Args[1] == "--summary", print structured system diagnostic.
	// 4. Otherwise, print error and os.Exit(1).

	args := os.Args
	if len(args) < 2 || args[1] == "--help" {
		fmt.Println("Usage: sysinfo [--help|--version|--summary]")
		return
	}
	if args[1] == "--version" {
		fmt.Printf("Version: %s\n", Version)
		fmt.Printf("Go Version: %s\n", runtime.Version())
		return
	}
	if args[1] == "--summary" {
		border := strings.Repeat("=", 10)
		hostname, err := os.Hostname()
		if err != nil {
			hostname = fmt.Sprintf("unavailable (%v)", err)
		}
		workingDir, err := os.Getwd()
		if err != nil {
			workingDir = fmt.Sprintf("unavailable (%v)", err)
		}
		fmt.Println(border)
		fmt.Printf("OS: %s\n", runtime.GOOS)
		fmt.Printf("ARCH: %s\n", runtime.GOARCH)
		fmt.Printf("Hostname: %s\n", hostname)
		fmt.Printf("Available Logical CPUs: %d\n", runtime.NumCPU())
		fmt.Printf("Active Processors: %d\n", runtime.GOMAXPROCS(0))
		fmt.Printf("Process ID: %d\n", os.Getpid())
		fmt.Printf("Working Directory: %s\n", workingDir)

		fmt.Println(border)
		return
	}
	fmt.Println("Unknown flag:", args[1])
	os.Exit(1)
}
