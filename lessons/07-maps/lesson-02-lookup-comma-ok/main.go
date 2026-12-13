package main

import (
	"fmt"
)

type Account struct {
	Owner   string
	Balance int
}

func main() {
	fmt.Println("=== MOD-07-LES-02: Lookup, Comma-Ok, Deletion, and Struct Addressability ===")
	fmt.Println()

	// 1. The Zero-Value Ambiguity
	fmt.Println("--- 1. The Zero-Value Ambiguity Trap ---")
	inventory := map[string]int{
		"apples":  15,
		"oranges": 0, // In stock, but count is zero!
	}

	// Single-value lookup
	fmt.Printf("inventory[\"oranges\"]: %d\n", inventory["oranges"])
	fmt.Printf("inventory[\"bananas\"]: %d (Missing key, but returns 0!)\n", inventory["bananas"])
	fmt.Println()

	// 2. The Comma-Ok Idiom
	fmt.Println("--- 2. The Comma-Ok Idiom ---")
	if val, ok := inventory["oranges"]; ok {
		fmt.Printf("oranges FOUND: quantity = %d (ok = %t)\n", val, ok)
	}

	if val, ok := inventory["bananas"]; ok {
		fmt.Printf("bananas FOUND: %d\n", val)
	} else {
		fmt.Printf("bananas NOT FOUND: default val = %d (ok = %t)\n", val, ok)
	}

	// Existence check without binding value
	if _, exists := inventory["apples"]; exists {
		fmt.Println("apples exists in inventory!")
	}
	fmt.Println()

	// 3. In-Place Counting (Zero-Value Assistance)
	fmt.Println("--- 3. In-Place Value Updates (m[k]++) ---")
	wordCounts := make(map[string]int)
	words := []string{"go", "rust", "go", "python", "go"}
	for _, w := range words {
		// If w doesn't exist, wordCounts[w] reads 0, increments to 1, and inserts!
		wordCounts[w]++
	}
	fmt.Printf("Word frequencies: %v\n", wordCounts)
	fmt.Println()

	// 4. Struct Value Non-Addressability Trap
	fmt.Println("--- 4. Struct Value Non-Addressability Trap ---")
	valMap := map[string]Account{
		"acc_1": {Owner: "Alice", Balance: 500},
	}

	// Uncommenting the next line is a COMPILE ERROR:
	// valMap["acc_1"].Balance += 100 // Error: cannot assign to struct field valMap["acc_1"].Balance in map
	// Fix 1: Read, mutate, and reassign the whole struct
	acc := valMap["acc_1"]
	acc.Balance += 100
	valMap["acc_1"] = acc
	fmt.Printf("Fix 1 (Reassign struct): Alice Balance = %d\n", valMap["acc_1"].Balance)

	// Fix 2 (Recommended for mutable objects): Use map of pointers
	ptrMap := map[string]*Account{
		"acc_2": {Owner: "Bob", Balance: 1000},
	}
	ptrMap["acc_2"].Balance += 250 // Clean, idiomatic pointer mutation!
	fmt.Printf("Fix 2 (Pointer value):   Bob Balance = %d\n", ptrMap["acc_2"].Balance)
	fmt.Println()

	// 5. Deletion & Clear
	fmt.Println("--- 5. delete() and clear() Mechanics ---")
	testMap := map[string]int{"k1": 1, "k2": 2, "k3": 3}
	fmt.Printf("Initial map: %v (len=%d)\n", testMap, len(testMap))

	// delete() key
	delete(testMap, "k2")
	delete(testMap, "non_existent") // Safe no-op!
	fmt.Printf("After delete('k2'): %v (len=%d)\n", testMap, len(testMap))

	// clear() resets map elements while preserving allocated buckets (Go 1.21+)
	clear(testMap)
	fmt.Printf("After clear(): %v (len=%d, allocated buckets preserved)\n", testMap, len(testMap))
}
