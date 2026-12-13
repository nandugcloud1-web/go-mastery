# Module 3, Lesson 1: Control Flow — If, Else, and Initialization Statements

- **Identifier:** `MOD-03-LES-01`
- **Difficulty:** Foundational
- **Prerequisites:** Modules 1 and 2
- **Estimated Study Time:** 25-30 minutes

---

## 1. Real-World Engineering Problem

In production codebases, two major sources of bugs related to conditional branching are:
1. **Variable Scope Leakage:** In Java and Python, if you declare a variable to capture the result of a function call before an `if` check:
   ```python
   result = fetch_data()
   if result is not None:
       process(result)
   # 'result' remains in scope for the rest of the 500-line function!
   # Other code can accidentally reuse or mutate stale data.
   ```
2. **Deep Arrow Anti-Pattern (Pyramid of Doom):** When developers write deep nested `if/else` ladders:
   ```java
   if (isAuthenticated) {
       if (hasPermission) {
           if (isAccountActive) {
               // Actual business logic indented 4 levels deep!
           } else { throw new InactiveException(); }
       } else { throw new PermissionException(); }
   } else { throw new AuthException(); }
   ```

Go solves both problems with two foundational language designs:
- **`if` with an initialization statement (`if init; condition { ... }`)**: Limits variable scope strictly to the decision block.
- **The "Line of Sight" principle**: Idiomatic Go avoids `else` blocks and uses guard clauses to keep the successful business logic left-aligned.

---

## 2. Strict Boolean Conditions (No "Truthy" or "Falsy")

In Python, JavaScript, and C, non-boolean expressions can be evaluated in conditional checks:
```python
# In Python:
count = 0
if not count: # 0 is considered "falsy"
    print("Zero")
```

In Go, **all conditions MUST evaluate to the strict boolean type `bool`**:
```go
count := 0

// ❌ COMPILE ERROR: non-boolean condition (type int) used as if condition
if count { ... } 

// ❌ COMPILE ERROR: non-boolean condition (type string) used as if condition
if str { ... }

//  CORRECT: Explicit comparison
if count == 0 { ... }
if str != "" { ... }
```
Why? It prevents accidental type coercion bugs and guarantees that conditionals can only execute based on explicit logical truth.

---

## 3. Go's Signature Feature: The If-With-Initialization Statement

Go allows an optional initialization statement before the condition, separated by a semicolon `;`:

```text
┌─────────────────────────────────────────────────────────────┐
│                 if-with-initialization                      │
│                                                             │
│       if   [ init statement ]  ;  [ condition ]  {          │
│                statements                                   │
│       }                                                     │
└─────────────────────────────────────────────────────────────┘
```

### Example:
```go
if hostname, err := os.Hostname(); err != nil {
    fmt.Printf("Failed to get hostname: %v\n", err)
} else {
    fmt.Printf("Running on: %s\n", hostname)
}

// ❌ COMPILE ERROR: undefined: hostname
// Neither 'hostname' nor 'err' leak into the surrounding scope!
```

### Scope Rule of If-With-Init:
Variables declared in the initialization statement exist **only within the `if` block and any attached `else if` or `else` blocks**. As soon as the entire conditional statement concludes, the variables are destroyed.

---

## 4. The Idiomatic "Line of Sight" Principle (Guard Clauses)

In Java and Python, developers frequently nest the main logic inside an `if` block with error handling in the `else` block:

```go
// ❌ NON-IDIOMATIC GO (Deep nesting):
func HandleRequest(user *User) error {
    if user != nil {
        if user.IsActive {
            // Main business logic nested 2 tabs deep...
            return nil
        } else {
            return errors.New("user inactive")
        }
    } else {
        return errors.New("user nil")
    }
}
```

### The Idiomatic Go Way (Keep the "Happy Path" Left-Aligned):
In Go, we handle errors as early guard clauses and return immediately. We avoid `else` whenever possible:

```go
//  IDIOMATIC GO (Linear, left-aligned, zero nesting):
func HandleRequest(user *User) error {
    if user == nil {
        return errors.New("user nil") // Early return!
    }

    if !user.IsActive {
        return errors.New("user inactive") // Early return!
    }

    // The "Happy Path" is completely left-aligned and unobstructed:
    process(user)
    return nil
}
```

---

## 5. Short-Circuit Boolean Evaluation (`&&` and `||`)

Go guarantees standard left-to-right short-circuit evaluation:
- In `A && B`: If `A` is `false`, `B` is **never evaluated**.
- In `A || B`: If `A` is `true`, `B` is **never evaluated**.

This allows writing defensive guards in a single line:
```go
// Safe: (10 / divisor) is NEVER executed if divisor == 0!
if divisor != 0 && (10 / divisor) > 2 {
    fmt.Println("Result is greater than 2")
}
```

---

## 6. Java and Python Comparison

| Feature | Go | Java | Python |
|---|---|---|---|
| **`if` with initialization** | Built-in: `if x := fn(); x > 0` | None (Java 14 pattern matching has limited scope) | Assignment expression (walrus operator `if (x := fn()):`) |
| **Truthy / Falsy values** | None; conditions must be `bool` | None; conditions must be `boolean` | Extensive (`0`, `""`, `[]`, `None` are falsy) |
| **Parentheses around condition**| **Forbidden / unidiomatic** (`if x > 0`) | Mandatory (`if (x > 0)`) | Optional (`if x > 0:`) |
| **Braces `{ ... }`** | **Mandatory**, even for 1-line statements | Optional for 1-line statements (causes "goto fail" bugs) | Uses indentation instead of braces |
| **Happy path style** | Left-aligned guard clauses (avoid `else`) | Often deep nested `if/else` hierarchies | Guard clauses or `try/except` |
