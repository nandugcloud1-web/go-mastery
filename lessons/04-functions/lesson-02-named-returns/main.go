package main

import "fmt"

// divideNamed demonstrates named return values.
// The return values (quotient, remainder, ok) are declared as variables at the function level
// and automatically initialized to their zero values (0, 0, false).
func divideNamed(dividend, divisor int) (quotient, remainder int, ok bool) {
	if divisor == 0 {
		// ok is already false, quotient and remainder are 0
		return // naked return: returns current values of quotient, remainder, ok
	}
	quotient = dividend / divisor
	remainder = dividend % divisor
	ok = true
	return // naked return
}

// divideExplicit demonstrates named return variables used purely for documentation,
// but with explicit return values (recommended by Go style guidelines for clarity).
func divideExplicit(dividend, divisor int) (quotient, remainder int, ok bool) {
	if divisor == 0 {
		return 0, 0, false
	}
	q := dividend / divisor
	r := dividend % divisor
	return q, r, true // explicit return overrides named variables
}

// BAD: Demonstrates the shadowing trap with named returns and naked return.
// When an inner block uses ':=', it creates a new variable, shadowing the return variable!
func buggyDiscount(originalPrice int, isMember bool) (finalPrice int) {
	if isMember {
		// BUG: 'finalPrice :=' shadows the named return variable 'finalPrice'!
		finalPrice := originalPrice - (originalPrice * 20 / 100)
		fmt.Printf("  [Inside member block] Shadowed local finalPrice = %d\n", finalPrice)
	} else {
		finalPrice = originalPrice
	}
	return // BUG: Returns outer 'finalPrice', which is still 0 if isMember was true!
}

// FIXED: Use assignment '=' instead of short declaration ':=' to assign to the named return.
func fixedDiscount(originalPrice int, isMember bool) (finalPrice int) {
	if isMember {
		finalPrice = originalPrice - (originalPrice * 20 / 100) // '=' modifies the return variable
	} else {
		finalPrice = originalPrice
	}
	return finalPrice // Explicit return is best practice
}

func main() {
	fmt.Println("=== Demo 1: Named Return Values with Naked Return ===")
	q, r, ok := divideNamed(22, 5)
	fmt.Printf("22 / 5 => quotient: %d, remainder: %d, ok: %t\n", q, r, ok)

	_, _, okZero := divideNamed(10, 0)
	fmt.Printf("10 / 0 => ok: %t (zero values returned)\n\n", okZero)

	fmt.Println("=== Demo 2: Named Returns for Documentation with Explicit Return ===")
	q2, r2, ok2 := divideExplicit(22, 5)
	fmt.Printf("22 / 5 => quotient: %d, remainder: %d, ok: %t\n\n", q2, r2, ok2)

	fmt.Println("=== Demo 3: The Dangerous Shadowing Trap ===")
	price := 1000 // $10.00
	buggyResult := buggyDiscount(price, true)
	fmt.Printf("Buggy Discount for Member: $%d (Expected $800! Got 0 due to shadowing)\n\n", buggyResult)

	fixedResult := fixedDiscount(price, true)
	fmt.Printf("Fixed Discount for Member: $%d (Correct!)\n", fixedResult)
}
