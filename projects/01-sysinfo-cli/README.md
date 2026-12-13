# Milestone 1: Portable System Information CLI (`MOD-01-PROJ`)

This is the capstone project for **Module 1 (Introduction, Environment and Go Philosophy)**. It integrates all the skills, tooling, and concepts mastered across Lessons 1 through 5.

---

## 1. Project Overview & Requirements

Build a self-contained, portable command-line tool named `sysinfo` in [projects/01-sysinfo-cli/main.go](C:/Users/HCR867/Documents/Learn/go-mastery/projects/01-sysinfo-cli/main.go).

The CLI must:
1. Belong to `package main`.
2. Support compile-time version injection via a package-level variable:
   ```go
   var Version = "v0.1.0-dev"
   ```
3. Use an `init()` function to perform a startup validation (e.g., verifying that the runtime has at least 1 logical CPU).
4. Parse user intent from `os.Args`:
   - **No arguments or `--help`:** Print a clean usage manual showing supported flags.
   - **`--version`:** Print the application name, version, and Go compiler version (`runtime.Version()`).
   - **`--summary`:** Print a structured system diagnostic table:
     - Host OS / CPU Architecture (`runtime.GOOS` / `runtime.GOARCH`)
     - Hostname (`os.Hostname()`, handling error if any)
     - Available Logical CPUs (`runtime.NumCPU()`)
     - Active Processors (`runtime.GOMAXPROCS(0)`)
     - Process ID (`os.Getpid()`)
     - Working Directory (`os.Getwd()`, handling error if any)
   - **Any unrecognized flag:** Print an error message `Unknown flag: <arg>` and exit with code 1 (`os.Exit(1)`).
5. Must be formatted with `gofmt -w main.go`.
6. Must pass `go vet ./projects/01-sysinfo-cli` with **zero warnings**.
7. Compile into a standalone binary `sysinfo.exe` using `go build` with release flags:
   ```powershell
   go build -ldflags="-s -w -X main.Version=v1.0.0" -o sysinfo.exe .\projects\01-sysinfo-cli\
   ```

---

## 2. Example Expected Behavior

```powershell
# 1. Help output
.\sysinfo.exe --help
Usage: sysinfo [flag]
Flags:
  --help     Show this help message
  --version  Display application and compiler version
  --summary  Display full system architecture diagnostics

# 2. Version output
.\sysinfo.exe --version
sysinfo version: v1.0.0 (compiled with go1.27.2)

# 3. Summary output
.\sysinfo.exe --summary
==================================================
  SYSINFO — SYSTEM ARCHITECTURE DIAGNOSTIC
==================================================
Host OS / Arch:    windows / amd64
Hostname:          MY-WORKSTATION
Logical CPUs:      22
GOMAXPROCS:        22
Process ID:        12345
Working Directory: C:\Users\HCR867\Documents\Learn\go-mastery
==================================================
```

---

## 3. Starter Workspace

We have created the project entry file at:
[projects/01-sysinfo-cli/main.go](C:/Users/HCR867/Documents/Learn/go-mastery/projects/01-sysinfo-cli/main.go).
