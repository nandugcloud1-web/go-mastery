package main

import "fmt"

// TODO: Exercise 1 - Implement TryDeposit and Deposit
// 1. func TryDeposit(balance, amount int)
// 2. func Deposit(balance, amount int) int

// TODO: Exercise 2 - Define AccountState enum and Transition function
type AccountState int

const (
	StateInactive AccountState = iota
	StateActive
	StateSuspended
	StateClosed
)

// func Transition(current AccountState, action string) (AccountState, bool)

// TODO: Exercise 3 - Implement traceArg and ExecuteOrder
// func traceArg(label string, value int) int
// func ExecuteOrder(first, second, third int) int

func main() {
	fmt.Println("=== Module 4, Lesson 3 Exercises ===")

	// Test Exercise 1: Pass-by-value drill

	// Test Exercise 2: State transition machine

	// Test Exercise 3: Evaluation order
}
