# Module 1, Lesson 4: Essential Go CLI Tooling — go doc, gofmt, go vet, and Build Flags

- **Identifier:** `MOD-01-LES-04`
- **Difficulty:** Foundational
- **Prerequisites:** `MOD-01-LES-01` through `MOD-01-LES-03`
- **Estimated Study Time:** 25-30 minutes

---

## 1. Real-World Engineering Problem

In large engineering organizations, tooling fragmentation causes immense friction:

- In **Python**: Teams spend countless hours arguing over code formatting (tabs vs. spaces, line length), linting configurations (Flake8 vs. Ruff vs. Black vs. Pylint), and type-checking tools (MyPy vs. Pyright). Documentation must be generated via external tools (Sphinx, MkDocs) that fall out of sync with code.
- In **Java**: Builds rely on external plugins (Checkstyle, Spotless, PMD, SpotBugs, JavaDoc). Integrating these into Maven or Gradle builds introduces configuration complexity, version conflicts, and slower CI pipelines.

Go eliminated this entire class of problems from day one by baking **canonical formatting, static analysis, and documentation tools directly into the core `go` binary**.

---

## 2. The Four Pillars of the Go Toolchain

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

## 3. Tool 1: `go doc` — Documentation at Your Fingertips

Instead of searching the internet or switching to a web browser, `go doc` queries documentation directly from the standard library or any installed package on your machine:

```powershell
# 1. View documentation for an entire package
go doc fmt

# 2. View documentation for a specific function
go doc fmt.Printf

# 3. View documentation for a standard variable
go doc os.Args
```

### How `go doc` Works:
`go doc` extracts comments placed directly above package declarations, types, and functions. In Go, code comments **are** the documentation:
```go
// Version represents the application version.
var Version = "1.0.0"
```
Running `go doc main.Version` displays that comment directly.

---

## 4. Tool 2: `gofmt` — Zero Style Debates

In Go, there is exactly **one** official formatting style. There are no configurable options for tab sizes, bracket placement, or spacing.

- **`gofmt -d <file.go>`**: Prints a diff of formatting changes without modifying the file.
- **`gofmt -w <file.go>`**: Formats the file **in-place** (rewrites it).
- **`gofmt -w .`**: Recursively formats all Go files in the current directory and subdirectories.

Every Go editor (VS Code, GoLand) runs `gofmt` automatically on save. The Go community famously says:
> *"Gofmt's style is nobody's favorite, yet gofmt is everybody's favorite."* — Rob Pike

---

## 5. Tool 3: `go vet` — Static Bug Detection

`go vet` analyzes Go source code and reports suspicious, non-fatal constructs that compile successfully but are almost certainly bugs:

```powershell
go vet ./...
```

### What `go vet` Catches:
1. **Format String Mismatches:**
   ```go
   // Compiles without error, but go vet catches it immediately:
   fmt.Printf("Count: %s\n", 42) // printf: %s format reads arg of type int
   ```
2. **Unreachable Code:** Code placed after an unconditional `return` or `os.Exit`.
3. **Misplaced Build Tags:** Syntax mistakes in `//go:build` directives.
4. **Suspicious Concurrency Constructs:** Passing mutexes by value or shadowed variables in closures.

Running `go vet` is standard practice before committing code and is a mandatory gate in every Go CI/CD pipeline.

---

## 6. Tool 4: Useful Compilation Flags

When compiling with `go build` or running with `go run`, several flags are essential in production:

### 1. Custom Binary Output (`-o`)
```powershell
go build -o bin/server.exe main.go
```

### 2. Verbose Output (`-v`)
Prints the name of packages as they are compiled:
```powershell
go build -v main.go
```

### 3. Build-Time Variable Injection (`-ldflags "-X ..."`)
In production, you want binaries to report their exact Git commit, build timestamp, or release version without hardcoding them in source files. Go's linker (`ldflags`) allows injecting string values at compile time:

```powershell
go run -ldflags="-X main.Version=2.5.0-prod" main.go
```
The linker replaces the string value of `main.Version` before emitting the binary.

### 4. Stripping Debug Information (`-ldflags "-s -w"`)
To reduce binary size for production Docker containers, you can strip the symbol table (`-s`) and DWARF debugging information (`-w`):
```powershell
go build -ldflags="-s -w" -o release.exe main.go
```
This typically reduces binary size by 25% to 35% with zero loss of execution speed.
