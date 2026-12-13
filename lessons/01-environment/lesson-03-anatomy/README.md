# Module 1, Lesson 3: Anatomy of a Go Program — Packages, Imports, and Lifecycle

- **Identifier:** `MOD-01-LES-03`
- **Difficulty:** Foundational
- **Prerequisites:** `MOD-01-LES-01` & `MOD-01-LES-02`
- **Estimated Study Time:** 25-30 minutes

---

## 1. Real-World Engineering Problem

In any software project, execution begins somewhere. However, languages make very different decisions about how programs start, how code is grouped, and how dependencies are loaded:

- In **Java**: Every file must declare a class (`public class Main`), file names must match the public class name, and execution begins inside a boilerplate method signature: `public static void main(String[] args)`. Classes are loaded dynamically into memory as referenced, making startup latency variable.
- In **Python**: Files are interpreted top-to-bottom. Any code written at the top-level of a file executes immediately upon `import`. To prevent side effects during import, Python developers must write the idiom `if __name__ == "__main__":`. This makes initialization order fragile and dependent on import sequences.
- In **C/C++**: The preprocessor blindly replaces `#include` directives with file text, multiplying compilation times and creating symbol collisions.

Go rejects all of these paradigms. Go programs are built of explicit, modular **packages**, and execution follows a strictly defined, deterministic **initialization lifecycle**.

---

## 2. The Four Anatomical Parts of Every Go File

Every single `.go` source file consists of four ordered sections:

```text
┌────────────────────────────────────────────────────────┐
│ 1. Package Declaration   (package main)                │
├────────────────────────────────────────────────────────┤
│ 2. Import Declarations    (import "fmt")               │
├────────────────────────────────────────────────────────┤
│ 3. Package-Level State    (var, const - if any)        │
├────────────────────────────────────────────────────────┤
│ 4. Functions & Types      (func init, func main, etc.) │
└────────────────────────────────────────────────────────┘
```

### 1. Package Clause
```go
package main
```
- Every Go file belongs to a package.
- `package main` is a special reserved package name in Go: it tells the compiler that this code should be compiled into a **standalone executable binary**, rather than a shared library.

### 2. Import Declarations
```go
import (
    "fmt"
    "os"
)
```
- We bring external code into our file using `import`.
- Factored (grouped) parentheses are the idiomatic style for multiple imports.
- **Strict Rule:** If you import a package and do not use it, the compiler **refuses to build**. There is no dead import bloat in Go.

### 3. Special Function: `init()`
```go
func init() {
    // runs automatically before main()
}
```
- Takes no parameters and returns nothing.
- Runs automatically once when the package is initialized, before `main()` starts.
- Used for verifying configuration, initializing tables, or environment checks.

### 4. Special Entry Function: `main()`
```go
func main() {
    // program entry point
}
```
- The primary entry point for `package main`.
- It takes **no arguments** and returns **no exit code**.
- When `main()` returns, the entire program terminates immediately.

---

## 3. The Program Lifecycle: What Happens When Go Starts?

Execution in Go is strictly deterministic:

```text
1. Global Constants & Variables Initialized
   (Evaluated in dependency order)
                 │
                 ▼
2. All init() Functions Execute
   (Runs sequentially in the order defined)
                 │
                 ▼
3. func main() Runs on the Main Goroutine
                 │
                 ▼
4. Program Terminates
   (Exit code 0 by default; or os.Exit(code))
```

---

## 4. How Go Handles Command-Line Arguments: `os.Args`

In Java, arguments are passed into `main(String[] args)`.  
In Python, arguments are accessed via `sys.argv`.  

In Go, `func main()` takes no arguments. Instead, the standard library package `os` provides `os.Args`:
- `os.Args` is a slice (list) of strings: `[]string`.
- `os.Args[0]` is always the path or name of the executing binary itself.
- `os.Args[1]` through `os.Args[n-1]` are the command-line parameters passed by the user.
- `len(os.Args)` returns the total number of elements.

---

## 5. Printing in Go: `fmt.Println`, `fmt.Print`, and `fmt.Printf`

The `fmt` package (short for "format") is Go's I/O workhorse:

1. **`fmt.Println(...)`**: Prints values separated by spaces and appends a newline `\n`.
2. **`fmt.Print(...)`**: Prints values without adding spaces or newlines unless explicitly provided.
3. **`fmt.Printf(format, ...)`**: Prints formatted text using **verbs**:
   - `%s`: formats a string.
   - `%d`: formats an integer (base 10).
   - `%f` or `%.2f`: formats a float.
   - `%v`: formats any value in its default representation ("v" stands for value).
   - `%T`: formats the **type** of the value (e.g., `string`, `int`).
   - `\n`: adds a newline character.

---

## 6. Minimal Runnable Example

Look at [lessons/01-environment/lesson-03-anatomy/main.go](C:/Users/HCR867/Documents/Learn/go-mastery/lessons/01-environment/lesson-03-anatomy/main.go):

```go
package main

import (
	"fmt"
	"os"
)

func init() {
	fmt.Println("Step 1: init() executes before main()")
}

func main() {
	fmt.Println("Step 2: main() begins execution")

	// os.Args[0] is the program binary name
	fmt.Printf("Binary name: %s\n", os.Args[0])
	fmt.Printf("Number of arguments: %d\n", len(os.Args))
}
```

#### Running it with arguments:
```powershell
go run .\lessons\01-environment\lesson-03-anatomy\main.go production east-us
```

#### Output:
```text
Step 1: init() executes before main()
Step 2: main() begins execution
Binary name: C:\Users\...\main.exe
Number of arguments: 3
```
Notice that `os.Args` has length 3: `[0]` is the binary, `[1]` is `"production"`, and `[2]` is `"east-us"`.
