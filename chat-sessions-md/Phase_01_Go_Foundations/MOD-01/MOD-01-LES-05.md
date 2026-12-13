# Module 1, Lesson 5: Go Modules and Dependencies — `go.mod`, `go.sum`, and Package Boundaries

---

### A. Lesson Identification
- **Module Number:** `01` (Introduction, Environment and Go Philosophy)
- **Lesson Number:** `MOD-01-LES-05`
- **Topic:** Go Modules and Dependencies: `go mod init`, `go.mod`, `go.sum`, and Package Boundaries
- **Difficulty Level:** Foundational
- **Prerequisites:** `MOD-01-LES-01` through `MOD-01-LES-04`
- **Learning Objectives:**
  1. Understand what a Go module is and why it defines the boundary for packages.
  2. Master the roles of `go.mod` and `go.sum`.
  3. Understand how `go.sum` protects against supply-chain attacks via cryptographic checksums.
  4. Learn the essential module management commands: `go mod init`, `go mod tidy`, and `go list -m`.
  5. Understand Minimal Version Selection (MVS) compared to Maven and npm/pip.

---

### B. Real-World Problem
In modern software engineering, dependency management is notoriously fragile:

- **In Python:** `requirements.txt` does not guarantee deterministic builds. If an upstream dependency releases a backwards-incompatible patch, running `pip install` on a new server can break production. While `pip freeze` and `poetry.lock` were created to address this, dependency resolution remains slow and complex.
- **In Java:** Maven (`pom.xml`) and Gradle manage dependencies via XML or Groovy/Kotlin DSLs. Transitive dependency conflicts (two libraries requesting different versions of the same library) frequently produce runtime crashes like `NoSuchMethodError` or `ClassNotFoundException` ("JAR hell").
- **In Node.js:** The infamous `node_modules` folder duplicates gigabytes of files on disk, and unpinned dependencies have repeatedly exposed teams to malicious supply-chain attacks.

Go solved this by designing a **cryptographically secure, deterministic module system** built directly into the language toolchain.

---

### C. Why the Concept Exists
1. **Modules Define the Root:** A module is a collection of Go packages stored in a file tree with a `go.mod` file at its root.
2. **Deterministic Builds via MVS:** Go does not pick the "newest" version of a library. It picks the **minimum version** that satisfies all requirements, ensuring that builds don't break when an author publishes a new release.
3. **Cryptographic Supply-Chain Security:** The `go.sum` file records SHA-256 hashes of every downloaded dependency. If a dependency's code changes unexpectedly (e.g. if an attacker compromises a GitHub repository), Go halts the build immediately.

---

### D. Mental Model: `go.mod` vs. `go.sum`

```text
┌─────────────────────────────────┐        ┌─────────────────────────────────┐
│             go.mod              │        │             go.sum              │
├─────────────────────────────────┤        ├─────────────────────────────────┤
│ module go-mastery               │        │ Cryptographic Checksum Database │
│                                 │        │ - SHA-256 hash of each package  │
│ go 1.27.2                       │        │ - Verifies code has not been    │
│                                 │        │   tampered with on proxy or repo│
│ require (                       │        │                                 │
│   github.com/google/uuid v1.6.0 │        │ github.com/google/uuid v1.6.0   │
│ )                               │        │   h1:NIvaJDMO...                │
└─────────────────────────────────┘        └─────────────────────────────────┘
         (Human-Readable)                         (Machine-Generated)
       Defines Requirements                     Guarantees Integrity
```

---

### E. Syntax & Toolchain Commands

#### 1. Initializing a Module
```powershell
go mod init <module-path>
```
Run once when creating a project. It creates `go.mod`.

#### 2. Synchronizing Dependencies (`go mod tidy`)
```powershell
go mod tidy
```
This is Go's automatic dependency janitor:
- It scans all `.go` files in your module.
- It finds imported packages and adds them to `go.mod`.
- It removes any packages from `go.mod` that are no longer imported anywhere.
- It updates the checksums in `go.sum`.

#### 3. Inspecting the Current Module (`go list -m`)
```powershell
# Print the current module's path name
go list -m

# Print the Go language version targeted by the module
go list -m -f "{{.GoVersion}}"
```

---

### F. Minimal Runnable Example

Look at `lessons/01-environment/lesson-05-modules/main.go`:

```go
package main

import (
	"fmt"
	"runtime/debug"
)

func main() {
	// debug.ReadBuildInfo retrieves module metadata embedded in the binary
	info, ok := debug.ReadBuildInfo()
	if !ok {
		fmt.Println("No build info available.")
		return
	}

	fmt.Printf("Main Module Path:     %s\n", info.Main.Path)
	fmt.Printf("Go Toolchain Version: %s\n", info.GoVersion)
}
```

#### Running as a bare file:
```powershell
go run .\lessons\01-environment\lesson-05-modules\main.go
```
*Output:*
```text
Main Module Path:     
Go Toolchain Version: go1.27.2
```
*(Notice `Main Module Path` is blank because running a standalone file does not resolve the full package path).*

#### Running as a package within the module:
```powershell
go run .\lessons\01-environment\lesson-05-modules\
```
*Output:*
```text
Main Module Path:     go-mastery
Go Toolchain Version: go1.27.2
```
When you pass the directory path, Go connects it to the module root `go.mod` and embeds `go-mastery` as the module identity!

