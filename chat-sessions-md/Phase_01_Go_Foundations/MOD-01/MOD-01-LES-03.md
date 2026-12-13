# Module 1, Lesson 3: Anatomy of a Go Program — Packages, Imports, and Lifecycle

---

### A. Lesson Identification
- **Module Number:** `01` (Introduction, Environment and Go Philosophy)
- **Lesson Number:** `MOD-01-LES-03`
- **Topic:** Anatomy of a Go Program: `package main`, `import`, `init()`, `func main()`, and the Execution Lifecycle
- **Difficulty Level:** Foundational
- **Prerequisites:** `MOD-01-LES-01` & `MOD-01-LES-02`
- **Learning Objectives:**
  1. Master the 4 ordered structural sections of every Go source file.
  2. Understand the special role of `package main` and `func main()`.
  3. Learn how `import` works and why unused imports cause build failures.
  4. Understand the execution lifecycle: package-level initialization, `init()`, and `main()`.
  5. Inspect command-line arguments using `os.Args`.
  6. Use `fmt.Println` and formatted printing with `fmt.Printf` (%s, %d, %v).

---

### B. Real-World Problem
In any software project, execution begins somewhere. However, languages make very different decisions about how programs start, how code is grouped, and how dependencies are loaded:

- **In Java:** Every file must be wrapped in a `class`. File names must match the public class name, and execution begins inside a verbose method signature: `public static void main(String[] args)`. Classes are loaded dynamically into memory as referenced, making startup latency variable.
- **In Python:** Files are interpreted top-to-bottom. Any code written at the top level of a file executes immediately upon `import`. To prevent unwanted side-effects during an import, Python developers must use the idiom `if __name__ == "__main__":`. This makes initialization order fragile.

Go rejects both of these approaches. Go programs are composed of explicit **packages**, and execution follows a strictly defined, deterministic **initialization lifecycle**.

---

### C. Why the Concept Exists
1. **Explicit Packages:** Go does not require code to be wrapped inside artificial classes or objects. Functions can live directly at the package level.
2. **Deterministic Startup:** In server systems and CLI tools, you must be certain that database connection pools, configuration files, and flags are validated *before* the application starts accepting traffic. Go's initialization sequence guarantees this order.
3. **Zero Dead Imports:** By refusing to compile files with unused imports, Go guarantees that your binaries never bloat with unused dependencies.

---

### D. Mental Model: Anatomy & Program Lifecycle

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

#### The Execution Sequence:
```text
1. Global Variables / Constants Initialized
                    │
                    ▼
2. All init() Functions Run Automatically
   (Runs sequentially in order of definition)
                    │
                    ▼
3. func main() Runs on the Main Goroutine
                    │
                    ▼
4. Program Terminates
   (Exit code 0 by default; or os.Exit(code))
```

---

### E. Syntax and Language Rules

#### 1. Package Declaration
```go
package main
```
- Every Go file begins with `package <name>`.
- `package main` is special: it tells the compiler to build an **executable binary** instead of a reusable library package.

#### 2. Grouped (Factored) Imports
```go
import (
    "fmt"
    "os"
)
```
- Grouping imports inside parentheses `( ... )` is the standard idiomatic style in Go.
- **Strict Rule:** If you import a package (e.g. `"os"`) and do not use it in that file, the compiler throws an error: `"os" imported and not used`.

#### 3. The `init()` Function
```go
func init() {
    // runs automatically before main()
}
```
- Takes **no arguments** and returns **no values**.
- Runs once automatically before `func main()`.
- You cannot call `init()` manually from your code.

#### 4. The Entry Point: `func main()`
```go
func main() {
    // program starts here
}
```
- Unlike Java (`public static void main(String[] args)`), Go's `main()` takes **no parameters** and returns **no exit code**.
- When `main()` finishes, the program terminates immediately.

