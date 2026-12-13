# Exercises: Module 3, Lesson 2 (Switch Statements)

These exercises test your mastery of Go's expression switches, comma-separated multiple cases, tagless switches, switch-with-initialization, and `fallthrough` semantics.

---

## Exercise 1: HTTP Status Code Categorizer (Expression Switch)

### Objective
Build an HTTP status code categorizer using an expression switch with comma-separated cases in [exercises/03-control-flow/lesson-02-switch/main.go](C:/Users/HCR867/Documents/Learn/go-mastery/exercises/03-control-flow/lesson-02-switch/main.go).

### Requirements
Write a function `CategorizeHTTPStatus(code int)` that prints the category:
- `200, 201, 204`: `"Success: Request fulfilled"`
- `301, 302, 304`: `"Redirection: Resource moved"`
- `400, 401, 403, 404`: `"Client Error: Invalid request"`
- `500, 502, 503`: `"Server Error: Infrastructure failure"`
- Default: `fmt.Printf("Unknown status code: %d\n", code)`

Test with:
- `CategorizeHTTPStatus(200)`
- `CategorizeHTTPStatus(404)`
- `CategorizeHTTPStatus(503)`
- `CategorizeHTTPStatus(999)`

---

## Exercise 2: System Load Evaluator (Tagless Switch)

### Objective
Implement a multi-tier threshold evaluation using a **tagless switch** (`switch { ... }`).

### Requirements
Write a function `EvaluateSystemLoad(cpuPercent float64, memPercent float64)`:
Using a tagless switch (`switch { ... }`):
1. If `cpuPercent > 90.0 || memPercent > 90.0`:
   Print `"CRITICAL: Immediate failover required"`
2. If `cpuPercent > 75.0 || memPercent > 75.0`:
   Print `"WARNING: High resource consumption"`
3. If `cpuPercent < 20.0 && memPercent < 20.0`:
   Print `"IDLE: Underutilized system"`
4. Default:
   Print `"HEALTHY: Normal operational parameters"`

Test with:
- `EvaluateSystemLoad(95.0, 40.0)` -> CRITICAL
- `EvaluateSystemLoad(60.0, 80.0)` -> WARNING
- `EvaluateSystemLoad(15.0, 10.0)` -> IDLE
- `EvaluateSystemLoad(50.0, 50.0)` -> HEALTHY

---

## Exercise 3: Code Reading (Fallthrough Trap)

Examine the following code. What exact output will it produce when run?

```go
package main

import "fmt"

func main() {
    val := 2
    switch val {
    case 1:
        fmt.Println("One")
    case 2:
        fmt.Println("Two")
        fallthrough
    case 3:
        fmt.Println("Three")
    case 4:
        fmt.Println("Four")
    default:
        fmt.Println("Default")
    }
}
```
1. What will be printed to the terminal?
2. Does `fallthrough` check if `val == 3` before executing `case 3`?
3. What would happen if `case 3` also had `fallthrough`?
