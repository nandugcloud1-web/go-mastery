# Module 1, Lesson 4: Essential Go CLI Tooling — `go doc`, `gofmt`, `go vet`, and Build Flags

---

### A. Lesson Identification
- **Module Number:** `01` (Introduction, Environment and Go Philosophy)
- **Lesson Number:** `MOD-01-LES-04`
- **Topic:** Built-In Developer Tooling: `go doc`, `gofmt`, `go vet`, and Linker Build Flags (`-ldflags`)
- **Difficulty Level:** Foundational
- **Prerequisites:** `MOD-01-LES-01` through `MOD-01-LES-03`
- **Learning Objectives:**
  1. Inspect documentation for any standard library package or function directly inside the terminal using `go doc`.
  2. Understand how `gofmt` eliminates code style debates across engineering teams.
  3. Use `go vet` to detect hidden bugs and formatting errors that the compiler allows.
  4. Inject dynamic metadata (such as version tags and commit hashes) at compile time using `-ldflags`.

---

### B. Real-World Problem
In large software engineering teams, tooling fragmentation causes immense friction:

- **In Python:** Teams spend countless hours debating code formatters (Black vs. Flake8 vs. Ruff), line lengths, and typing checkers (MyPy vs. Pyright). Generating documentation requires separate external tools (Sphinx, MkDocs) that quickly become outdated.
- **In Java:** Projects accumulate extensive build configurations in Maven or Gradle just to run style and bug checkers (Checkstyle, Spotless, SpotBugs, PMD). These external plugins often conflict with JDK versions and slow down CI builds.

Go eliminated this entire category of friction from day one by integrating **official code formatting, static analysis, and documentation inspection directly into the standard `go` toolchain**.

---

### C. Why the Concept Exists
1. **One True Style:** By providing `gofmt` as the official formatter, Go eliminated bike-shedding over whitespace, tabs, and indentation across the entire global ecosystem. Every open-source Go project looks like it was written by the same person.
2. **Instant Offline Documentation:** With `go doc`, you don't need a browser to look up function signatures or parameter descriptions. Code comments *are* the documentation.
3. **Static Sanity with `go vet`:** The compiler ensures type safety and syntax correctness, but `go vet` searches for suspicious logic (e.g. format verb mismatches, unreachable code) before code reaches production.

---

### D. Mental Model: The Standard Tooling Suite

```text
┌─────────────────────────────────────────────────────────────────┐
│                      The Standard Go CLI                        │
└────────────────────────────────┬────────────────────────────────┘
                                 │
         ┌───────────────┬───────┴───────┬───────────────┐
         ▼               ▼               ▼               ▼
    [ go doc ]      [ gofmt ]       [ go vet ]     [ -ldflags ]
   Terminal docs     Zero-debate    Static bug      Compile-time
   for any package   code styler    analyzer        metadata injection
```

---

### E. Toolchain Commands & Usage

#### 1. `go doc` (Terminal Documentation)
```powershell
# Read docs for an entire package
go doc fmt

# Read docs and signature for a specific function
go doc fmt.Printf

# Read docs for a specific variable or type
go doc os.Args
```

#### 2. `gofmt` (Automatic Code Formatting)
```powershell
# Format a specific file in place (overwrites file with clean formatting)
gofmt -w main.go

# Format all Go files in the current folder and subfolders
gofmt -w .
```
- Standard rules: Tabs for indentation, spaces for alignment. No configuration files needed.

#### 3. `go vet` (Static Bug Detection)
```powershell
# Vet a specific file
go vet main.go

# Vet all packages in the current module
go vet ./...
```
- Catches bugs that the compiler allows, such as passing a string to a `%d` format verb: `fmt.Printf("%d", "hello")`.

#### 4. Linker Flags (`-ldflags`)
When building production binaries, you often want to inject a build version or git commit hash into a package variable without hardcoding it in source code:
```powershell
go run -ldflags="-X main.Version=2.0.0-prod" main.go
```
The `-X` flag tells the linker: "Find the variable `Version` inside `package main`, and override its string value at compile time."

---

### F. Minimal Runnable Example

We have placed this demonstration in `lessons/01-environment/lesson-04-tooling/main.go`:

```go
package main

import (
	"fmt"
	"os"
	"runtime"
)

// Version represents the application version.
// It defaults to "1.0.0-dev", but can be overridden at build time via -ldflags!
var Version = "1.0.0-dev"

func main() {
	fmt.Println("==================================================")
	fmt.Println("  Go Mastery — Lesson 04: Developer Tooling")
	fmt.Println("==================================================")

	// Displaying metadata
	fmt.Printf("Application Version: %s\n", Version)
	fmt.Printf("Compiler Runtime:    %s\n", runtime.Version())
	fmt.Printf("Process ID:          %d\n", os.Getpid())

	// Formatting with %T to inspect types
	fmt.Printf("Type of Version:     %T\n", Version)
	fmt.Printf("Type of Process ID:  %T\n", os.Getpid())
	fmt.Println("==================================================")
}
```

#### Running normally:
```powershell
go run .\lessons\01-environment\lesson-04-tooling\main.go
```
*Output:*
```text
Application Version: 1.0.0-dev
```

#### Running with compile-time version injection:
```powershell
go run -ldflags="-X main.Version=2.5.0-prod" .\lessons\01-environment\lesson-04-tooling\main.go
```
*Output:*
```text
Application Version: 2.5.0-prod
```
The version string was updated dynamically by the linker with zero changes to source code.

---

