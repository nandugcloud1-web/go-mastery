# Exercises: Module 1, Lesson 3 (Anatomy of a Go Program)

These exercises test your understanding of Go file structure, `package main`, `import`, `init()`, `main()`, `os.Args`, and `fmt.Printf`.

---

## Exercise 1: The Argument Inspector CLI

### Objective
Build a small CLI program in [exercises/01-environment/lesson-03-anatomy/main.go](C:/Users/HCR867/Documents/Learn/go-mastery/exercises/01-environment/lesson-03-anatomy/main.go) that reads command-line arguments using `os.Args` and formats output using `fmt.Printf`.

### Requirements
1. Must belong to `package main`.
2. Must import `fmt` and `os`.
3. Print:
   - The binary path: `os.Args[0]` using `fmt.Printf("Program: %s\n", os.Args[0])`.
   - The total argument count excluding the program name: `len(os.Args) - 1`.
4. If `len(os.Args) > 1`, print:
   - `fmt.Printf("First argument: %s\n", os.Args[1])`
5. Test it in PowerShell:
   ```powershell
   go run main.go hello world
   ```

---

## Exercise 2: Verifying the Execution Lifecycle with `init()`

### Objective
Demonstrate Go's deterministic initialization lifecycle by adding an `init()` function.

### Requirements
1. In your program, add:
   ```go
   func init() {
       fmt.Println("[BOOT] Checking system configuration...")
   }
   ```
2. In `func main()`, print:
   ```go
   fmt.Println("[RUNNING] Application started.")
   ```
3. Run the program. Notice which message appears first.
4. Experiment: Try placing the `func init()` **below** `func main()` in your file. Does the output order change? Why or why not?

---

## Exercise 3: Code Reading & Debugging (Spot the Errors)

Examine the following code snippet. It has **3 separate errors** that prevent it from compiling. Identify all three:

```go
package main

import (
    "fmt"
    "os"
    "time"
)

func main() 
{
    fmt.Printf("Hello %d\n", "world")
}
```
1. Error 1:
2. Error 2:
3. Error 3 (formatting mismatch or compiler error):
