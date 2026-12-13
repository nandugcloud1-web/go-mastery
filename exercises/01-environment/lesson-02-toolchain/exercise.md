# Exercises: Module 1, Lesson 2 (Toolchain Architecture & Binary Lifecycle)

These exercises are hands-on toolchain drills. You will explore compilation, linking, and environment paths using terminal commands and guided code inspection without needing any unlearned Go syntax.

---

## Drill 1: Environment Path Verification

### Objective
Verify and understand the four fundamental environment directories on your machine.

### Instructions
1. Open PowerShell and run:
   ```powershell
   go env GOROOT GOPATH GOCACHE GOMODCACHE
   ```
2. In your notes or response, list the 4 paths output by the tool and briefly describe what Go stores in each of them.

---

## Drill 2: Observing Binary Execution (`go run` vs `go build`)

### Objective
Observe directly where Go runs code when you use `go run` versus where it places a compiled binary when you use `go build`.

### Instructions
1. Inspect the provided program in [exercises/01-environment/lesson-02-toolchain/main.go](C:/Users/HCR867/Documents/Learn/go-mastery/exercises/01-environment/lesson-02-toolchain/main.go).
2. Navigate to that directory in your terminal:
   ```powershell
   cd C:\Users\HCR867\Documents\Learn\go-mastery\exercises\01-environment\lesson-02-toolchain
   ```
3. Run the program directly using `go run`:
   ```powershell
   go run main.go
   ```
   Note the path printed under `Executing Binary:`.
4. Now compile the program into a standalone executable using `go build`:
   ```powershell
   go build -o my-tool.exe main.go
   ```
5. Run the generated executable:
   ```powershell
   .\my-tool.exe
   ```
   Note the path printed under `Executing Binary:`.
6. Answer: Why did `go run` print a path inside `AppData\Local\Temp` while `go build` printed a path in your current folder?

---

## Drill 3: Peeking Under the Hood with `-x`

### Objective
See the Go compiler and linker in action.

### Instructions
1. Run the build command with the `-x` (print execution commands) flag:
   ```powershell
   go build -x -o debug.exe main.go
   ```
2. Observe the terminal output. Notice how Go:
   - Invokes the `compile` tool on your source file.
   - Invokes the `link` tool to bundle your code with the Go runtime.
3. Clean up the generated `.exe` files after completing the drill:
   ```powershell
   Remove-Item my-tool.exe, debug.exe
   ```
