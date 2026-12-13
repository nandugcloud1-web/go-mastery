# Phase 2: Data Structures, Memory and Types
## Module 5: Arrays, Slices and Collection Semantics
### Lesson 1: Arrays: Fixed-Size Type Identity, Memory Layout, and Value Semantics

---

### A. Lesson Identification
- **Identifier:** `MOD-05-LES-01`
- **Topic:** Fixed-Size Arrays (`[N]T`), Type Identity, Flat Memory Layout, and Value Copying Semantics
- **Difficulty:** Foundational
- **Prerequisites:** Modules 1 through 4 (`MOD-01` through `MOD-04`)
- **Learning Objectives:**
  1. Understand the core invariant: **an array's length is an immutable part of its type** (`[3]int != [4]int`).
  2. Master the 4 array initialization formats (zero values, explicit literals, ellipsis inference `[...]`, and sparse/keyed index syntax).
  3. Understand array **value semantics**: deep copying on assignment and function passing.
  4. Understand array memory layout (flat contiguous bytes, zero object header, zero pointer indirection).
  5. Use native array comparability (`==` and `!=`) for fixed-size domain types like IPv4 addresses and cryptographic hashes.

---

### B. Real-World Engineering Problem

In systems programming, certain domain concepts have mathematically invariant, fixed sizes:
- **Cryptographic Hashes:** A SHA-256 hash is **always** exactly 32 bytes (`[32]byte`).
- **Network Packets:** An IPv4 address is **always** exactly 4 bytes (`[4]byte`); an IPv6 address is **always** exactly 16 bytes (`[16]byte`).
- **3D Graphics:** A transformation matrix is **always** 4x4 floating-point numbers (`[4][4]float32`).
- **Hardware Registers:** Reading a fixed 64-byte telemetry frame from a sensor or network device.

In languages like **Java**, an array `int[]` is an object reference pointing to a heap allocation:
- It requires an object header (12–16 bytes), a length field (4 bytes), memory alignment padding, and a pointer indirection.
- Passing an array passes a reference, allowing the callee to inadvertently mutate the caller's array.

In **Python**, a `list` is a dynamic array of pointers to separate heap objects (boxed integers), causing multiple pointer indirections and poor CPU cache locality.

**Go solves this with native fixed-size Arrays (`[N]T`): flat, contiguous blocks of memory with zero header overhead and pure value semantics.**

---

### C. Why the Concept Exists in Go

1. **Zero-Overhead Memory Layout:** A `[4]int64` array occupies exactly 32 bytes of memory—not a single byte more. No object headers, no pointers, no heap overhead.
2. **Predictable Memory Safety:** Arrays are pure values. Assigning an array or passing it to a function creates a complete independent copy.
3. **Compile-Time Safety for Fixed Domains:** By encoding the length directly into the type, the compiler prevents passing a 16-byte IPv6 buffer to a function expecting a 4-byte IPv4 buffer.

---

### D. Mental Model

Think of a Go array as a single solid block of contiguous memory:

```text
Memory Address:  0x1000       0x1008       0x1010       0x1018
Element:         arr[0]       arr[1]       arr[2]       arr[3]
Value:             10           20           30           40
Size:            8 bytes      8 bytes      8 bytes      8 bytes
                 <---------------- 32 contiguous bytes ---------------->
```

- When you assign `b = a`, Go copies the entire 32-byte block from `a` to `b`.
- There is no pointer pointing to memory elsewhere; the array **is** the memory.

---

### E. Core Concepts & The 4 Fundamental Invariants

#### 1. Invariant 1: The Length is Part of the Type
In Go, the array length is bound to the type:
```go
var a [3]int
var b [4]int

// COMPILE ERROR: cannot use a (type [3]int) as type [4]int in assignment
b = a 
```
`[3]int` and `[4]int` are completely incompatible types. You cannot assign them, compare them, or pass `[4]int` to a function expecting `[3]int`.

#### 2. Invariant 2: Pure Value Semantics (Deep Copying)
Arrays are values, not references:
```go
original := [3]int{10, 20, 30}
copied := original // Deep copies all 3 elements into a new memory location!

copied[0] = 999
fmt.Println(original[0]) // Prints 10 (Completely untouched!)
```
When passed into a function, the function receives a copy of the array. Mutating an element inside the function has zero effect on the caller's array.

#### 3. Invariant 3: Zero-Value Guarantee
Arrays are always zero-initialized:
```go
var flags [4]bool // [false, false, false, false]
var counters [3]int // [0, 0, 0]
```

