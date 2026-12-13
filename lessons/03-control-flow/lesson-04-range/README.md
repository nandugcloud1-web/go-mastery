# Module 3, Lesson 4: `range` Semantics, Collections, and Modern Loop-Variable Scoping

- **Identifier:** `MOD-03-LES-04`
- **Difficulty:** Foundational
- **Prerequisites:** `MOD-03-LES-01` through `MOD-03-LES-03`
- **Estimated Study Time:** 25-30 minutes

---

## 1. Real-World Engineering Problem

When processing collections (slices, arrays, maps, strings), engineers encounter subtle performance and correctness traps:

- **The Value Mutation Trap:** In Python or Java, iterating through a collection of objects often yields references. Mutating an attribute on the loop item mutates the underlying collection item. In Go, **`range` yields copies by value**. Modifying the loop variable does NOT change the slice element, surprising developers coming from other languages.
- **The String Unicode Splitting Trap:** In languages that index strings naively by byte, iterating through multi-byte international text slices characters across byte boundaries. Go's `range` over strings automatically decodes UTF-8 into 32-bit runes, but the index is the **byte offset**, which jumps by 2, 3, or 4 bytes for non-ASCII text.
- **The Historic Closure Capture Bug:** Prior to Go 1.22, Go reused a single memory location for the loop variable across all iterations. Spawning a goroutine or saving a closure inside a loop caused every closure to observe the *final* iteration's value—one of the most common concurrency bugs in Go's history. Go 1.22 permanently fixed this by giving every iteration its own distinct variable.

---

## 2. The `range` Forms by Data Type

The `range` keyword adapts dynamically depending on the data type being iterated:

| Type | First Variable | Second Variable | Example Syntax |
|---|---|---|---|
| **Integer (Go 1.22+)** | `i` (0 to n-1) | *(None)* | `for i := range 5 { ... }` |
| **Slice / Array** | `index int` | `value T` (Copy of element) | `for i, v := range slice { ... }` |
| **String** | `byteOffset int` | `runeVal rune` (Decoded Unicode) | `for i, r := range "Hello" { ... }` |
| **Map** | `key K` | `val V` (Copy of value) | `for k, v := range myMap { ... }` |
| **Channel** | `msg T` | *(None)* | `for msg := range ch { ... }` |

---

## 3. Discarding Unneeded Elements with `_`

Go requires every declared variable to be used. If you do not need the index or the value, use the blank identifier `_`:

```go
servers := []string{"web-01", "api-02"}

// 1. Need value only (discard index with _):
for _, s := range servers {
    fmt.Println(s)
}

// 2. Need index only:
for i := range servers { // No need for _ here!
    fmt.Println(i)
}

// 3. Need neither (loop len(servers) times):
for range servers {
    ping()
}
```

---

## 4. The Critical "Value is a Copy" Invariant

When ranging over a slice:
```go
numbers := []int{10, 20, 30}

for _, v := range numbers {
    v = v * 2 // ⚠️ 'v' is a temporary local copy!
}
fmt.Println(numbers) // PRINTS [10, 20, 30] (UNCHANGED!)
```

### How to Mutate Elements in a Slice:
To modify the elements in place, use the **index** to access the backing slice memory:
```go
for i := range numbers {
    numbers[i] = numbers[i] * 2 // Modifies the slice directly!
}
fmt.Println(numbers) // PRINTS [20, 40, 60]
```

---

## 5. Ranging Over Strings: Bytes vs. Runes

When ranging over a string, Go automatically performs UTF-8 decoding:
- The first value is the **byte offset** where the rune begins.
- The second value is the **rune** (32-bit Unicode code point).

```go
text := "A世B"
for idx, r := range text {
    fmt.Printf("[%d] %c\n", idx, r)
}
```
**Output:**
```text
[0] A  (takes 1 byte, next offset is 1)
[1] 世 (takes 3 bytes, next offset is 4!)
[4] B  (takes 1 byte)
```
Notice index `2` and `3` are skipped! The index jumps from `1` straight to `4` because `'世'` consumes 3 bytes.

---

## 6. Modern Go 1.22+ Loop Variable Semantics

In Go versions prior to 1.22:
- A single variable was created for the loop and its value was overwritten each iteration.
- Passing `v` to a closure or goroutine captured the shared variable, causing concurrency bugs.

**Modern Go 1.22+ Guarantee:**
Every iteration of a `for` loop now allocates **a brand-new variable instance in its own lexical scope**. You can safely pass loop variables into goroutines and closures without manual copying (`v := v`).

---

## 7. Java and Python Comparison

| Feature | Go | Java | Python |
|---|---|---|---|
| **Collection iteration** | `for i, v := range coll` | `for (T v : coll)` or `forEach` | `for i, v in enumerate(coll):` |
| **Element semantics** | `v` is a **shallow copy** | `v` is an object reference | `v` is an object reference |
| **Integer range** | `for i := range 5` (Go 1.22+) | `for (int i = 0; i < 5; i++)` | `for i in range(5):` |
| **String iteration** | Yields byte offset + decoded 32-bit `rune` | Iterates 16-bit `char`s (broken on emojis) | Yields 1-character `str` objects |
