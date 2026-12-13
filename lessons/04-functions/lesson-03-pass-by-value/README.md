# Module 4, Lesson 3: Pass-by-Value Semantics and Memory Copying

- **Identifier:** `MOD-04-LES-03`
- **Difficulty:** Foundational
- **Prerequisites:** `MOD-04-LES-01`, `MOD-04-LES-02`
- **Estimated Study Time:** 25-30 minutes

---

## 1. Real-World Engineering Problem

In languages like C++ (`void mutate(int& x)`) or C# (`void Mutate(ref int x)`), a function parameter can be declared as an alias or reference to the caller's variable. When `mutate(x)` executes, changes made inside the function directly and immediately alter the variable in the caller's scope.

This "action-at-a-distance" creates severe maintenance challenges:
- When reading `process(data)` at the call site, the engineer has no idea whether `data` is purely read or mutated in-place without inspecting `process`'s signature or implementation.
- In concurrent systems, passing variables by reference across routines without synchronization causes catastrophic data races and memory corruption.

**Go completely eliminates this category of bug with an absolute invariant: Go is 100% pass-by-value (call-by-value).**

---

## 2. The Golden Axiom of Go: Everything is Pass-by-Value

There is **NO pass-by-reference** in the Go language specification.

Whenever a function is invoked:
1. Each argument expression is evaluated from **left to right**.
2. The resulting value is **copied** into the function parameter's storage slot (stack frame or CPU register).
3. The called function operates solely on its own isolated copy.
4. Any mutation to the parameter variable modifies **only** that local copy. The caller's original variable remains completely untouched.

```go
func Reset(x int) {
    x = 0 // Modifies local copy 'x'; has ZERO effect on caller's variable
}

func main() {
    val := 100
    Reset(val)
    fmt.Println(val) // Prints: 100
}
```

---

## 3. Memory & Runtime Mechanics

### Stack Frames and Register Allocation
When `main()` calls `Add(a, b)`:
1. In the caller's stack frame (or registers), `a` and `b` hold specific bit patterns.
2. Under the Go 1.17+ register-based ABI, the runtime copies the values of `a` and `b` into input registers (such as `AX` and `BX`).
3. The callee receives those register values into its own execution context.
4. Even under legacy stack-based calling (ABI0), values are copied into a distinct memory offset reserved for the callee's activation frame.

Because memory is never shared by default, function execution provides **memory isolation**.

---

## 4. Parameter Evaluation Order

The Go Language Specification guarantees:
> **"Function and method calls are evaluated in order: first the function value and then all arguments are evaluated from left to right."**

```go
func PrintAll(a, b, c int) { ... }

// Guaranteed execution order:
// 1. evalFirst()
// 2. evalSecond()
// 3. evalThird()
// 4. PrintAll(...)
PrintAll(evalFirst(), evalSecond(), evalThird())
```

This strict determinism avoids the undefined argument evaluation order traps present in C and C++ (where the compiler is free to evaluate arguments right-to-left or out-of-order).

---

## 5. How to Update State: The Idiomatic Functional Pattern

Because Go is pass-by-value, if a function needs to produce an updated state, the idiomatic Go pattern (prior to learning explicit pointers in Module 9) is to **return the updated value**:

```go
// IDIOMATIC: Return the new state
func ApplyTax(subtotalCents int, taxBps int) int {
    tax := (subtotalCents * taxBps) / 10000
    return subtotalCents + tax
}

func main() {
    price := 5000
    // Re-assign explicitly at the call site:
    price = ApplyTax(price, 825) // $50.00 + 8.25% tax = $54.12
}
```

This pattern makes state mutations **explicit at the call site**. Anyone reading `price = ApplyTax(price, 825)` immediately knows that `price` is being modified.

---

## 6. Java and Python Comparison

### Java:
- In Java, primitives (`int`, `boolean`, `double`) are passed by value.
- Objects in Java are also passed by value—specifically, the *object reference* is copied by value. Mutating fields of an object (`user.setName(...)`) affects the caller's object, leading many Java engineers to mistakenly believe Java is "pass-by-reference". Reassigning the parameter itself (`user = new User()`) does not affect the caller.

### Python:
- Python uses "call-by-object-sharing" (or pass-by-value of references).
- Passing immutable objects (`int`, `str`, `tuple`) behaves like pass-by-value.
- Passing mutable objects (`list`, `dict`) allows in-place mutation that alters the caller's state, frequently causing unintended side effects.

### Go:
- **Go is strictly pass-by-value for all types.**
- Primitives (`int`, `float64`, `bool`): Copied directly.
- Strings: A Go string is a 2-word header (16 bytes on 64-bit: pointer to byte array + length). Passing a string copies the 16-byte header; the underlying string data is immutable.
- Later when we introduce pointers (Module 9), passing `*int` still copies the pointer address by value.

---

## 7. Engineering Decisions & Best Practices

1. **Favor Pure Functions:** Functions that accept values and return new values without hidden side-effects are trivial to unit test, highly reusable, and safe to execute concurrently across goroutines.
2. **Explicit Assignment at Call Site:** When mutating state, writing `balance = Deduct(balance, fee)` makes code reviews and auditing straightforward.
3. **Copy Overhead for Primitives is Near Zero:** Copying primitive numbers (`int`, `int64`, `float64`) takes a single CPU clock cycle (often register-to-register).
