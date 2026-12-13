// Exercise workspace for MOD-03-LES-02: Switch Statements.
package main

import (
	"fmt"
)

// TODO: Implement CategorizeHTTPStatus using an expression switch with multiple case values
func CategorizeHTTPStatus(code int) {
	// fmt.Printf("TODO: Categorize HTTP status %d\n", code)
	switch code {
	case 200, 201, 204:
		fmt.Println("Success: Request fulfilled")
	case 301, 302, 304:
		fmt.Println("Redirection: Resource moved")
	case 400, 401, 403, 404:
		fmt.Println("Client Error: Invalid request")
	case 500, 502, 503, 504:
		fmt.Println("Server Error: Infrastructure failure")
	default:
		fmt.Printf("Unknown status code: %d\n", code)
	}
}

// TODO: Implement EvaluateSystemLoad using a tagless switch (switch { ... })
func EvaluateSystemLoad(cpuPercent float64, memPercent float64) {
	// fmt.Printf("TODO: Evaluate CPU %.1f%% and Memory %.1f%%\n", cpuPercent, memPercent)
	switch {
	case cpuPercent > 90.0 || memPercent > 90.0:
		fmt.Println("CRITICAL: Immediate failover required")
	case cpuPercent > 75.0 || memPercent > 75.0:
		fmt.Println("WARNING: High resource consumption")
	case cpuPercent < 20.0 && memPercent < 20.0:
		fmt.Println("IDLE: Underutilized system")
	default:
		fmt.Println("HEALTHY: Normal operational parameters")
	}
}

func main() {
	fmt.Println("=== Module 3, Lesson 2: Switch Workspace ===")

	// --- Exercise 1: HTTP Status Categorizer ---
	CategorizeHTTPStatus(200)
	CategorizeHTTPStatus(404)
	CategorizeHTTPStatus(503)
	CategorizeHTTPStatus(999)

	// --- Exercise 2: System Load Evaluator ---
	EvaluateSystemLoad(95.0, 40.0) // Expected: CRITICAL
	EvaluateSystemLoad(60.0, 80.0) // Expected: WARNING
	EvaluateSystemLoad(15.0, 10.0) // Expected: IDLE
	EvaluateSystemLoad(50.0, 50.0) // Expected: HEALTHY
}
