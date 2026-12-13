// Package main demonstrates Go's switch statements: expression switches,
// automatic break behavior, multiple case expressions, tagless switches,
// switch-with-initialization, and explicit fallthrough.
package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("==================================================")
	fmt.Println("  Go Mastery — Module 3, Lesson 2: Switch Statements")
	fmt.Println("==================================================")

	// 1. Classic Expression Switch & Automatic Break
	// In Go, cases DO NOT fall through by default! No 'break' statement is needed.
	day := "Saturday"
	fmt.Printf("1. Expression Switch with Multiple Case Values for '%s':\n", day)
	switch day {
	case "Monday", "Tuesday", "Wednesday", "Thursday", "Friday":
		fmt.Println("   Weekday: Back to work!")
	case "Saturday", "Sunday":
		fmt.Println("   Weekend: Time to rest and code Go!")
	default:
		fmt.Println("   Unknown day of the week.")
	}

	// 2. Switch with Initialization Statement
	// 'hour' is scoped exclusively to this switch block!
	fmt.Println("\n2. Switch with Initialization:")
	switch hour := time.Now().Hour(); {
	case hour < 12:
		fmt.Printf("   Good morning! Current hour is %d.\n", hour)
	case hour < 18:
		fmt.Printf("   Good afternoon! Current hour is %d.\n", hour)
	default:
		fmt.Printf("   Good evening! Current hour is %d.\n", hour)
	}

	// 3. Tagless Switch (Cleaner than long if-else-if chains)
	// 'switch' with no expression defaults to 'switch true'.
	// Each case evaluates an arbitrary boolean condition!
	score := 85
	fmt.Printf("\n3. Tagless Switch for Score %d:\n", score)
	switch {
	case score >= 90:
		fmt.Println("   Grade: A (Distinction)")
	case score >= 80:
		fmt.Println("   Grade: B (First Class)")
	case score >= 70:
		fmt.Println("   Grade: C (Pass)")
	default:
		fmt.Println("   Grade: F (Fail)")
	}

	// 4. Explicit 'fallthrough' Keyword
	// If you explicitly WANT fallthrough, you must write 'fallthrough'.
	// CRITICAL: 'fallthrough' transfers execution to the next case WITHOUT checking its condition!
	level := 1
	fmt.Printf("\n4. Explicit Fallthrough (Starting at Level %d):\n", level)
	switch level {
	case 1:
		fmt.Println("   Level 1: Basic features unlocked.")
		fallthrough // Executes the body of case 2 without checking!
	case 2:
		fmt.Println("   Level 2: Advanced features unlocked.")
		fallthrough // Executes the body of case 3 without checking!
	case 3:
		fmt.Println("   Level 3: Administrator access granted.")
	}
	fmt.Println("==================================================")
}
