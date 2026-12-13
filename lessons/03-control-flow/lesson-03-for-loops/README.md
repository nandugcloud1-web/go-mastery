# Module 3, Lesson 3: All Forms of `for` Loops — The Unified Looping Construct

- **Identifier:** `MOD-03-LES-03`
- **Difficulty:** Foundational
- **Prerequisites:** `MOD-03-LES-01` & `MOD-03-LES-02`
- **Estimated Study Time:** 25-30 minutes

---

## 1. Real-World Engineering Problem

In software programming, repetition is fundamental: polling a network socket until data arrives, processing a queue of batch records, retrying a transient database timeout, or running a background event loop:

- In **Java & C/C++**: Languages provide three separate looping constructs: `for (int i = 0; i < n; i++)`, `while (condition)`, and `do { ... } while (condition)`. Having three constructs introduces boilerplate and cognitive overhead.
- In **Python**: Developers use `for item in iterable:` and `while condition:`. Infinite loops require writing `while True:` (which is idiomatically checked dynamically).

Go follows its guiding principle of **orthogonality and radical simplicity**:
> **There is only ONE looping keyword in Go: `for`.**

Go has no `while` keyword and no `do-while` keyword. Every repetition pattern in computer science—from basic counter loops to while loops, retry loops, and infinite event loops—is expressed using variations of `for`.

---

## 2. The Three Forms of `for`

```text
┌─────────────────────────────────────────────────────────────┐
│                   The Universal 'for'                       │
└──────────────────────────────┬──────────────────────────────┘
                               │
       ┌───────────────────────┼───────────────────────┐
       ▼                       ▼                       ▼
[ 3-Component Form ]  [ Single-Condition Form ] [ Infinite Form ]
for init; cond; post   for condition {          for {
  // Classic counter     // Go's 'while' loop     // Infinite loop
```

---

### Form 1: The Classic 3-Component Loop
Used when you have a known start, a termination condition, and a step modifier:

```go
for i := 0; i < 5; i++ {
    fmt.Println(i)
}
```
- **Init statement (`i := 0`):** Executed once before the loop begins. Variable `i` is scoped strictly to the loop.
- **Condition (`i < 5`):** Evaluated before every iteration. If `false`, the loop terminates.
- **Post statement (`i++`):** Executed at the end of every iteration, before re-evaluating the condition.

---

### Form 2: The Single-Condition Loop (Go's `while`)
Used when you want to loop until a condition becomes `false` (e.g. reading from a buffer, exponential backoff, or numeric reduction):

```go
// In Python: while n > 0:
// In Java:   while (n > 0) { ... }
// In Go:
for n > 0 {
    fmt.Println(n)
    n /= 2
}
```
Simply omit the `init` and `post` statements and the semicolons.

---

### Form 3: The Infinite Loop
Used for long-running servers, worker goroutines, background monitors, and retry loops:

```go
// In Python: while True:
// In Java:   while (true) { ... }
// In Go:
for {
    msg := pollQueue()
    if msg == "SHUTDOWN" {
        break // Exits the loop!
    }
    process(msg)
}
```
An empty `for { ... }` loops unconditionally until a `break`, `return`, or `panic` occurs.

---

## 3. Loop Control: `break` and `continue`

- **`continue`**: Immediately halts the current iteration and jumps to the post statement (`i++` in 3-component loops) or re-evaluates the condition.
- **`break`**: Immediately terminates the innermost `for` loop and transfers control to the first statement following the loop's closing brace `}`.

```go
for i := 1; i <= 10; i++ {
    if i%2 == 0 {
        continue // Skip even numbers
    }
    if i > 7 {
        break // Stop loop once i exceeds 7
    }
    fmt.Println(i) // Prints 1, 3, 5, 7
}
```

---

## 4. Advanced: Multiple Variables in the Loop Header

Go allows multiple declarations in the initialization statement and multiple assignments in the post statement:

```go
// Two-pointer array traversal or string reversal:
for left, right := 0, len(items)-1; left < right; left, right = left+1, right-1 {
    // Both left and right move towards each other simultaneously!
}
```
Notice:
- `left, right := 0, len(items)-1` initializes two variables.
- `left, right = left+1, right-1` updates both variables in a single atomic assignment. (You cannot use `left++, right--` because `++` is a statement, not an expression!).

---

## 5. Scope Invariants & Common Traps

### 1. Loop Counter Scope
Variables declared in the init statement (`for i := 0; ...`) exist **only inside the loop**:
```go
for i := 0; i < 3; i++ {
    // i is valid here
}
// fmt.Println(i) // ❌ COMPILE ERROR: undefined: i
```

If you need the final value after the loop exits, declare the variable outside using `var` or `:=`:
```go
var lastIdx int
for lastIdx = 0; lastIdx < 10; lastIdx++ {
    if found(lastIdx) {
        break
    }
}
fmt.Println("Found at index:", lastIdx) // Valid!
```

---

## 6. Java and Python Comparison

| Feature | Go | Java | Python |
|---|---|---|---|
| **Loop keywords** | **`for` only** (1 keyword) | `for`, `while`, `do-while` (3 keywords) | `for`, `while` (2 keywords) |
| **`while` equivalent** | `for condition { ... }` | `while (condition) { ... }` | `while condition:` |
| **Infinite loop** | `for { ... }` | `while (true) { ... }` or `for (;;) { ... }` | `while True:` |
| **Parentheses** | **Forbidden** (`for i < 5`) | Mandatory (`for (int i=0; i<5; i++)`) | Optional (`while (i < 5):`) |
| **Braces `{ ... }`** | **Mandatory** | Optional for 1-line loops | Indentation-based |
| **`do-while` equivalent** | `for { ... if !cond { break } }` | `do { ... } while (cond);` | `while True: ... if not cond: break` |
