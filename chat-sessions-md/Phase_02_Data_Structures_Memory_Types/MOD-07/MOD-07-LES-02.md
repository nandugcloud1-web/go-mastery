### A. Lesson Identification
- **Module:** `Module 7: Maps`
- **Lesson ID:** `MOD-07-LES-02`
- **Topic:** Lookup, assignment, deletion, and the comma-ok idiom
- **Difficulty Level:** Intermediate
- **Prerequisites:** `MOD-07-LES-01` (Map declaration, initialization, and nil maps)
- **Learning Objectives:**
  1. Distinguish between single-value lookup `v := m[k]` and the two-value comma-ok idiom `v, ok := m[k]`.
  2. Resolve the zero-value ambiguity trap (present with zero vs. absent key).
  3. Master in-place mutations like `m[k]++` on uninitialized keys.
  4. Understand why map elements are **not addressable** and how to overcome the `cannot assign to struct field in map` compiler error.
  5. Apply `delete(m, k)` and Go 1.21+ `clear(m)` to recycle map capacity without GC reallocations.

---

### B. Real-World Problem

In an e-commerce inventory service, products have stock levels stored in `map[string]int`:
- Product `"laptop"` has 10 units.
- Product `"out-of-stock-phone"` has 0 units.
- Product `"discontinued-watch"` is completely absent from the database.

If a developer writes:
```go
if inventory[productID] == 0 {
    // Notify supplier to restock? Or display "Item Not Found"?
}
```
Both the `"out-of-stock-phone"` (present with value 0) and the `"discontinued-watch"` (completely missing) return `0`. Without the **comma-ok idiom**, the application cannot differentiate between an existing out-of-stock item and an invalid product SKU!

Furthermore, when storing struct models in maps (e.g. `map[string]UserSession`), attempting `sessions[id].AccessCount++` throws a compilation error that trips up almost every engineer coming from Java or Python.

---

### C. Why the Concept Exists

1. **Why return zero values on missing keys instead of panicking?**
   In Python, accessing a missing key raises `KeyError`. In Java, it returns `null` (which causes `NullPointerException` if unboxed to an `int`). Go treats missing map keys like uninitialized variables: returning the predictable, safe zero value. This makes accumulators like word counts (`counts[word]++`) work without boilerplate existence checks.
2. **Why the comma-ok idiom?**
   Because Go supports multiple return values, it provides a clean, syntax-level mechanism `val, ok := m[key]` to disambiguate presence without needing an extra function call like `containsKey()`.
3. **Why are map values non-addressable?**
   When hash tables grow or rehash, keys and values are physically moved to new memory locations (evacuation). If Go allowed taking the address `&m[key].Field`, that pointer would become a dangling pointer to stale memory, causing memory corruption or segmentation faults.

---

### D. Mental Model

#### The Comma-Ok Resolution
```
Lookup: v, ok := inventory["out-of-stock-phone"]
Result: v = 0, ok = true  -> "Key EXISTS; value is 0"

Lookup: v, ok := inventory["discontinued-watch"]
Result: v = 0, ok = false -> "Key DOES NOT EXIST; v is zero value"
```

#### Why Struct Fields in Maps Cannot Be Mutated Directly
```
m := map[string]Point{"p1": {X: 1, Y: 2}}

m["p1"] returns a TEMPORARY COPY of Point{1, 2} on the stack!
m["p1"].X = 10 -> Modifying this temporary copy would NOT update the map bucket!
Compiler rejects it: "cannot assign to struct field m["p1"].X in map"

Fix: Store *Point (pointer)!
m := map[string]*Point{"p1": &Point{X: 1, Y: 2}}
m["p1"].X = 10 -> m["p1"] returns the pointer, dereferencing directly into heap memory!
```

---

### E. Syntax and Language Rules

1. **Lookup Forms:**
   - Single value: `val := m[key]` (returns zero-value if absent).
   - Comma-ok: `val, ok := m[key]` (`ok` is `true` if key exists, `false` otherwise).
   - Existence check only: `if _, ok := m[key]; ok { ... }`.
2. **In-Place Updates:**
   - `m[key]++` or `m[key] += delta` works safely on missing keys. If `key` is absent, it reads the zero-value, applies the operation, and inserts the entry.
