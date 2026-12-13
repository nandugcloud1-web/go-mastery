// Exercise workspace for MOD-03-LES-01: If, Else, and Initialization Statements.
package main

import (
	"fmt"
	"os"
)

// TODO for Exercise 2: Implement ValidateOrder using early guard returns
func ValidateOrder(items int, totalCents int64, isVIP bool) {
	// Refactor the nested logic into left-aligned guard clauses!

	if items <= 0 {
		fmt.Println("Order rejected: cart cannot be empty.")
		return
	}

	if totalCents < 1000 {
		fmt.Println("Order rejected: minimum order is $10.00.")
		return
	}

	if isVIP {
		fmt.Println("VIP order accepted with express shipping.")
		return
	}
	fmt.Println("Standard order accepted.")

}

func main() {
	fmt.Println("=== Module 3, Lesson 1: Control Flow Workspace ===")

	// --- Exercise 1: Scoped If-With-Initialization ---
	// TODO: Call os.Getwd() inside an if-with-init statement
	// if dir, err := os.Getwd(); err != nil { ... } else { ... }
	if dir, err := os.Getwd(); err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Working Directory:", dir)
	}

	// --- Exercise 2: Test Refactored ValidateOrder ---
	ValidateOrder(0, 500, false)  // Expected: Cart empty rejection
	ValidateOrder(2, 800, false)  // Expected: Min order rejection
	ValidateOrder(3, 2500, true)  // Expected: VIP order accepted
	ValidateOrder(1, 1500, false) // Expected: Standard order accepted

	// Keep compiler happy until implemented:
	_ = os.DevNull
}
