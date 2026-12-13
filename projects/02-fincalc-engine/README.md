# Milestone 2: Financial Calculation and Transaction Validation Engine (`MOD-02-PROJ`)

This is the capstone project for **Module 2 (Variables, Constants, and Primitive Data Types)**. It synthesizes all language fundamentals mastered across Lessons 1 through 7 into a robust, domain-safe financial transaction engine.

---

## 1. Project Background & Engineering Goal

Financial and payment systems (like Stripe, PayPal, or core banking engines) require absolute mathematical precision and strict domain boundaries:
1. **No Floating-Point Money:** Floating-point numbers (`float64`) accumulate rounding errors. All monetary balances and fees must be modeled in **integer cents (`int64`)**.
2. **Domain-Safe Types:** Balances must use a defined type `type Cents int64` to prevent accidentally mixing raw integers with currency units.
3. **Transaction Statuses via `iota`:** States must use compile-time constants starting with an explicit unknown/invalid zero value (`StatusUnknown = iota`).
4. **Validation Flags via Bitmasks:** Security checks (KYC verified, sufficient funds, fraud cleared) must be stored in a single byte using bitwise flags (`|`, `&`, `&^`).
5. **Character & Name Validation:** Customer names and descriptions must be validated using `utf8.RuneCountInString` to support international Unicode characters.
6. **Built-in Boundaries:** Daily transaction fees and limits must use built-in `min` and `max`.

---

## 2. Requirements Specification

Implement the engine in [projects/02-fincalc-engine/main.go](C:/Users/HCR867/Documents/Learn/go-mastery/projects/02-fincalc-engine/main.go):

### 1. Types & Constants
- **Defined Type:** `type Cents int64`
- **Type Alias:** `type AccountID = string`
- **Transaction Statuses (using `iota`):**
  ```go
  const (
      StatusUnknown = iota // 0: uninitialized / invalid
      StatusPending        // 1
      StatusApproved       // 2
      StatusRejected       // 3
  )
  ```
- **Validation Bitmask Flags (using `iota` and bitshifts):**
  ```go
  const (
      FlagKYCVerified   uint8 = 1 << iota // 0b0001 (1)
      FlagFundsCleared                    // 0b0010 (2)
      FlagFraudPassed                     // 0b0100 (4)
  )
  ```
- **Untyped Constants:**
  - `MinTransactionCents = 100` ($1.00)
  - `MaxTransactionCents = 500_000` ($5,000.00)
  - `BaseFeeCents = 25` ($0.25 fixed fee)

### 2. Transaction Workflow in `main()`
1. Define a customer account:
   - Account ID: `"acc-84920"`
   - Customer Name: `"Dr. Renée 🚀"`
   - Starting Balance: `$1,250.00` (stored as `125_000` Cents)
2. Define a transaction:
   - Requested Amount: `$450.00` (stored as `45_000` Cents)
3. Validate Customer Name:
   - Check that the customer name has at least 3 Unicode characters using `utf8.RuneCountInString`.
4. Run Security Flags:
   - Start with KYC and Funds flags set: `flags := FlagKYCVerified | FlagFundsCleared`
   - Run a fraud check. If cleared, set the flag: `flags |= FlagFraudPassed`
   - Suppose a compliance issue occurs: revoke `FlagFundsCleared` using the **bit clear operator (`&^=`)**.
   - Verify if all 3 flags are present. If `FlagFundsCleared` is missing, mark transaction status as `StatusRejected`.
   - Restore the funds flag (`flags |= FlagFundsCleared`) so the transaction can proceed.
5. Calculate Fees and New Balance:
   - Calculate a 1.5% fee on the transaction amount: `fee := Cents(amount * 15 / 1000) + BaseFeeCents`
   - Ensure the fee is between `$0.50` (`50` cents) and `$10.00` (`1000` cents) using built-in `min` and `max`.
   - Deduct transaction amount and fee from balance: `newBalance := balance - amount - fee`
6. Output a Clean Financial Statement:
   - Display customer name, account ID, requested amount, fee, final balance, and final status.
   - Format cents into dollars and cents: `$XX.YY` using `%d.%02d` with integer division (`/ 100`) and modulo (`% 100`).

---

## 3. Example Expected Output

```text
==================================================
  FINCALC — TRANSACTION VALIDATION ENGINE
==================================================
Customer:           Dr. Renée 🚀 (12 chars, 16 bytes)
Account ID:         acc-84920
Starting Balance:   $1250.00 (125000 cents)

Transaction Amount: $450.00 (45000 cents)
Calculated Fee:     $7.00 (700 cents)
Security Flags:     0b00000111 (KYC, Funds, Fraud Cleared)
Status:             APPROVED (Code: 2)

Final Balance:      $793.00 (79300 cents)
==================================================
Status: Exact integer arithmetic verified. Zero floating-point drift.
```
