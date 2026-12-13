# Exercises: Module 1, Lesson 4 (Developer Tooling: doc, fmt, vet, ldflags)

These exercises test your ability to use Go's built-in developer tooling to inspect documentation, format code, catch subtle bugs with static analysis, and inject metadata at build time.

---

## Drill 1: Terminal Documentation (`go doc`)

### Objective
Learn to read package documentation directly from your terminal.

### Instructions
1. Run `go doc` to inspect `os.Exit`:
   ```powershell
   go doc os.Exit
   ```
   What parameter does `os.Exit` take, and what happens to deferred functions when it is called?
2. Run `go doc` to inspect `fmt.Println`:
   ```powershell
   go doc fmt.Println
   ```
   What does `fmt.Println` return?

---

## Drill 2: Code Formatting (`gofmt`) & Bug Catching (`go vet`)

### Objective
Experience automatic code formatting and static analysis bug detection.

### Instructions
1. Open [exercises/01-environment/lesson-04-tooling/main.go](C:/Users/HCR867/Documents/Learn/go-mastery/exercises/01-environment/lesson-04-tooling/main.go). Notice the deliberately messy indentation and spacing.
2. Format the file in place by running:
   ```powershell
   cd C:\Users\HCR867\Documents\Learn\go-mastery\exercises\01-environment\lesson-04-tooling
   gofmt -w main.go
   ```
   Observe how the code is instantly reorganized into canonical Go style.
3. Now run the static analysis tool:
   ```powershell
   go vet main.go
   ```
   Look at the warning produced. Notice that the compiler would let this run, but `go vet` flags it as a defect!
4. Fix the format specifier in `main.go` and re-run `go vet main.go` until it reports zero warnings.

---

## Drill 3: Build-Time Metadata Injection (`-ldflags`)

### Objective
Inject a production release version into a compiled binary without modifying source code.

### Instructions
1. Run the program normally:
   ```powershell
   go run main.go
   ```
   Observe the default output: `App Version: 0.1.0-alpha`.
2. Now run the program injecting a new version string at compile time:
   ```powershell
   go run -ldflags="-X main.Version=1.0.0-production" main.go
   ```
3. Observe what happens to `App Version`.
4. Compile it to an executable with stripped symbols:
   ```powershell
   go build -ldflags="-s -w -X main.Version=1.0.0-production" -o app.exe main.go
   .\app.exe
   Remove-Item app.exe
   ```