---

### G. Internal Execution: How Go Resolves Package Imports
When you write `import "fmt"`:
1. Go recognizes `fmt` as a standard library package located inside `$GOROOT/src/fmt`.

When you write `import "github.com/google/uuid"`:
1. Go inspects `go.mod` for `github.com/google/uuid`.
2. It fetches the module through the Go module proxy (`proxy.golang.org`).
3. It validates the downloaded package hash against `sum.golang.org` and stores the hash in `go.sum`.
4. It places the cached files into `$GOPATH/pkg/mod/` (read-only).

When you write `import "go-mastery/pkg/sysinfo"`:
1. Go recognizes the prefix `go-mastery` as the current module name.
2. It looks inside the local project folder `./pkg/sysinfo/` directly on disk.

---

### H. Practical Implementation: Minimal Version Selection (MVS)
In Python (`pip`) or Node (`npm`), running `update` often updates dependencies to the newest available release, occasionally pulling breaking API changes.

In Go:
- If Module A asks for `v1.2.0`, and Module B asks for `v1.4.0`, Go selects **`v1.4.0`** (the minimum version that satisfies both).
- Even if `v1.9.0` exists in the registry, Go **will not** download it unless you explicitly ask for it with `go get package@v1.9.0`. This ensures 100% reproducible builds.

---

### I. Incorrect vs. Correct Practice

#### ❌ Incorrect Practice:
- Editing `go.sum` manually.
- Committing without running `go mod tidy` (leaving unused dependencies listed in `go.mod`).

####  Correct Practice:
- Always run `go mod tidy` whenever you add or remove imports.
- Commit both `go.mod` and `go.sum` to version control.

---

### J. Java and Python Comparison

| Feature | Go | Java (Maven) | Python (pip / poetry) |
|---|---|---|---|
| **Manifest File** | `go.mod` (clean, minimal text) | `pom.xml` (verbose XML) | `pyproject.toml` or `requirements.txt` |
| **Lock / Checksum File**| `go.sum` (cryptographic SHA-256) | Not standard (requires checksum plugins) | `poetry.lock` / hash-checking in pip |
| **Dependency Resolution**| Minimal Version Selection (deterministic) | Nearest-wins dependency tree | Backtracking SAT solver |
| **Central Cache** | `$GOPATH/pkg/mod` (global, read-only) | `~/.m2/repository` (global cache) | `~/.cache/pip` or isolated `venv` |

---

### K. Engineering Decisions
- **When to use third-party dependencies:** Only when necessary. The Go standard library is exceptionally rich (HTTP server, JSON encoder, crypto, SQL, template engine). Prefer the standard library first.
- **Vendor directory:** For air-gapped environments or ultra-strict corporate CI, `go mod vendor` copies all dependency source code directly into a local `vendor/` folder so builds require zero internet access.

---

### L. Hands-On Exercises: Module Drills

We have prepared your exercise workspace at:
- **Exercise Spec:** `exercises/01-environment/lesson-05-modules/exercise.md`
- **Starter File:** `exercises/01-environment/lesson-05-modules/main.go`

#### Drill 1: Module Metadata Inspection
In PowerShell at the project root (`C:\Users\HCR867\Documents\Learn\go-mastery`):
```powershell
go list -m
go list -m -f "{{.GoVersion}}"
```
Verify what module name and Go version are reported.

#### Drill 2: Bare File Run vs. Package Path Run
1. Run the starter program directly as a file:
   ```powershell
   go run .\exercises\01-environment\lesson-05-modules\main.go
   ```
   Notice what `Main Module Path` outputs.
2. Now run it by specifying its directory package path:
   ```powershell
   go run .\exercises\01-environment\lesson-05-modules\
   ```
   Notice how `Main Module Path` is now `'go-mastery'`.

#### Drill 3: The Hygiene Audit (`go mod tidy`)
Run `go mod tidy` in PowerShell. Inspect `go.mod`.

---

### M. Knowledge Verification

Answer these three questions:

1. **`go.mod` vs. `go.sum`:** What is the specific difference between `go.mod` and `go.sum`? Why must you never manually edit `go.sum`?
2. **Minimal Version Selection:** If package A requires `v1.2.0` of a library, and package B requires `v1.5.0`, and version `v1.8.0` is the latest available in the registry, which version does Go choose by default and why?
3. **`go mod tidy`:** What two things does `go mod tidy` do automatically when you run it?

---

### N. Summary
- **Key Takeaways:** A Go module is defined by `go.mod`. `go.sum` ensures cryptographic integrity against supply-chain attacks. `go mod tidy` keeps your manifest in sync with code.
- **Rule of Thumb:** Always run code via its package path (e.g. `go run ./cmd/app/`) to ensure full module context is compiled in.
- **What Comes Next:** **Module 1 Milestone Project (`MOD-01-PROJ`)**: Building a portable, production-style System Information CLI tool synthesizing everything learned in Module 1!

---

**Next step:** Run the drills in `exercises/01-environment/lesson-05-modules/exercise.md` and reply with your answers to the Knowledge Verification questions!