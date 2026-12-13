// Package main demonstrates labeled break/continue, breaking out of an
// enclosing loop from inside a switch, goto mechanics, and unreachable code.
package main

import (
	"fmt"
)

func main() {
	fmt.Println("==================================================")
	fmt.Println("  Go Mastery — Module 3, Lesson 5: Labels & Goto")
	fmt.Println("==================================================")

	// 1. The Classic Nested Loop Problem: Breaking Out of Both Loops
	// Without labels, 'break' only exits the innermost loop.
	// A label names the outer statement so 'break Label' exits the entire nest.
	fmt.Println("1. Labeled Break in 2D Search:")
	target := 7
	matrix := [][]int{
		{1, 2, 3},
		{4, 5, 6},
		{7, 8, 9},
	}

OuterLoop:
	for row, rowData := range matrix {
		for col, val := range rowData {
			if val == target {
				fmt.Printf("   Found target %d at [%d][%d]! Exiting all loops.\n", val, row, col)
				break OuterLoop // Exits BOTH loops immediately!
			}
		}
	}

	// 2. Breaking an Outer Loop from Inside a Switch (Classic Trap!)
	// If you write 'break' inside a switch, it only breaks the SWITCH, not the loop!
	// You MUST use a label to break the loop from inside a switch:
	fmt.Println("\n2. Labeled Break from Inside a Switch:")
	commands := []string{"start", "status", "stop", "restart"}

CommandLoop:
	for _, cmd := range commands {
		switch cmd {
		case "start":
			fmt.Println("   [Command] Starting service...")
		case "status":
			fmt.Println("   [Command] Service running OK.")
		case "stop":
			fmt.Println("   [Command] Stop command received. Halting command processor.")
			break CommandLoop // Breaks the 'for' loop, not just the 'switch'!
		default:
			fmt.Printf("   [Command] Unknown command: %s\n", cmd)
		}
	}

	// 3. Goto Statement & Strict Scope Rules
	// Go allows 'goto', but forbids jumping OVER variable declarations!
	fmt.Println("\n3. Goto Execution:")
	counter := 0

RetryStep:
	counter++
	if counter < 3 {
		fmt.Printf("   [Goto] Retrying step, counter = %d\n", counter)
		goto RetryStep // Jumps back to RetryStep
	}
	fmt.Println("   [Goto] Completed retry loop.")

	// 4. Goto Scope Invariant:
	// goto SkipVar // ❌ COMPILE ERROR: goto SkipVar jumps over declaration of newVar
	// newVar := "Cannot jump over me!"
	// SkipVar:
	fmt.Println("==================================================")
}