#### 5. Command-Line Arguments: `os.Args`
Since `main()` takes no parameters, Go provides command-line arguments through the standard library package `os`:
- `os.Args` is a list (slice) of strings.
- `os.Args[0]` is the name/path of the executing program itself.
- `os.Args[1]` through `os.Args[n-1]` are the arguments provided by the user.
- `len(os.Args)` returns the total number of elements.

#### 6. Formatted Output: `fmt.Printf`
The `fmt` package provides formatted output using format verbs:
- `%s`: format as a string
- `%d`: format as an integer
- `%v`: format in default representation ("v" for value)
- `\n`: newline

```go
fmt.Printf("User: %s | ID: %d\n", "Alice", 42)
```

---

### F. Minimal Runnable Example

We have placed this working demonstration in `lessons/01-environment/lesson-03-anatomy/main.go`:

```go
package main

import (
	"fmt"
	"os"
	"time"
)

// init() runs automatically before main()
func init() {
	fmt.Println("[Lifecycle] 1. init() executed: preparing runtime environment.")
}

func main() {
	fmt.Println("[Lifecycle] 2. main() started.")

	// Accessing program name and arguments via os.Args
	programName := os.Args[0]
	argCount := len(os.Args)

	fmt.Printf("[Arguments] Program Binary: %s\n", programName)
	fmt.Printf("[Arguments] Total Elements in os.Args: %d\n", argCount)

	// Formatted time output
	currentTime := time.Now().Format("15:04:05")
	fmt.Printf("[Execution] Current Time: %s\n", currentTime)

	fmt.Println("[Lifecycle] 3. main() completed. Program will now exit.")
}
```

#### Running it with arguments:
```powershell
go run .\lessons\01-environment\lesson-03-anatomy\main.go dev cluster-alpha
```

#### Output:
```text
[Lifecycle] 1. init() executed: preparing runtime environment.
[Lifecycle] 2. main() started.
[Arguments] Program Binary: C:\Users\HCR867\AppData\Local\Temp\go-build434927991\b001\exe\main.exe
[Arguments] Total Elements in os.Args: 3
[Execution] Current Time: 19:45:09
[Lifecycle] 3. main() completed. Program will now exit with code 0.
```

Notice:
- `init()` printed first, before anything inside `main()` ran.
- `len(os.Args)` is `3`: `os.Args[0]` is the binary path, `os.Args[1]` is `"dev"`, and `os.Args[2]` is `"cluster-alpha"`.

---

### G. Internal Execution: Startup & Teardown
When the OS executes a Go binary:
1. The OS kernel loads the binary and transfers control to the Go runtime entry point (`_rt0_amd64` on Windows x64).
2. The runtime allocates the initial stack, initializes the memory allocator, creates the garbage collector threads, and configures the M:N scheduler.
3. The runtime creates the **main goroutine** and schedules it.
4. The main goroutine initializes package-level variables and executes all `init()` functions.
5. The main goroutine calls `main.main()`.
6. When `main.main()` finishes, the runtime executes `exit(0)`. Any other goroutines running in the background are immediately terminated.

---

### H. Practical Implementation: Argument Validation

Here is how a real-world Go CLI validates arguments before proceeding:

```go
package main

import (
	"fmt"
	"os"
)

func main() {
	// Require at least one user argument (len(os.Args) must be >= 2)
	if len(os.Args) < 2 {
		fmt.Printf("Usage: %s <environment-name>\n", os.Args[0])
		os.Exit(1) // Exit with non-zero status code on error
	}

	envName := os.Args[1]
	fmt.Printf("Deploying to environment: %s\n", envName)
}
```

---

### I. Incorrect vs. Correct Implementation

#### ❌ Incorrect (Java / Python habits):
```go
package main

import (
    "fmt"
    "time" // ERROR: imported and not used
)

// ERROR: Go main() takes no parameters!
func main(args []string) { 
    // ERROR: %d is for integers, not strings!
    fmt.Printf("Name: %d\n", "Alice") 
}
```

