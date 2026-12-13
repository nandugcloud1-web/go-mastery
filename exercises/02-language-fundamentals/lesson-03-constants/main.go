// Exercise workspace for MOD-02-LES-03: Constants & Iota.
package main

import (
	"fmt"
)

// TODO: Define LogLevel enum with iota for Exercise 2
const (
	LogLevelUnknown = iota
	LogLevelDebug
	LogLevelInfo
	LogLevelWarn
	LogLevelError
)

func main() {
	fmt.Println("=== Module 2, Lesson 3: Constants Workspace ===")

	// --- Exercise 1: Untyped Constants ---
	// TODO: Declare untyped constant DefaultMaxConnections = 5000
	const DefaultMaxConnections = 5000
	// TODO: Assign directly to int32, int64, and float64 without type conversions
	var maxConnInt32 int32 = DefaultMaxConnections
	var maxConnInt64 int64 = DefaultMaxConnections
	var maxConnFloat64 float64 = DefaultMaxConnections
	// TODO: Print values and types (%v (%T))
	fmt.Printf("maxConnInt32: %v (%T)\n", maxConnInt32, maxConnInt32)
	fmt.Printf("maxConnInt64: %v (%T)\n", maxConnInt64, maxConnInt64)
	fmt.Printf("maxConnFloat64: %v (%T)\n", maxConnFloat64, maxConnFloat64)

	// --- Exercise 2: Print LogLevel Enum ---
	// TODO: Print LogLevelUnknown, LogLevelDebug, LogLevelInfo, LogLevelWarn, LogLevelError
	fmt.Println("LogLevelUnknown:", LogLevelUnknown)
	fmt.Println("LogLevelDebug:", LogLevelDebug)
	fmt.Println("LogLevelInfo:", LogLevelInfo)
	fmt.Println("LogLevelWarn:", LogLevelWarn)
	fmt.Println("LogLevelError:", LogLevelError)
}
