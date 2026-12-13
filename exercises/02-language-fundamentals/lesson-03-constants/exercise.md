# Exercises: Module 2, Lesson 3 (Constants, Untyped Constants & Iota)

These exercises test your understanding of typed vs. untyped constants, compile-time evaluation rules, and the `iota` enumerator pattern.

---

## Exercise 1: Untyped Constants & Type Flexibility

### Objective
Demonstrate the type flexibility of untyped constants in [exercises/02-language-fundamentals/lesson-03-constants/main.go](C:/Users/HCR867/Documents/Learn/go-mastery/exercises/02-language-fundamentals/lesson-03-constants/main.go).

### Requirements
1. Declare an **untyped constant** named `DefaultMaxConnections = 5000`.
2. Declare three variables of different numeric types, assigning `DefaultMaxConnections` directly to each of them without any explicit type conversion (`int(...)`):
   - `var conns32 int32 = DefaultMaxConnections`
   - `var conns64 int64 = DefaultMaxConnections`
   - `var connsFloat float64 = DefaultMaxConnections`
3. Print all three variables and their types using `fmt.Printf("%v (%T)\n", ...)`.
4. Observe: Does the Go compiler complain about type mismatches? Why or why not?

---

## Exercise 2: Application Log Level Enum with `iota`

### Objective
Implement an idiomatic Go enumeration using `iota` with a safe zero value.

### Requirements
In your code:
1. Create a `const (...)` block defining log levels:
   - `LogLevelUnknown = iota` (value 0, represents an uninitialized or invalid level)
   - `LogLevelDebug` (value 1)
   - `LogLevelInfo` (value 2)
   - `LogLevelWarn` (value 3)
   - `LogLevelError` (value 4)
2. Print each log level name and its integer value:
   ```text
   Log Levels:
     Unknown: 0
     Debug:   1
     Info:    2
     Warn:    3
     Error:   4
   ```
3. Explain: Why is assigning `0` to `LogLevelUnknown` safer in Go than letting `LogLevelDebug` start at `0`? (Hint: Think about zero values from Lesson 2!)

---

## Exercise 3: Code Reading & Constant Legality

Examine the following declarations. Which specific line causes a compiler error, and why?

```go
1: const MaxUsers = 100
2: const WelcomeMsg = "Hello, " + "Gopher!"
3: const ProcessID = os.Getpid()
4: const BufferSize = 1024 * 64
```
- Line 1: Compiles or Error?
- Line 2: Compiles or Error?
- Line 3: Compiles or Error?
- Line 4: Compiles or Error?