####  Correct (Idiomatic Go):
```go
package main

import (
    "fmt"
    "os"
)

func main() {
    // Takes no parameters; accesses os.Args directly
    // Uses %s for strings, %d for integers
    fmt.Printf("Program: %s | Args: %d\n", os.Args[0], len(os.Args)-1)
}
```

---

### J. Java and Python Comparison

| Feature | Go | Java | Python |
|---|---|---|---|
| **Class requirement** | No classes required; functions live in packages | Everything must be inside a `class` | Functions live at module level |
| **Main entry point** | `func main()` (no params, no return) | `public static void main(String[] args)` | `if __name__ == "__main__":` block |
| **CLI arguments** | `os.Args` slice (`[]string`) | `args` array passed into `main` | `sys.argv` list |
| **Pre-main initialization** | `func init()` (automatic, deterministic) | `static { ... }` static initializers | Module top-level statements run upon import |
| **Unused imports** | Compile-time fatal error | Compiler warning / IDE warning | Allowed at runtime; silently ignored |

---

### K. Engineering Decisions
- **When to use `init()`:** For lightweight initialization, such as validating that critical environment variables exist, registering database drivers, or pre-computing lookup tables.
- **When NOT to use `init()`:** Avoid running heavy computations, network calls, or complex logic inside `init()`. Because `init()` takes no arguments and returns no error, failure inside `init()` can only result in a panic, making your application difficult to test.
- **Exit codes:** Normal termination returns exit code `0`. For errors, explicitly call `os.Exit(1)`.

---

### L. Hands-On Exercises

Your exercise workspace has been created at:
- **Exercise Spec:** `exercises/01-environment/lesson-03-anatomy/exercise.md`
- **Starter File:** `exercises/01-environment/lesson-03-anatomy/main.go`

All required syntax has been taught in this lesson (`package main`, `import`, `func init()`, `func main()`, `os.Args`, `len()`, and `fmt.Printf`).

#### Exercise 1: The Argument Inspector CLI
In `exercises/01-environment/lesson-03-anatomy/main.go`:
1. Print the program name using `os.Args[0]`.
2. Print the total count of user-provided arguments (`len(os.Args) - 1`).
3. If `len(os.Args) > 1`, print the first argument (`os.Args[1]`).
4. Test it in PowerShell:
   ```powershell
   go run .\exercises\01-environment\lesson-03-anatomy\main.go staging cluster-01
   ```

#### Exercise 2: Verifying `init()` Execution Order
1. Add an `init()` function that prints `"[BOOT] System initializing"`.
2. In `main()`, print `"[RUNNING] System ready"`.
3. Try moving `func init()` **below** `func main()` in your file. Does `init()` still run first? Why?

#### Exercise 3: Code Reading & Bug Hunting
Identify the **3 separate errors** that prevent this snippet from compiling:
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

---

### M. Knowledge Verification
1. Why does Go require the opening brace `{` to be on the same line as `func main()` instead of on a new line?
2. If you pass two arguments to your program: `go run main.go alpha beta`, what will `len(os.Args)` return, and why?
3. What is the difference between `fmt.Println` and `fmt.Printf`? When would you use `%s` vs `%d`?

---

### N. Summary
- **Key Takeaways:** Every executable belongs to `package main` with an entry point at `func main()`. `init()` runs before `main()`. Arguments are accessed via `os.Args`. Unused imports cause compile errors.
- **Rule of Thumb:** Keep `init()` functions minimal; use `os.Args` to read CLI parameters, and always format strings with `%s` and numbers with `%d` in `fmt.Printf`.
- **What Comes Next:** `MOD-01-LES-04`: Essential Go CLI Tooling (`go doc`, `gofmt`, `go vet`, and build flags).

---

**Next step:** Implement the exercises in `exercises/01-environment/lesson-03-anatomy/main.go`, test them with `go run`, and reply with your findings and answers to the Knowledge Verification questions!