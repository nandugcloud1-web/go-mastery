package main

import "fmt"

// Transformer is a defined function type that accepts an int and returns an int.
type Transformer func(int) int

// applyOperation accepts a function as a parameter (higher-order function).
func applyOperation(val int, op Transformer) int {
	return op(val)
}

// makeCounter demonstrates a closure returning an anonymous function.
// The returned function "closes over" the local variable 'count'.
// Even after makeCounter returns, 'count' survives on the heap!
func makeCounter(initial int) func() int {
	count := initial

	return func() int {
		count++
		return count
	}
}

// makeAccount demonstrates multiple closures sharing the EXACT same captured variable.
func makeAccount(initialBalance int) (deposit func(amount int) int, withdraw func(amount int) (int, bool)) {
	balance := initialBalance

	deposit = func(amount int) int {
		if amount > 0 {
			balance += amount
		}
		return balance
	}

	withdraw = func(amount int) (int, bool) {
		if amount <= 0 || amount > balance {
			return balance, false
		}
		balance -= amount
		return balance, true
	}

	return deposit, withdraw
}

func main() {
	fmt.Println("=== Demo 1: First-Class Functions as Variables ===")
	// Anonymous function assigned to a local variable
	double := func(x int) int {
		return x * 2
	}
	res1 := applyOperation(21, double)
	fmt.Printf("applyOperation(21, double) = %d\n", res1)

	// Passing an inline anonymous function
	res2 := applyOperation(100, func(x int) int {
		return x + 50
	})
	fmt.Printf("applyOperation(100, +50) = %d\n\n", res2)

	fmt.Println("=== Demo 2: Immediately Invoked Function Expression (IIFE) ===")
	func(lang string) {
		fmt.Printf("Initialized temporary context for: %s\n\n", lang)
	}("Go 1.27")

	fmt.Println("=== Demo 3: Closures and State Encapsulation ===")
	counterA := makeCounter(0)
	counterB := makeCounter(100)

	fmt.Printf("Counter A: %d\n", counterA()) // 1
	fmt.Printf("Counter A: %d\n", counterA()) // 2
	fmt.Printf("Counter B: %d\n", counterB()) // 101
	fmt.Printf("Counter A: %d\n", counterA()) // 3
	fmt.Printf("Counter B: %d\n\n", counterB()) // 102

	fmt.Println("=== Demo 4: Shared Captured State across Multiple Closures ===")
	deposit, withdraw := makeAccount(1000)

	newBal := deposit(500)
	fmt.Printf("Deposited $500 -> Balance: $%d\n", newBal)

	balAfterW, ok := withdraw(300)
	fmt.Printf("Withdrew  $300 -> Balance: $%d (success: %t)\n", balAfterW, ok)

	failBal, okFail := withdraw(5000)
	fmt.Printf("Withdrew $5000 -> Balance: $%d (success: %t - rejected!)\n", failBal, okFail)
}
