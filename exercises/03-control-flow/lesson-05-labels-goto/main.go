// Exercise workspace for MOD-03-LES-05: Labels, Goto, and Unreachable Code.
package main

import (
	"fmt"
)

// TODO: Exercise 1 - Implement FindInMatrix using a labeled break
func FindInMatrix(matrix [][]int, target int) {
	// fmt.Printf("TODO: Find target %d in matrix\n", target)
foundTarget:
	for r, row := range matrix {
		for c, val := range row {
			if val == target {
				fmt.Printf("Found %d at [%d][%d]! Aborting search.\n", target, r, c)
				break foundTarget
			}
		}
	}
}

// TODO: Exercise 2 - Implement ProcessStream using a labeled break from inside a switch
func ProcessStream(events []string) {
	// fmt.Println("TODO: Process stream events with labeled break")
Stream:
	for _, event := range events {
		switch event {
		case "DATA":
			fmt.Println("Processing data packet")
		case "PING":
			fmt.Println("Keepalive ping received")
		case "ERROR":
			fmt.Println("Fatal stream error! Exiting loop.")
			break Stream
		default:
			fmt.Printf("Processing event: %s\n", event)
		}
	}
}

func main() {
	fmt.Println("=== Module 3, Lesson 5: Labels & Control Flow Workspace ===")

	// --- Exercise 1: Labeled Break in 2D Matrix ---
	fmt.Println("\n--- Exercise 1: Matrix Search ---")
	matrix := [][]int{
		{10, 20, 30},
		{40, 55, 60},
		{70, 80, 90},
	}
	FindInMatrix(matrix, 55)

	// --- Exercise 2: Switch Inside Loop Trap ---
	fmt.Println("\n--- Exercise 2: Stream Event Processing ---")
	events := []string{"DATA", "PING", "DATA", "ERROR", "DATA", "PING"}
	ProcessStream(events)
}
