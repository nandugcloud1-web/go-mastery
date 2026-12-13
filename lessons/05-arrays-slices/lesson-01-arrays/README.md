# Module 5, Lesson 1: Arrays: Fixed-Size Type Identity, Memory Layout, and Value Semantics

- **Identifier:** `MOD-05-LES-01`
- **Difficulty:** Foundational
- **Prerequisites:** Modules 1 through 4 (`MOD-01` through `MOD-04`)
- **Estimated Study Time:** 25-30 minutes

---

## 1. Real-World Engineering Problem

In systems programming, certain data structures have fixed, mathematically immutable sizes:
- Cryptographic digests: A SHA-256 hash is **always** exactly 32 bytes (`[32]byte`).
- Networking: An IPv4 address is **always** exactly 4 bytes (`[4]byte`); an IPv6 address is **always** 16 bytes (`[16]byte`).
- Computer Graphics: A 3D transformation matrix is **always** a 4x4 float array (`[4][4]float32`).
- Embedded Systems & Hardware Buffers: Reading a 64-byte hardware register packet.

In languages like **Java**, an array `int[]` is a reference type allocated on the heap:
- It requires an object header (12-16 bytes), a length field (4 bytes), memory alignment padding, and a pointer indirection.
- Passing an array into a method passes a copy of the pointer, meaning the callee can mutate the caller's array.

In **Python**, a `list` is a dynamic array of pointers to separate Python heap objects (boxed integers), causing multiple pointer indirections and terrible CPU cache locality.

**Go solves this with native fixed-size Arrays (`[N]T`): flat, contiguous blocks of memory with zero header overhead and pure value semantics.**

---

## 2. The 4 Fundamental Invariants of Go Arrays

### Invariant 1: The Length is Part of the Type
In Go, an array's length is encoded directly into its type system:
- `[3]int` and `[4]int` are **completely different, incompatible types**.
- You cannot assign `[3]int` to `[4]int`.
- You cannot pass a `[4]int` into a function expecting `[3]int`.
```go
func Process(arr [3]int) { ... }

a4 := [4]int{1, 2, 3, 4}
Process(a4) // COMPILE ERROR: cannot use a4 (type [4]int) as type [3]int in argument to Process
```

### Invariant 2: Pure Value Semantics (Deep Copying)
In Go, arrays are **values**, not references or pointers:
- When you assign one array to another (`b = a`), Go copies **every single element** from `a` into `b`.
- When you pass an array into a function, Go creates a **complete copy** of the array in the parameter slot.
- Mutating an array parameter inside a function has **zero effect** on the caller's array!

```go
func Mutate(arr [3]int) {
    arr[0] = 999 // Mutates only local copy!
}

func main() {
    original := [3]int{1, 2, 3}
    Mutate(original)
    fmt.Println(original) // Prints [1, 2, 3] (Untouched!)
}
```

### Invariant 3: Zero-Value Guarantee
Like all Go types, an array is automatically initialized to the zero values of its element type upon allocation:
```go
var flags [4]bool // [false, false, false, false]
var counters [3]int // [0, 0, 0]
```
There is never uninitialized memory garbage.

### Invariant 4: Array Comparability (`==` and `!=`)
If an array's element type is comparable, the array itself is comparable:
```go
a := [3]int{1, 2, 3}
b := [3]int{1, 2, 3}
c := [3]int{1, 2, 4}

fmt.Println(a == b) // true (all elements match in order)
fmt.Println(a == c) // false
```
*Why this matters:* Arrays can be compared directly and can even be used as **map keys** (covered in Module 7)!

---

## 3. Initialization Syntax

Go provides 4 distinct ways to initialize arrays:

```go
// 1. Zero-value declaration
var a [4]int // [0 0 0 0]

// 2. Explicit literal
b := [3]int{10, 20, 30}

// 3. Ellipsis length inference (compiler counts the elements)
c := [...]string{"alpha", "beta", "gamma"} // Type is [3]string

// 4. Sparse / Index-keyed initialization
// Set index 0 to 200, index 4 to 500; others default to 0
statusCodes := [5]int{0: 200, 4: 500} // [200 0 0 0 500]
```

---

## 4. Memory Layout & CPU Cache Locality

An array `[4]int64` occupies exactly `32` contiguous bytes:

```text
Memory Address:  0x1000       0x1008       0x1010       0x1018
Element:         arr[0]       arr[1]       arr[2]       arr[3]
Size:            8 bytes      8 bytes      8 bytes      8 bytes
```

### Advantages:
1. **Zero Heap Allocation:** A local array is allocated directly on the stack.
2. **Zero Pointer Indirection:** Accessing `arr[i]` calculates `baseAddress + (i * elementSize)` in a single hardware instruction.
3. **L1/L2 Cache Prefetching:** Because memory is contiguous, iterating over an array triggers the CPU's hardware prefetcher, streaming elements into cache lines with maximum throughput.

---

## 5. Why Slices Exist (The Transition to Lesson 2)

Because the array length is part of its type, writing functions that work across arrays of varying lengths is impossible:
- You cannot write a single function `Sum(arr ...)` that accepts both `[5]int` and `[10]int`.
- In Lesson 2, we will introduce **Slices (`[]T`)**: lightweight, dynamic 3-word headers that point to contiguous backing arrays.

---

## 6. Java and Python Comparison

| Characteristic | Go `[N]T` | Java `T[]` | Python `list` |
|---|---|---|---|
| **Type Identity** | Length is part of type (`[3]int != [4]int`) | Length is an instance property, not type | Dynamic collection |
| **Passing to Functions** | Copied by value (full deep copy) | Passed by reference (shallow reference copy) | Passed by reference (shallow reference copy) |
| **Memory Allocation** | Contiguous flat memory (stack or heap) | Heap object with object header + array body | Dynamic array of pointers to heap objects |
| **Comparability** | Native `==` compares elements | `==` compares reference addresses | `==` compares elements |

---

## 7. Engineering Decisions & Best Practices

1. **Use Arrays for Fixed Architectural Constants:** Use arrays when the size is a fixed domain requirement (e.g. `type Hash [32]byte`, `type IPv4 [4]byte`).
2. **Avoid Passing Large Arrays by Value:** Passing an array of `[1000000]int` into a function copies 8 megabytes of memory on every call! For large collections or dynamic sizes, use slices (Lesson 2) or pointers (Module 9).
3. **Leverage Array Comparability for Map Keys:** Because arrays are comparable, a `[16]byte` (UUID) or `[4]byte` (IP) can be used directly as a unique key in a hash map without hashing wrapper objects.
