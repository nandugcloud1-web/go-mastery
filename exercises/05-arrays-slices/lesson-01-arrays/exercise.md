# Exercises: Module 5, Lesson 1 (Arrays & Value Semantics)

These exercises test your understanding of fixed-size array types, index-keyed initializations, value semantics (copying on passing/assignment), and direct array equality comparison.

Work in [exercises/05-arrays-slices/lesson-01-arrays/main.go](exercises/05-arrays-slices/lesson-01-arrays/main.go).

---

## Exercise 1: Zero Values & Index-Keyed Initialization (Beginner)

### Objective
Declare arrays using zero values and index-keyed initialization syntax.

### Requirements
1. Declare a zero-valued array `var flags [4]bool`.
   - Print `flags` and verify all elements are `false`.
2. Declare an array `serverPorts := [5]int{0: 80, 1: 443, 4: 8080}` using index-keyed syntax.
   - Print `serverPorts`.
   - Verify that indices `2` and `3` defaulted to `0`.

---

## Exercise 2: Array Reversal & Value Semantics (Intermediate)

### Objective
Demonstrate that arrays are passed by value and return a reversed array.

### Requirements
1. Write `ReverseArray(arr [4]int) [4]int`:
   - Create a new array or swap elements within `arr`.
   - Reverse the elements so `[10, 20, 30, 40]` becomes `[40, 30, 20, 10]`.
   - Return the reversed array.
2. In `main()`:
   - Declare `original := [4]int{10, 20, 30, 40}`.
   - Call `reversed := ReverseArray(original)`.
   - Print `original` -> must still be `[10, 20, 30, 40]` (proving value isolation).
   - Print `reversed` -> must be `[40, 30, 20, 10]`.

---

## Exercise 3: Domain Modeling with IPv4 & Comparability (Advanced)

### Objective
Model a network IP address as a fixed-size 4-byte array and leverage native array comparability.

### Requirements
1. Define a defined type:
   ```go
   type IPv4 [4]byte
   ```
2. Write `IsLoopback(ip IPv4) bool`:
   - Returns `true` if `ip[0] == 127`, otherwise `false`.
3. Write `IsSameSubnet(ip1, ip2 IPv4) bool`:
   - Compares the first 3 octets (network prefix /24):
     `ip1[0] == ip2[0] && ip1[1] == ip2[1] && ip1[2] == ip2[2]`
4. In `main()`:
   - Create `ip1 := IPv4{192, 168, 1, 10}`.
   - Create `ip2 := IPv4{192, 168, 1, 55}`.
   - Create `loopback := IPv4{127, 0, 0, 1}`.
   - Test `IsLoopback(loopback)` -> `true`.
   - Test `IsSameSubnet(ip1, ip2)` -> `true`.
   - Test direct equality `ip1 == ip2` -> `false`.
