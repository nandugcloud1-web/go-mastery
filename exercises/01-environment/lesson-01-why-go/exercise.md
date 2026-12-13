# Exercises: Module 1, Lesson 1 (Why Go Exists & Environment Probe)

These exercises test your ability to write, compile, and reason about basic Go programs using the standard library.

---

## Exercise 1 (Beginner): Custom Environment & Architecture Inspector

### Objective
Create a runnable Go file that retrieves and formats system diagnostic details using Go's standard library packages `runtime` and `os`.

### Requirements
1. Must belong to `package main`.
2. Must import `fmt`, `os`, and `runtime`.
3. Must print:
   - The Go compiler version (`runtime.Version()`).
   - The target operating system (`runtime.GOOS`).
   - The CPU architecture (`runtime.GOARCH`).
   - The number of logical CPUs available to the process (`runtime.NumCPU()`).
   - The user's current working directory using `os.Getwd()`. (Handle or print the returned error if any).
4. Run your solution with `go run main.go`.

---

## Exercise 2 (Intermediate): Production Service Diagnostic Banner

### Objective
In production Go services (like microservices or Kubernetes workloads), startup routines routinely print a deterministic startup banner detailing build and environment state.

### Requirements
Write a program that outputs a structured service banner:
- Border of 50 `=` characters at top and bottom.
- Service Name: `Inventory-Core`
- Environment: `production` (can be hardcoded or retrieved from `os.Getenv("APP_ENV")` with a fallback)
- Go Version: current runtime version
- GOMAXPROCS: inspect the current setting via `runtime.GOMAXPROCS(0)`
- Total memory allocations status or Goroutine count (`runtime.NumGoroutine()`)

---

## Exercise 3 (Conceptual Comparison): Goroutine vs. Thread Mental Model

### Objective
Reinforce the architectural differences between Go's runtime execution model and the execution models of Java and Python without writing unlearned syntax.

### Reflection Questions:
1. Explain in your own words why Go can easily spawn 100,000 goroutines on a developer laptop where Java (traditional OS threads) would exhaust system memory or throw `OutOfMemoryError: unable to create new native thread`.
2. How does Go's single static executable deployment model compare with deploying a Python application with its virtual environment or a Java application with its JVM runtime? What operational headaches does Go eliminate?
