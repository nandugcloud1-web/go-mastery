// Exercise workspace for MOD-02-LES-06: Defined Types vs. Type Aliases.
package main

import (
	"fmt"
)

// TODO: Declare defined types USD and EUR for Exercise 1
type USD int64
type EUR int64

// TODO: Declare type alias OrderID for Exercise 2
type OrderID string

func main() {
	fmt.Println("=== Module 2, Lesson 6: Defined Types Workspace ===")

	// --- Exercise 1: Domain-Safe Currency Model ---
	// TODO: Declare walletUSD (USD) and invoiceEUR (EUR)
	walletUSD := USD(1000)
	invoiceEUR := EUR(200)
	// TODO: Convert invoiceEUR to USD (USD(invoiceEUR * 110 / 100))
	convertedUSD := USD(invoiceEUR * 110 / 100)
	// TODO: Compute remainingUSD and print with %v (%T)
	remainingUSD := walletUSD - convertedUSD
	fmt.Printf("%v (%T)\n", remainingUSD, remainingUSD)

	// --- Exercise 2: Type Alias Interchangeability ---
	// TODO: Declare id (OrderID) and raw (string)
	id := OrderID("ord-987")
	raw := "ord-988"
	// TODO: Assign id = raw without type conversion and print
	id = OrderID(raw)
	fmt.Printf("%v (%T)\n", id, id)
}