#### 4. Invariant 4: Array Comparability (`==` and `!=`)
If an array's elements are comparable, the array itself can be compared directly with `==` and `!=`:
```go
a := [3]int{1, 2, 3}
b := [3]int{1, 2, 3}
fmt.Println(a == b) // true (checks every element in order)
```
*Why this matters:* Arrays can be used directly as **map keys** (covered in Module 7)!

---

### F. Minimal Runnable Example

The runnable demonstration is in `lessons/05-arrays-slices/lesson-01-arrays/main.go`:

```go
package main

import "fmt"

func mutateArray(arr [3]int) {
	arr[0] = 999
	fmt.Printf("  [Inside mutateArray] arr = %v\n", arr)
}

type IPv4 [4]byte

func main() {
	// 1. Declarations: explicit, inferred, and sparse
	primes := [5]int{2, 3, 5, 7, 11}
	nodes := [...]string{"node-01", "node-02", "node-03"} // Inferred length: [3]string
	statusCodes := [5]int{0: 200, 4: 500}                // Sparse: [200, 0, 0, 0, 500]

	fmt.Printf("Primes: %v\n", primes)
	fmt.Printf("Nodes:  %v (type: [%d]string)\n", nodes, len(nodes))
	fmt.Printf("Sparse: %v\n\n", statusCodes)

	// 2. Value semantics proof
	original := [3]int{10, 20, 30}
	mutateArray(original)
	fmt.Printf("After mutateArray: original = %v (UNTOUCHED!)\n\n", original)

	// 3. Comparability on defined types
	ip1 := IPv4{127, 0, 0, 1}
	ip2 := IPv4{127, 0, 0, 1}
	ip3 := IPv4{192, 168, 1, 1}
	fmt.Printf("ip1 == ip2: %t\n", ip1 == ip2) // true
	fmt.Printf("ip1 == ip3: %t\n", ip1 == ip3) // false
}
```

Run command:
```bash
go run lessons/05-arrays-slices/lesson-01-arrays/main.go
```

Output:
```text
=== Demo 1: Array Declarations and Initializations ===
Zero-valued [4]int: [0 0 0 0] (len: 4)
Explicit literal [5]int: [2 3 5 7 11]
Inferred [...]string: [node-01 node-02 node-03] (type is [3]string)
Sparse initialization: [200 0 0 0 500]

=== Demo 2: Value Semantics (Deep Copying on Assignment) ===
Original array: [10 20 30] (untouched!)
Copied array:   [999 20 30]

=== Demo 3: Value Semantics in Function Calls ===
Before mutateArray: original = [10 20 30]
  [Inside mutateArray] arr = [999 20 30]
After mutateArray:  original = [10 20 30] (still untouched!)

=== Demo 4: Array Comparability (== and !=) ===
a == b: true (all elements match)
a == c: false

=== Demo 5: Real-World Use Case: Fixed-Size Network Types ===
Loopback IP: 127.0.0.1
Gateway IP:  192.168.1.1
Is loopback gateway? false
```

---

### G. Internal Execution: Memory Layout and Hardware Cache Efficiency

1. **Zero Stack Allocation Overhead:** When an array like `[4]int64` is allocated, the compiler claims 32 bytes on the stack. No heap allocation, no garbage collection involvement.
2. **Sequential Memory Access:** Iterating over an array `for i := 0; i < len(arr); i++` accesses memory address `base + (i * size)`. Modern CPU L1/L2 caches detect sequential stride access and prefetch the next cache lines before the CPU even requests them!
3. **No Dynamic Resizing:** An array can never grow or shrink. Its size is permanently fixed at compilation.

---

### H. Practical Implementation: IPv4 Subnet Validator

```go
type IPv4 [4]byte

func IsSameSubnet(ip1, ip2 IPv4) bool {
    // Check if the first 3 octets (/24 subnet) match:
    return ip1[0] == ip2[0] && ip1[1] == ip2[1] && ip1[2] == ip2[2]
}
```
*Why this is great engineering:* By using `[4]byte`, the compiler enforces that an IPv4 address is always exactly 4 bytes. Passing a 3-byte or 5-byte sequence is impossible to compile!

---

### I. Incorrect versus Correct Implementation

#### 1. Passing different sized arrays
```go
// INCORRECT: Compile Error
func CheckSum(data [16]byte) { ... }

buf := [32]byte{}
CheckSum(buf) // Compile error: cannot use [32]byte as [16]byte
```

