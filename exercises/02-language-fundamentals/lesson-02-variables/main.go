// Exercise workspace for MOD-02-LES-02: Variable Declarations & Shadowing.
package main

import (
	"fmt"
)

func main() {
	fmt.Println("=== Module 2, Lesson 2: Variable Workspace ===")

	// --- Exercise 1: Zero Values & Atomic Swap ---
	// TODO: Declare serverPort, latency, isOnline, clusterName using 'var'
	var serverPort int
	var latency float64
	var isOnline bool
	var clusterName string
	// TODO: Print their zero values
	fmt.Println("serverPort:", serverPort)
	fmt.Println("latency:", latency)
	fmt.Println("isOnline:", isOnline)
	fmt.Printf("clusterName:%q\n", clusterName)
	// TODO: Declare alpha, beta := 500, 1000 and perform an atomic swap

	alpha, beta := 500, 1000
	fmt.Println("alpha:", alpha)
	fmt.Println("beta:", beta)
	alpha, beta = beta, alpha
	fmt.Println("alpha after swap:", alpha)
	fmt.Println("beta after swap:", beta)

	// --- Exercise 2: Fix the Shadowing Bug ---
	var status = "pending"
	{
		// FIX THIS LINE: It currently shadows 'status' instead of updating it!
		status = "completed"
		fmt.Println("Inside block status:", status)
	}
	fmt.Println("Final status:", status) // Should print "completed", currently prints "pending"
}