3. **Non-Addressability Constraint:**
   - `&m[key]` is **illegal** (compile error: `cannot take the address of m[key]`).
   - `m[key].Field = x` is **illegal** when `m` stores struct values.
4. **Deletion & Clear:**
   - `delete(m, key)`: Deletes `key`. Safe no-op if key is absent or `m == nil`. Does not return a boolean.
   - `clear(m)` (Go 1.21+): Empties all entries, sets `len(m) = 0`, but **retains allocated bucket arrays** to eliminate reallocation on subsequent writes.

---

### F. Minimal Runnable Example

Available in the workspace at `lessons/07-maps/lesson-02-lookup-comma-ok/main.go`:

```go
package main

import "fmt"

type Account struct {
	Owner   string
	Balance int
}

func main() {
	inventory := map[string]int{
		"phone": 0, // In stock, 0 units
	}

	// 1. Comma-ok disambiguation
	if qty, ok := inventory["phone"]; ok {
		fmt.Printf("Phone in stock? %t (quantity: %d)\n", ok, qty)
	}

	if _, ok := inventory["watch"]; !ok {
		fmt.Println("Watch is completely absent from inventory")
	}

	// 2. Struct mutation via pointer map
	accounts := map[string]*Account{
		"acc_1": {Owner: "Alice", Balance: 100},
	}
	accounts["acc_1"].Balance += 50 // Valid because value is a pointer!
	fmt.Printf("Alice Balance: %d\n", accounts["acc_1"].Balance)

	// 3. delete and clear
	delete(inventory, "phone")
	fmt.Println("After delete len:", len(inventory))
}
```

Run command:
```powershell
go run lessons/07-maps/lesson-02-lookup-comma-ok/main.go
```

Output:
```text
Phone in stock? true (quantity: 0)
Watch is completely absent from inventory
Alice Balance: 150
After delete len: 0
```

---

### G. Internal Execution

1. **How `v, ok := m[k]` works in the runtime:**
   The Go compiler rewrites `v, ok := m[k]` into a call to `runtime.mapaccess2(t, h, key)`:
   - It hashes `key` with the map's randomized `hash0` seed.
   - It locates the bucket via the low-order bits of the hash.
   - It compares `tophash` (high 8 bits) and the key itself.
   - If found: returns `(unsafe.Pointer(&val), true)`.
   - If not found: returns `(unsafe.Pointer(&zeroVal), false)`.
2. **Bucket Memory Lifecycle on `delete()` vs `clear()`:**
   - Calling `delete(m, key)` zeroes the slot and sets `tophash` to `emptyOne`, but **does not shrink the map**. A map with 1,000,000 entries that has 999,999 entries deleted still retains the memory for all 1,000,000 bucket allocations!
   - Calling `clear(m)` in Go 1.21+ resets all bucket slots to empty, but keeps the underlying bucket slices allocated. If you need to repopulate the map, no allocations or memory requests to the OS occur.

---

### H. Practical Implementation

High-performance rate-limiter and visitor tracker:

```go
package main

import "fmt"

type VisitorStats struct {
	IP          string
	RequestCount int
	Blocked     bool
}

type RateLimiter struct {
	visitors map[string]*VisitorStats
}

func NewRateLimiter() *RateLimiter {
	return &RateLimiter{visitors: make(map[string]*VisitorStats, 1000)}
}

func (rl *RateLimiter) RecordRequest(ip string) bool {
	// Comma-ok lookup
	stats, exists := rl.visitors[ip]
	if !exists {
		stats = &VisitorStats{IP: ip, RequestCount: 1}
		rl.visitors[ip] = stats
		return true // Allowed
	}

	stats.RequestCount++
	if stats.RequestCount > 100 {
		stats.Blocked = true
		return false // Rate limited!
	}
	return true
}

func (rl *RateLimiter) ResetPeriod() {
	// Go 1.21+ clear(): resets counts while retaining pre-allocated buckets
	clear(rl.visitors)
}
```

---

### I. Incorrect versus Correct Implementation

#### Anti-Pattern: Mutating Struct Value Field in Map
```go
// INCORRECT: Will NOT compile!
type User struct { Score int }
m := map[string]User{"alice": {Score: 10}}

m["alice"].Score += 5 // COMPILE ERROR: cannot assign to struct field m["alice"].Score in map
```

#### Correct Implementation Option 1: Reassign Value
```go
// CORRECT: Read, mutate, reassign
u := m["alice"]
u.Score += 5
m["alice"] = u
```