#### 2. Passing large arrays by value
```go
// ANTI-PATTERN: Copies 8 Megabytes on EVERY call!
func ProcessMatrix(data [1000000]int64) { ... }

// IDIOMATIC GO: Use slices (Lesson 2) or pointers (Module 9) for large collections
func ProcessMatrix(data []int64) { ... }
```

---

### J. Java and Python Comparison

| Characteristic | Go `[N]T` | Java `T[]` | Python `list` |
|---|---|---|---|
| **Type Definition** | Length is part of type (`[3]int != [4]int`) | Length is an instance field, not part of type | Length is dynamic |
| **Passing to Methods**| **Copied by value** (deep copy of elements) | Passed by reference (shallow reference copy) | Passed by reference (shallow reference copy) |
| **Memory Structure** | Flat contiguous bytes, zero object header | Heap object with 16-byte header + body | Pointer array pointing to boxed heap objects |
| **Comparability** | Native `==` compares elements | `==` compares reference addresses | `==` compares elements |

---

### K. Engineering Decisions

1. **Use Arrays for Fixed Domain Types:** Use arrays when the length is an architectural invariant: `type Hash [32]byte`, `type IP [4]byte`, `type UUID [16]byte`.
2. **Use Arrays for Map Keys:** Because arrays are comparable, a `[4]byte` IP can be used directly as a key in a hash map without hashing objects or allocating wrappers.
3. **Use Slices for General Collections:** Because arrays have fixed lengths in their types, general algorithms (sorting, filtering, resizing) should use **Slices (`[]T`)**, which we will master in Lesson 2!

---

### L. Hands-on Exercises

Implement your solutions in `exercises/05-arrays-slices/lesson-01-arrays/main.go`. Detailed specifications are in `exercises/05-arrays-slices/lesson-01-arrays/exercise.md`.

#### Exercise 1 (Beginner): Zero Values and Sparse Initialization
- Declare `var flags [4]bool` and verify zero values are all `false`.
- Declare `serverPorts := [5]int{0: 80, 1: 443, 4: 8080}` using index-keyed syntax.
- Verify in `main()` that indices 2 and 3 default to `0`.

#### Exercise 2 (Intermediate): Array Reversal & Value Semantics
- Implement `ReverseArray(arr [4]int) [4]int` returning a reversed array.
- In `main()`, test with `original := [4]int{10, 20, 30, 40}`.
- Print `original` (must still be `[10, 20, 30, 40]`) and `reversed` (`[40, 30, 20, 10]`), proving value isolation.

#### Exercise 3 (Advanced): IPv4 Domain Modeling & Comparability
- Define `type IPv4 [4]byte`.
- Implement `IsLoopback(ip IPv4) bool` (checks `ip[0] == 127`).
- Implement `IsSameSubnet(ip1, ip2 IPv4) bool` (compares first 3 octets).
- In `main()`, test with loopback `127.0.0.1`, test subnet match between `192.168.1.10` and `192.168.1.55`, and test direct equality `ip1 == ip2`.

---

### M. Knowledge Verification

1. **Why does Go consider `[5]int` and `[10]int` to be two completely distinct, incompatible types? What engineering guarantee does this provide?**
2. **If an array `a := [3]int{1, 2, 3}` is passed to `func Process(data [3]int)`, and inside `Process` we execute `data[0] = 500`, what is the value of `a[0]` in `main()`? Why does this differ from Java?**
3. **What is the memory size in bytes of `[8]int64` on a 64-bit architecture? Does it include an object header or garbage collector metadata?**

---

### N. Summary

- **Array type:** `[N]T` includes both length `N` and element type `T`.
- **Value semantics:** Arrays are copied in full on assignment and function calls.
- **Memory efficiency:** Flat contiguous bytes with zero header overhead and optimal CPU cache prefetching.
- **Comparability:** Native `==` compares elements in order.
- **Next Topic:** `MOD-05-LES-02: Slice anatomy: slice header (Data, Len, Cap) and backing arrays`.

---

You can now:
1. Implement the exercises in `exercises/05-arrays-slices/lesson-01-arrays/main.go` and answer the quiz questions, then reply **`REVIEW MY CODE`**.
2. Or use **`SKIP_NEXT`** to fast-track to `MOD-05-LES-02` (Slice anatomy).
3. Or use **`REVISIT_EXERCISE`** to begin resolving your skipped exercises starting from `MOD-04-LES-01`!
4. Or use **`REVISIT_EXERCISE_ALL`** to review all 6 pending skipped lessons from Module 4!