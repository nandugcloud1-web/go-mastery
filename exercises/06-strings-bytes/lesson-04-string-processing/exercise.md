# Exercise Set 6.4: String Processing with `strings`, `bytes`, `strconv`, and `strings.Builder`

## Objective
Master production-grade string building, allocation minimization with `strings.Builder.Grow()`, URL/query parsing, and zero-reflection formatting using `strconv`.

---

### Exercise 1: Single-Allocation CSV Row Generator (Beginner)
**Problem**:
Generating CSV files row-by-row with `+` concatenation produces huge GC spikes. Implement an allocation-optimized row builder.

**Requirements**:
Implement `BuildCSVRow(fields []string) string`:
1. Calculate the exact byte size needed: sum of all field lengths + `len(fields)-1` commas + 1 byte for `\n`.
2. Initialize a `strings.Builder` and call `sb.Grow(exactSize)`.
3. Write fields separated by commas and terminated by `\n`.
4. Ensure the entire operation performs strictly **1.0 heap allocation** (verified with `testing.AllocsPerRun`).
5. If `len(fields) == 0`, return `""`.

---

### Exercise 2: Query String Parser (Intermediate)
**Problem**:
Build a fast HTTP query parameter parser without pulling in heavyweight HTTP server dependencies.

**Requirements**:
Implement `ParseQueryString(raw string) (map[string]string, error)`:
1. Strip leading `?` if present using `strings.TrimPrefix`.
2. Handle empty queries: return an empty map and `nil` error.
3. Split on `&` using `strings.Split`.
4. For each key-value pair, split into key and value on `=` using `strings.Cut` (or `strings.SplitN`).
5. If a key is empty (e.g. `&=value`), return an `errors.New("empty key in query string")`.
6. Replace all occurrences of `+` with a space character `' '` in both key and value.
7. Return the parsed `map[string]string`.

---

### Exercise 3: High-Performance Metric Line Protocol Formatter (Advanced)
**Problem**:
An observability agent forwards millions of metric points per second to an ingestion endpoint. Using `fmt.Sprintf` creates excessive heap churn.

**Requirements**:
Implement `FormatMetric(name string, count int64, latency float64, tags map[string]string) string`:
1. Output format: `<name>,<sorted_tags> count=<count>i,latency=<latency_with_2_decimals>`
   Example: `http_requests,env=prod,method=GET count=4500i,latency=12.35`
2. Tags must be sorted alphabetically by key: `k1=v1,k2=v2`. If tags is empty, omit the comma and tags section: `<name> count=...`.
3. Use `strconv.FormatInt(count, 10)` and `strconv.FormatFloat(latency, 'f', 2, 64)`.
4. Build the final string using `strings.Builder` with `sb.Grow()` pre-allocation.
