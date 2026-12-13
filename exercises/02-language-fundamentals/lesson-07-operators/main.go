// Exercise workspace for MOD-02-LES-07: Operators & Built-In Functions.
package main

import (
	"fmt"
)

// TODO: Define ReadPermission, WritePermission, and AdminPermission constants for Exercise 2
const (
	ReadPermission  = 0b0001 // 1
	WritePermission = 0b0010 // 2
	AdminPermission = 0b0100 // 4
)

func main() {
	fmt.Println("=== Module 2, Lesson 7: Operators Workspace ===")

	// --- Exercise 1: Statement Invariant & Precedence ---
	// TODO: Declare counter := 50, increment with counter++, decrement with counter--
	counter := 50
	counter++
	counter--
	// TODO: Calculate 10 + 5 * 2 and print
	val := 10 + 5*2
	fmt.Println(val)

	// --- Exercise 2: Permission Flags & Bit Clear (&^) ---
	// TODO: Combine Read, Write, Admin using |
	var userPerms uint8 = ReadPermission | WritePermission | AdminPermission
	fmt.Printf("Initial: 0b%04b\n", userPerms)
	// TODO: Clear AdminPermission using &^
	userPerms &^= AdminPermission
	// TODO: Verify ReadPermission still exists using &
	fmt.Printf("Revoked Admin: 0b%04b\n", userPerms)
	hasRead := (userPerms & ReadPermission) != 0
	fmt.Println(hasRead)
	hasAdmin := (userPerms & AdminPermission) != 0
	fmt.Println(hasAdmin)
	// --- Exercise 3: Modern Built-Ins (min, max) ---
	// TODO: Find min and max of 140, 25, 890, 64 and print
	fmt.Printf("min: %d, max: %d\n", min(140, 25, 890, 64), max(140, 25, 890, 64))
}
