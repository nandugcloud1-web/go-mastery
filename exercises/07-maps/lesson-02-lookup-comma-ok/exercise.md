# Exercise Set 7.2: Lookup, Comma-Ok, Deletion, and Struct Addressability

## Objective
Master the comma-ok idiom, resolve the zero-value ambiguity, solve the struct-in-map non-addressability constraint, and apply `clear()` for zero-allocation cache recycling.

---

### Exercise 1: Zero-Value Disambiguation & Player Status (Beginner)
**Problem**:
A leaderboard system stores player scores in `map[string]int`. A score of `0` means the player has joined the tournament but has not scored yet, while an absent key means the player is not registered.

**Requirements**:
Implement `GetPlayerStatus(scores map[string]int, player string) (score int, status string)`:
1. Use the comma-ok idiom (`score, ok := scores[player]`).
2. If `!ok`, return `(0, "NOT_FOUND")`.
3. If `ok` and `score == 0`, return `(0, "UNRANKED")`.
4. If `ok` and `score > 0`, return `(score, "ACTIVE")`.

---

### Exercise 2: Overcoming Struct Non-Addressability (Intermediate)
**Problem**:
In Go, modifying an inner field of a struct value stored directly in a map (e.g. `m[key].Field++`) is a compile-time error. Implement two idiomatic solutions.

**Requirements**:
Define `type Session struct { Token string; AccessCount int; IsActive bool }`.
Implement:
1. `ValueSessionStore`:
   - Holds `store map[string]Session`.
   - Implement `Touch(token string) bool`: finds session, increments `AccessCount`, updates `store`, and returns `true`. Returns `false` if not found.
2. `PointerSessionStore`:
   - Holds `store map[string]*Session`.
   - Implement `Touch(token string) bool`: finds `*Session`, directly mutates `AccessCount++`, and returns `true`. Returns `false` if not found.
3. Both stores must implement `Revoke(token string)` using `delete()`.

---

### Exercise 3: High-Throughput Batch Buffer with `clear()` (Advanced)
**Problem**:
A stream-processing worker processes batches of 5,000 events every 100 milliseconds. Reallocating a new map each batch creates heavy GC churn. Using `delete()` in a loop on 5,000 items is slow.

**Requirements**:
Implement `BatchBuffer`:
1. Initialize with `make(map[string]int64, 5000)`.
2. Implement `Record(key string, val int64)`.
3. Implement `Read(key string) (int64, bool)`.
4. Implement `Len() int`.
5. Implement `Reset()`:
   - Use built-in `clear(b.data)` (Go 1.21+) instead of re-allocating `b.data = make(...)`.
   - Verify that after `Reset()`, `Len()` is `0`, all prior entries are deleted, and writing new items reuses the pre-allocated buckets without GC allocations.
