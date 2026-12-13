// Milestone 2: Financial Calculation and Transaction Validation Engine (fincalc)
// Demonstrates mastery of Module 2: types, constants, iota, bitwise operations,
// UTF-8 runes, integer math, and built-ins.
package main

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// 1. Defined Types & Type Aliases
type Cents int64
type AccountID = string

// 2. Transaction Statuses (iota)
const (
	StatusUnknown = iota
	StatusPending
	StatusApproved
	StatusRejected
)

// 3. Security Bitmask Flags (iota bitshifts)
const (
	FlagKYCVerified  uint8 = 1 << iota // 0b0001 (1)
	FlagFundsCleared                   // 0b0010 (2)
	FlagFraudPassed                    // 0b0100 (4)
)

// 4. Untyped Constants
const (
	MinTransactionCents = 100
	MaxTransactionCents = 500_000
	BaseFeeCents        = 25
)

func main() {
	border := strings.Repeat("=", 50)
	fmt.Println(border)
	fmt.Println("  FINCALC — TRANSACTION VALIDATION ENGINE")
	fmt.Println(border)

	// Customer details
	customerName := "Dr. Renée 🚀"
	var account AccountID = "acc-84920"
	var balance Cents = 125_000 // $1,250.00
	var amount Cents = 45_000   // $450.00
	_ = amount                  // placeholder until implemented

	// Name length verification using utf8.RuneCountInString
	charCount := utf8.RuneCountInString(customerName)
	byteCount := len(customerName)
	fmt.Printf("Customer:           %s (%d chars, %d bytes)\n", customerName, charCount, byteCount)
	fmt.Printf("Account ID:         %s\n", account)
	fmt.Printf("Starting Balance:   $%d.%02d (%d cents)\n", balance/100, balance%100, balance)

	// TODO: Implement transaction security flags using bitwise operations
	// 1. Combine FlagKYCVerified | FlagFundsCleared
	var securityFlags uint8 = FlagKYCVerified | FlagFundsCleared
	fmt.Printf("Initial Security Flags: 0b%04b\n", securityFlags)
	// 2. Add FlagFraudPassed using |=
	securityFlags |= FlagFraudPassed
	fmt.Printf("Added Fraud Passed: 0b%04b\n", securityFlags)
	// 3. Test revoking FlagFundsCleared with &^= and checking state
	securityFlags &^= FlagFundsCleared
	fmt.Printf("Revoked Funds Cleared: 0b%04b\n", securityFlags)
	// 4. Restore FlagFundsCleared with |=
	securityFlags |= FlagFundsCleared
	fmt.Printf("Restored Funds Cleared: 0b%04b\n", securityFlags)

	// TODO: Calculate fee (1.5% of amount + BaseFeeCents)
	fee := Cents(float64(amount)*0.015) + BaseFeeCents
	if fee < 50 {
		fee = 50
	}
	if fee > 1000 {
		fee = 1000
	}
	// Clamp fee between 50 cents ($0.50) and 1000 cents ($10.00) using min and max
	fee = Cents(max(50, min(int(fee), 1000)))
	// TODO: Calculate newBalance = balance - amount - fee
	newBalance := balance - amount - fee
	// TODO: Output final statement with exact integer dollar formatting ($%d.%02d)
	fmt.Printf("Transaction Amount: $%d.%02d (%d cents)\n", amount/100, amount%100, amount)
	fmt.Printf("Transaction Fee:    $%d.%02d (%d cents)\n", fee/100, fee%100, fee)
	fmt.Printf("New Balance:        $%d.%02d (%d cents)\n", newBalance/100, newBalance%100, newBalance)

	fmt.Println(border)
}
