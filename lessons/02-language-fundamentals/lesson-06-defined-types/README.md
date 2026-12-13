# Module 2, Lesson 6: Defined Types vs. Type Aliases

- **Identifier:** `MOD-02-LES-06`
- **Difficulty:** Foundational
- **Prerequisites:** `MOD-02-LES-01` through `MOD-02-LES-05`
- **Estimated Study Time:** 25-30 minutes

---

## 1. Real-World Engineering Problem

In large-scale domain modeling, primitive obsession (using raw primitives like `float64` or `string` for everything) causes catastrophic bugs:

- **The $327 Million Mars Climate Orbiter Crash (1999):** NASA lost the Mars Climate Orbiter spacecraft because ground software written by Lockheed Martin produced thruster impulse values in imperial **pound-force-seconds**, while NASA's navigation computer expected metric **newton-seconds**. Both values were represented as standard floating-point numbers. Because the types were identical primitives, the compiler could not detect the unit mismatch, and the orbiter was destroyed.
- **The Financial Currency Disaster:** If a bank transaction engine uses raw `int64` for all currency amounts, a developer can accidentally write:
  ```go
  totalBalance := usdBalance + eurBalance // ❌ Logically catastrophic, but compiles if both are int64!
  ```
- In **Java**: To fix this, you have to create a wrapper class (`class USD { private final long cents; ... }`). This creates heap allocations, object header overhead, and garbage collection pressure for every transaction.
- In **Python**: `typing.NewType` exists, but it is merely an optional linter hint. At runtime, Python treats `USD(100) + EUR(50)` as normal numbers with zero enforcement.

Go solves this with **Defined Types**: compile-time type safety with **zero runtime overhead**.

---

## 2. Defined Types (`type NewType UnderlyingType`)

A **defined type** creates a brand-new, distinct type based on an underlying type:

```go
type USD int64
type EUR int64
```
- Both `USD` and `EUR` have the **underlying type** `int64`.
- However, to the Go compiler, `USD` and `EUR` are **completely different types**:

```go
var wallet USD = 500
var bill EUR = 200

// ❌ COMPILE ERROR: invalid operation: wallet + bill (mismatched types USD and EUR)
total := wallet + bill 
```
The compiler catches the domain error at build time!

### Interacting with Constants & Conversions:
- Untyped numeric constants still adapt cleanly: `wallet += 50` (works!).
- Explicit conversions are allowed because both types share the underlying type `int64`:
  ```go
  var amount int64 = int64(wallet) // Converts USD to int64
  var converted USD = USD(100)     // Converts int64 to USD
  ```

---

## 3. Type Aliases (`type Alias = ExistingType`)

Notice the equals sign (`=`):
```go
type UserID = string // Type Alias!
```

A **type alias** does NOT create a new type. It creates an **alternate name (synonym)** for an existing type:
- `UserID` and `string` are **100% identical and interchangeable**.
- No conversion is required:
  ```go
  var id UserID = "usr-123"
  var s string = id // VALID! No conversion needed.
  ```

### Built-in Type Aliases You Already Know:
- **`byte`** is an alias for `uint8` (`type byte = uint8`)
- **`rune`** is an alias for `int32` (`type rune = int32`)
- **`any`** is an alias for `interface{}` (`type any = interface{}`)

### Why did Go introduce Type Aliases?
Type aliases were introduced in Go 1.9 to support **large-scale codebase refactoring**. When moving a type from `package old` to `package new`, a type alias in `package old` (`type Target = new.Target`) allows thousands of dependent packages to continue compiling without breaking all callers simultaneously.

---

## 4. Key Differences Summary

| Feature | Defined Type (`type T U`) | Type Alias (`type T = U`) |
|---|---|---|
| **Syntax** | `type Meters float64` (no `=`) | `type Length = float64` (has `=`) |
| **Type Identity** | Creates a **new, distinct type** | An **alternate name** for the same type |
| **Assignability** | Requires explicit conversion (`Meters(x)`) | Freely interchangeable without conversion |
| **Method Attachment** | You can define custom methods on it | Cannot define new methods directly |
| **Runtime Cost** | **Zero** (exact same memory layout as underlying) | **Zero** |
| **Primary Use Case**| Domain modeling, unit safety, strong typing | Codebase refactoring and migration |

---

## 5. Java and Python Comparison

| Characteristic | Go | Java | Python |
|---|---|---|---|
| **Strong type aliases** | `type USD int64` (Distinct type, 0 memory overhead) | Requires `class USD { long val; }` (Heap object overhead) | `NewType('USD', int)` (Linter only, ignored at runtime) |
| **Type synonyms** | `type ID = string` | None (all classes are distinct nominal types) | `ID = str` (Simple variable assignment) |
| **Compilation check** | Strict compile-time rejection of mismatched units | Compile-time rejection only with object wrappers | No compile-time enforcement without external tools |