#### Correct Implementation Option 2: Store Pointers
```go
// CORRECT (Preferred for mutable entities): Store pointer
mPtr := map[string]*User{"alice": {Score: 10}}
mPtr["alice"].Score += 5 // Clean and idiomatic
```

---

### J. Java and Python Comparison

| Operation | Go | Java (`Map<K, V>`) | Python (`dict`) |
|---|---|---|---|
| **Missing Key Lookup** | Returns zero value (no panic) | Returns `null` (unboxing risks NPE!) | Raises `KeyError` |
| **Existence Check** | `val, ok := m[key]` | `m.containsKey(key)` (2 lookups needed) | `key in d` |
| **In-place Increment** | `counts[word]++` | `m.merge(k, 1, Integer::sum)` | `d[k] = d.get(k, 0) + 1` |
| **Struct/Object Mutation** | Must use pointers (`map[K]*V`) | Modifies object reference directly | Modifies object reference directly |
| **Delete Absent Key** | `delete(m, k)` (safe no-op) | `m.remove(k)` (returns null) | `del d[k]` (raises `KeyError`) |
| **Clear Map** | `clear(m)` (retains buckets) | `m.clear()` | `d.clear()` |

---

### K. Engineering Decisions

- **When to use single-value `v := m[k]`:**
  - Counting / accumulation (`counts[w]++`).
  - When the zero-value has a natural default meaning (e.g. empty string, 0, nil).
- **When to use comma-ok `v, ok := m[k]`:**
  - Whenever the zero-value is a valid, distinct state (e.g. balance is $0, boolean flag is `false`).
  - When taking conditional branches based on key presence.
- **When to use `map[K]V` (value) vs `map[K]*V` (pointer):**
  - Use `map[K]V` for small, immutable value objects (e.g. `int`, `string`, small 2-field read-only structs). Reduces GC pointer-scanning overhead.
  - Use `map[K]*V` whenever the struct fields must be mutated in-place frequently or when the struct is large (>64 bytes).

---

### L. Hands-on Exercises

Starter code and automated tests are initialized in `exercises/07-maps/lesson-02-lookup-comma-ok/main.go`:

1. **Exercise 1 (Beginner):** Implement `GetPlayerStatus(scores map[string]int, player string) (score int, status string)` resolving zero-value ambiguity via comma-ok.
2. **Exercise 2 (Intermediate):** Implement `ValueSessionStore` and `PointerSessionStore` demonstrating the two canonical solutions to the struct non-addressability constraint.
3. **Exercise 3 (Advanced):** Implement `BatchBuffer` using `clear(m)` to recycle map buckets without triggering runtime allocations.

---

### M. Knowledge Verification

Please answer these 3 conceptual and code-reading questions:

1. **Memory & Addressability:** Why does the Go compiler disallow taking the address of a map element (`&m[key]`) or assigning directly to a struct field (`m[key].Field = val`)?
2. **Predict the Output:**
   ```go
   var counts map[string]int
   delete(counts, "missing")
   val, ok := counts["missing"]
   fmt.Println(val, ok)
   ```
   Does this code panic, and what does it print?
3. **Memory Retention:** If you insert 1,000,000 items into a map and then call `delete(m, key)` on every single item in a loop, does the Go runtime release the heap memory allocated for the hash table buckets back to the OS? Why or why not?

---

### N. Summary

- `v := m[k]` safely returns the zero-value if `k` is absent.
- The **comma-ok idiom** `v, ok := m[k]` resolves zero-value ambiguity.
- Map values are **non-addressable**; use `map[K]*T` or reassign values to modify struct fields.
- `delete(m, k)` is a safe no-op on missing keys or nil maps.
- `clear(m)` empties a map while **retaining allocated buckets** for optimal reuse.
- **Next Topic:** `MOD-07-LES-03: Iteration non-determinism, runtime hash tables, buckets, and evacuation`.

---

**Available Actions:**
- Reply with answers to **Knowledge Verification** and `REVIEW MY CODE` to evaluate exercise solutions.
- Or reply `SKIP_NEXT` to advance to **MOD-07-LES-03**.
- Or use `REVISIT_EXERCISE` / `REVISIT_EXERCISE_ALL` to return to earlier exercises from Modules 4, 5, 6, or 7.