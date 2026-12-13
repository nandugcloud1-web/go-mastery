# Exercises: Module 2, Lesson 7 (Operators, Bitwise & Built-In Functions)

These exercises test your mastery of Go's operator precedence, the increment statement invariant, bitwise bit-clearing (`&^`), and modern built-in functions.

---

## Exercise 1: Statement Invariant & Precedence Calculation

### Objective
Practice writing valid increment statements and exploring Go's 5-level precedence rules in [exercises/02-language-fundamentals/lesson-07-operators/main.go](C:/Users/HCR867/Documents/Learn/go-mastery/exercises/02-language-fundamentals/lesson-07-operators/main.go).

### Requirements
1. Declare `counter := 50`.
2. Increment `counter` using `counter++` as a standalone statement on its own line.
3. Decrement `counter` using `counter--`.
4. Calculate the result of this expression without parentheses:
   ```go
   val := 10 + 5 * 2
   ```
   Print `val` and verify whether multiplication executes before addition according to Go's 5-level precedence table.

---

## Exercise 2: Permission Flags & Bit Clear (`&^`)

### Objective
Implement a classic permission-flag system using binary bitwise operations and the bit-clear operator.

### Requirements
1. Define the following bitmask constants:
   ```go
   const (
       ReadPermission  = 0b0001 // 1
       WritePermission = 0b0010 // 2
       AdminPermission = 0b0100 // 4
   )
   ```
2. In `main()`:
   - Create a user with all three permissions combined using bitwise OR (`|`):
     `var userPerms uint8 = ReadPermission | WritePermission | AdminPermission`
   - Print `userPerms` in binary format: `fmt.Printf("Initial: 0b%04b\n", userPerms)`
   - Revoke the `AdminPermission` using the **Bit Clear operator (`&^`)**:
     `userPerms = userPerms &^ AdminPermission`
   - Print `userPerms` in binary format and verify that the third bit was cleared:
     `fmt.Printf("Revoked Admin: 0b%04b\n", userPerms)`
   - Check if the user still has `ReadPermission` using bitwise AND (`&`):
     `hasRead := (userPerms & ReadPermission) != 0`
     Print `hasRead`.

---

## Exercise 3: Modern Built-Ins (`min`, `max`, `len`)

### Objective
Use Go's built-in functions without importing external packages.

### Requirements
1. Given four numbers: `140, 25, 890, 64`.
2. Find the lowest number using built-in `min(...)`.
3. Find the highest number using built-in `max(...)`.
4. Print both values.

---

## Exercise 4: Code Reading (Increment Statement Bug)

Look at the following lines of code. Will they compile? If not, identify the exact compilation error:

```go
1: package main
2: 
3: import "fmt"
4: 
5: func main() {
6:     i := 0
7:     fmt.Println(i++)
8: }
```
- Does line 7 compile? Why or why not?
- How must you write this code in Go to print the incremented value?
