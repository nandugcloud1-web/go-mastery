# Exercises: Module 1, Lesson 5 (Go Modules & Package Boundaries)

These exercises test your understanding of Go modules, `go.mod`, module paths, and how the Go toolchain builds programs within a module context.

---

## Drill 1: Module Identity Inspection (`go list`)

### Objective
Query module metadata using the standard `go list` tool.

### Instructions
1. Open PowerShell at your project root (`C:\Users\HCR867\Documents\Learn\go-mastery`).
2. Run:
   ```powershell
   go list -m
   ```
   What does this command output?
3. Run:
   ```powershell
   go list -m -f "{{.GoVersion}}"
   ```
   What Go language version does your module target?

---

## Drill 2: Single-File Run vs. Module Package Run

### Objective
Observe how Go embeds module metadata when compiling a package inside a module versus running an isolated file.

### Instructions
1. Inspect the provided program in [exercises/01-environment/lesson-05-modules/main.go](C:/Users/HCR867/Documents/Learn/go-mastery/exercises/01-environment/lesson-05-modules/main.go).
2. Run it directly as a single file:
   ```powershell
   cd C:\Users\HCR867\Documents\Learn\go-mastery\exercises\01-environment\lesson-05-modules
   go run main.go
   ```
   Look at what is printed for `Main Module Path:`. (Notice it is blank!)
3. Now run it by specifying its **package path** relative to the module root:
   ```powershell
   cd C:\Users\HCR867\Documents\Learn\go-mastery
   go run .\exercises\01-environment\lesson-05-modules\
   ```
   Look at what is printed for `Main Module Path:` this time!
4. Answer: Why does running the directory path (`go run .\exercises\01-environment\lesson-05-modules\`) embed the module path (`go-mastery`), while running `go run main.go` left it blank?

---

## Drill 3: The Hygiene Audit (`go mod tidy`)

### Objective
Verify that your module manifest is clean and synchronized with all source files.

### Instructions
1. At the project root, run:
   ```powershell
   go mod tidy
   ```
2. Inspect [go.mod](C:/Users/HCR867/Documents/Learn/go-mastery/go.mod).
3. Why did `go mod tidy` not add any third-party dependencies to `go.mod`?
