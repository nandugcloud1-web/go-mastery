# Module 3, Lesson 2: Switch Statements — Expression Switches, Tagless Switches, and Fallthrough

- **Identifier:** `MOD-03-LES-02`
- **Difficulty:** Foundational
- **Prerequisites:** `MOD-03-LES-01`
- **Estimated Study Time:** 25-30 minutes

---

## 1. Real-World Engineering Problem

In systems and API programming, code frequently dispatches logic based on HTTP status codes, command-line verbs, file extensions, or tiered business rules:

- In **Java & C/C++**: The traditional `switch` statement has a dangerous default: **fallthrough by default**. If a developer forgets a `break;` statement at the end of a `case`, execution silently leaks into the subsequent cases. This design has caused countless security vulnerabilities and logic bugs (e.g., Apple's famous SSL bug, or unintended permission escalations). Furthermore, older versions of Java restricted switches to constants or primitives only.
- In **Python**: Python historically had no `switch` statement at all, forcing developers to write long, repetitive `if ... elif ... elif ... else` ladders or dictionary dispatch tables (until `match/case` structural pattern matching was added in Python 3.10).

Go completely re-architected the `switch` statement to make it **safe, flexible, and expressive**:
- **Automatic Break:** Cases **never** fall through by default. No `break` statement is needed.
- **Multiple Case Values:** Cases can match multiple values separated by commas: `case "GET", "HEAD":`.
- **Cases Need Not Be Constants:** Go evaluates cases at runtime; cases can be variables or function calls.
- **Tagless Switches:** A `switch` without an expression acts as a clean, idiomatic replacement for complex `if-else-if` chains.
- **Switch with Initialization:** Tightly scope variables to the switch block.

---

## 2. The Two Forms of Switch in Go

### 1. Expression Switch
Matches an expression against case values:
```go
method := "GET"
switch method {
case "GET", "HEAD":
    fmt.Println("Read-only request")
case "POST", "PUT", "PATCH":
    fmt.Println("State mutation request")
case "DELETE":
    fmt.Println("Resource deletion request")
default:
    fmt.Println("Unsupported HTTP method")
}
```
**Key Invariants:**
1. No `break` required: as soon as a case matches, its body executes and the switch terminates.
2. Multiple values can be matched on a single line separated by commas.
3. Cases are evaluated top-to-bottom; the first match wins.

### 2. Tagless Switch (`switch true`)
When you omit the expression after `switch`, Go implicitly defaults to `switch true`.  
Each `case` evaluates an arbitrary boolean condition:

```go
score := 85

switch {
case score >= 90:
    fmt.Println("Grade A")
case score >= 80:
    fmt.Println("Grade B")
case score >= 70:
    fmt.Println("Grade C")
default:
    fmt.Println("Grade F")
}
```
**Why is this idiomatic?**  
It replaces long, repetitive `if-else-if-else` chains with aligned, clean case statements.

---

## 3. Switch with an Initialization Statement

Just like `if`, a `switch` can declare a scoped variable before the condition:

```go
// 'status' is scoped exclusively to this switch block!
switch status := checkService(); status {
case "healthy":
    fmt.Println("Service OK")
case "degraded":
    fmt.Println("Warning: Service degraded")
default:
    fmt.Println("Alert: Service down!")
}
// 'status' is destroyed here!
```

---

## 4. The Explicit `fallthrough` Keyword

If you specifically want a case to fall through to the next case, you must explicitly write `fallthrough`:

```go
switch level {
case 1:
    fmt.Println("Bronze")
    fallthrough // Moves to the next case!
case 2:
    fmt.Println("Silver")
    fallthrough
case 3:
    fmt.Println("Gold")
}
```

### ⚠️ CRITICAL WARNING ABOUT `fallthrough`:
`fallthrough` transfers control to the **first statement of the next case WITHOUT testing its condition**!
```go
num := 10
switch num {
case 10:
    fmt.Println("Ten")
    fallthrough
case 999:
    fmt.Println("Nine Nine Nine") // THIS PRINTS even though num is 10, not 999!
}
```
Because of this behavior, `fallthrough` is rarely used in production Go. Use comma-separated case lists (`case 1, 2, 3:`) instead of `fallthrough` whenever possible.

---

## 5. Breaking Out Early: The `break` Statement

Since Go cases break automatically, what does `break` do inside a switch?
It allows you to **exit the switch early** from within a case:

```go
switch status {
case "active":
    if !hasPermission {
        break // Exits the switch immediately!
    }
    processUserData()
}
```

---

## 6. Java and Python Comparison

| Feature | Go | Java | Python |
|---|---|---|---|
| **Default break** | **Automatic break** (never falls through) | Fallthrough by default (requires `break;`) | N/A (or `match/case` in 3.10+) |
| **Fallthrough** | Explicit `fallthrough` keyword only | Implicit by default | None |
| **Multiple matches** | Comma-separated: `case 1, 2, 3:` | Traditional multi-label or modern `case 1, 2 ->` | Pipe-separated: `case 1 | 2 | 3:` |
| **Tagless switch** | Native: `switch { case x > 0: ... }` | None (must use `if-else-if`) | None (must use `if-elif-else`) |
| **Initialization** | Built-in: `switch init; expr { ... }` | None | None |
| **Case expressions**| Evaluated dynamically at runtime | Historically constants/enums only | Structural patterns |
