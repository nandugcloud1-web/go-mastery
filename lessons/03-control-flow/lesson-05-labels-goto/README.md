# Module 3, Lesson 5: `break`, `continue`, Labels, `goto`, and Unreachable Code

- **Identifier:** `MOD-03-LES-05`
- **Difficulty:** Foundational
- **Prerequisites:** `MOD-03-LES-01` through `MOD-03-LES-04`
- **Estimated Study Time:** 25-30 minutes

---

## 1. Real-World Engineering Problem

In systems engineering, control flow frequently involves nested structures:
- Searching for a transaction in a matrix of multi-account ledgers.
- Running an infinite command-processing loop with an internal `switch` statement.
- State machines that parse complex binary protocols.

In these scenarios, developers face two major bugs:
1. **The Switch Inside a Loop Trap:** If you put a `switch` inside a `for` loop, calling `break` inside a `case` **only breaks out of the switch, NOT the loop**! The loop continues running, creating unexpected infinite loops or missed termination conditions.
2. **Exiting Deeply Nested Loops:** In Python, breaking out of a nested loop requires setting helper boolean flags (`found = True; break`) and checking them in every enclosing loop.

Go provides a clean, native mechanism to solve both problems: **Labeled Statements**.

---

## 2. Labels with `break` and `continue`

A label is an identifier followed by a colon (e.g. `SearchLoop:`, `MainLoop:`) placed immediately before a `for`, `switch`, or `select` statement.

### 1. Breaking an Outer Loop from Inside a Nested Loop:
```go
Outer:
    for i := 0; i < 5; i++ {
        for j := 0; j < 5; j++ {
            if i*j == 6 {
                break Outer // Exits BOTH loops immediately!
            }
        }
    }
```

### 2. The Switch Inside a Loop Trap:
```go
WorkerLoop:
    for {
        cmd := getNextCommand()
        switch cmd {
        case "RUN":
            execute()
        case "STOP":
            // A bare 'break' here would ONLY exit the switch!
            // 'break WorkerLoop' breaks out of the 'for' loop entirely:
            break WorkerLoop 
        }
    }
```

### 3. Labeled `continue`:
```go
RowLoop:
    for row := 0; row < 3; row++ {
        for col := 0; col < 3; col++ {
            if shouldSkipRow(row) {
                continue RowLoop // Immediately jumps to next iteration of RowLoop!
            }
        }
    }
```

---

## 3. The `goto` Statement & Scope Invariants

Go includes `goto`, but restricts it strictly to prevent unsafe jumps:

1. **Function-Local:** A `goto` can only jump to a label **within the same function**. You cannot jump into another function.
2. **No Jumping Over Declarations:** A `goto` statement **CANNOT jump over a variable declaration**:
   ```go
   goto Skip
   // ❌ COMPILE ERROR: goto Skip jumps over declaration of x
   x := 42 
   Skip:
   ```
   Why? Because jumping past `x := 42` would leave `x` in an uninitialized state for any code following `Skip:`. Go's compiler strictly rejects this.
3. **No Jumping Into Inner Blocks:** A `goto` outside a block cannot jump into an inner block.

### When is `goto` acceptable in production Go?
While rarely used in general business logic, `goto` is idiomatically used in:
- High-performance parsers and lexers (state machine transitions).
- Complex error cleanup routines when `defer` has too much overhead.

---

## 4. Unreachable Code Enforcement

The Go compiler analyzes control flow to detect statements that can never be executed. A statement is a **terminating statement** if it is:
- A `return` statement.
- A call to the built-in function `panic()`.
- A `for` loop with no condition and no `break` referring to the loop.
- A `goto` statement.

If you place code immediately following a terminating statement, the compiler rejects it:
```go
func test() int {
    return 10
    // ❌ COMPILE ERROR: unreachable code
    fmt.Println("Done") 
}
```

---

## 5. Java and Python Comparison

| Feature | Go | Java | Python |
|---|---|---|---|
| **Labeled `break`** | `break Label` (exits labeled `for`/`switch`) | `break label;` (exits labeled block) | Does not exist (must use flags or functions) |
| **Labeled `continue`** | `continue Label` | `continue label;` | Does not exist |
| **`goto` keyword** | Supported with strict scope constraints | Reserved keyword, but not implemented | Does not exist |
| **Breaking loop from switch**| Requires labeled `break` | Requires labeled `break` | N/A |
| **Unreachable code** | Strict compile-time error | Strict compile-time error | Allowed (executed or warned at runtime) |