### G. Internal Execution: How `go doc` Extracts Documentation
Go documentation is not stored in separate XML or Javadoc files:
1. When you write a comment immediately preceding a package, function, type, or package-level variable without an empty line between them, the Go parser (`go/parser`) attaches that comment to the node's AST (Abstract Syntax Tree).
2. When you run `go doc fmt.Printf`, the tool parses the package source in `$GOROOT/src/fmt/`, extracts the doc-comment attached to `func Printf`, and formats it in your terminal.
3. If code changes, the documentation is automatically up to date.

---

### H. Practical Implementation: Production Build Script
In real-world Go deployments (e.g., Kubernetes services or CLI utilities like Docker and Terraform), build scripts inject metadata and strip debug tables to create compact production binaries:

```powershell
# Compile a lean production binary with stripped symbols (-s -w) and injected version:
go build -ldflags="-s -w -X main.Version=v1.4.0" -o release.exe main.go
```
- `-s`: Disables symbol table generation.
- `-w`: Disables DWARF debugging information.
- Result: Binary file size is reduced by ~30%, and the version is baked in permanently.

---

### I. Incorrect vs. Correct Practice

#### ❌ Incorrect (Ignoring Static Analysis):
```go
// Compiles fine, but causes silent runtime formatting bugs:
pid := os.Getpid()
fmt.Printf("Process ID: %s\n", pid) // Wrong verb: %s for int!
```

####  Correct (Validated with `go vet`):
```go
// Running `go vet` catches this instantly:
// "fmt.Printf format %s has arg pid of wrong type int"
pid := os.Getpid()
fmt.Printf("Process ID: %d\n", pid) // Correct: %d for int
```

---

### J. Java and Python Comparison

| Feature | Go | Java | Python |
|---|---|---|---|
| **Code Formatter** | Built-in standard tool: `gofmt` (no debates) | Third-party plugins (Spotless, Checkstyle) | Third-party packages (Black, Ruff, autopep8) |
| **Static Analyzer** | Built-in: `go vet` | Third-party (SpotBugs, SonarQube, ErrorProne) | Third-party (Flake8, Pylint, Ruff) |
| **Terminal Docs** | Built-in: `go doc <target>` | External `javadoc` HTML generation | `pydoc <target>` / `help()` |
| **Build Metadata** | Native linker injection: `-ldflags "-X ..."` | Resource bundle / Maven filtering / `.properties` | Runtime file generation / `__version__.py` |

---

### K. Engineering Decisions
- **Always run `gofmt -w .` before git commits:** This ensures clean, uniform diffs across PRs.
- **Run `go vet ./...` in CI:** Treat any `go vet` finding as a build breaker.
- **Use `-ldflags "-s -w"` for release builds:** Use it when shipping customer-facing CLIs or lean Docker images. Keep debug symbols in development builds so stack traces contain full line numbers and variable details for debuggers like Delve.

---

### L. Hands-On Exercises: Tooling Drills

We have prepared your exercise workspace at:
- **Exercise Spec:** `exercises/01-environment/lesson-04-tooling/exercise.md`
- **Target File:** `exercises/01-environment/lesson-04-tooling/main.go`

All tasks use the tools taught in this lesson:

#### Drill 1: Terminal Documentation (`go doc`)
Run these commands in PowerShell and note the outputs:
```powershell
go doc os.Exit
go doc fmt.Println
```
What parameter does `os.Exit` take, and what does `fmt.Println` return?

#### Drill 2: Automated Formatting (`gofmt`) & Bug Catching (`go vet`)
1. Open `exercises/01-environment/lesson-04-tooling/main.go`. Notice the deliberately messy, uneven indentation.
2. Format the file in place:
   ```powershell
   cd C:\Users\HCR867\Documents\Learn\go-mastery\exercises\01-environment\lesson-04-tooling
   gofmt -w main.go
   ```
   Open the file and see how `gofmt` cleaned up the formatting automatically.
3. Run the static analyzer:
   ```powershell
   go vet main.go
   ```
   Read the warning emitted for line 16.
4. Fix the format verb in `main.go` and re-run `go vet main.go` until it reports zero warnings.

#### Drill 3: Build-Time Version Injection (`-ldflags`)
1. Run the program normally:
   ```powershell
   go run main.go
   ```
   Observe the default version (`0.1.0-alpha`).
2. Run it with a new version injected at compile time:
   ```powershell
   go run -ldflags="-X main.Version=1.0.0-production" main.go
   ```
   Verify that `App Version` changed without editing the source code.

---

### M. Knowledge Verification

Answer these three questions:

1. **`go doc` vs. Browser:** Why is `go doc` considered superior for day-to-day coding compared to searching online documentation? Where does `go doc` get its information?
2. **`gofmt` Philosophy:** Why does `gofmt` not provide configuration flags for customizable tab widths or brace placements?
3. **`go vet` vs. Compiler:** If a Go program compiles without any errors, why should you still run `go vet`? What kind of problems does `go vet` catch that the compiler ignores?

---

### N. Summary
- **Key Takeaways:** Go ships with built-in tools for formatting (`gofmt`), static analysis (`go vet`), and documentation (`go doc`). Linker flags (`-ldflags`) enable compile-time variable injection.
- **Rule of Thumb:** Configure your editor to run `gofmt` on save, and always run `go vet ./...` before pushing commits.
- **What Comes Next:** `MOD-01-LES-05`: Modules and Dependencies — `go mod init`, `go.mod`, `go.sum`, and external dependencies, followed by the **Module 1 Milestone Project** (Portable System Information CLI).

---

**Next step:** Run the drills in `exercises/01-environment/lesson-04-tooling/exercise.md` and reply with your answers to the Knowledge Verification questions!