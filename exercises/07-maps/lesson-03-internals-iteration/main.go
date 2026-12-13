package main

import (
	"fmt"
	"slices"
	"strings"
)

// Exercise 1: Deterministic Key-Value Extraction
//
// Extract keys, sort them using slices.Sort(), and return corresponding ordered values.
func SortedKeysAndValues(m map[string]int) (sortedKeys []string, orderedValues []int) {
	// TODO: Implement deterministic sorted extraction
	return nil, nil
}

// Exercise 2: Canonical Deterministic JSON Serializer
//
// Format: {"key1":"val1","key2":"val2"} with keys sorted alphabetically.
func CanonicalJSON(payload map[string]string) string {
	// TODO: Implement canonical JSON builder
	return "{}"
}

// Exercise 3: Self-Compacting Cache to Prevent Memory Leaks

type CacheItem struct {
	Val       string
	ExpiresAt int64
}

type CompactingCache struct {
	store map[string]CacheItem
}

func NewCompactingCache(capacityHint int) *CompactingCache {
	return &CompactingCache{store: make(map[string]CacheItem, capacityHint)}
}

func (c *CompactingCache) Set(key string, val string, expiresAt int64) {
	c.store[key] = CacheItem{Val: val, ExpiresAt: expiresAt}
}

func (c *CompactingCache) Get(key string, now int64) (string, bool) {
	item, ok := c.store[key]
	if !ok || item.ExpiresAt <= now {
		return "", false
	}
	return item.Val, true
}

func (c *CompactingCache) Len() int {
	return len(c.store)
}

// PruneAndCompact evicts expired entries. If expired > 50% of total, re-allocates
// a fresh map to release old bucket memory back to the GC.
func (c *CompactingCache) PruneAndCompact(now int64) (prunedCount int, reallocated bool) {
	// TODO: Implement pruning and compaction logic
	return 0, false
}

func main() {
	fmt.Println("=== Exercises 7.3: Iteration Non-Determinism & Memory Compaction ===")

	// --- Test Exercise 1 ---
	fmt.Println("\nTesting Exercise 1: SortedKeysAndValues...")
	testScores := map[string]int{
		"zebra": 10,
		"apple": 50,
		"mango": 30,
	}
	keys, vals := SortedKeysAndValues(testScores)
	if slices.Equal(keys, []string{"apple", "mango", "zebra"}) && slices.Equal(vals, []int{50, 30, 10}) {
		fmt.Printf("  [PASS] SortedKeysAndValues: keys=%v, vals=%v\n", keys, vals)
	} else {
		fmt.Printf("  [FAIL] Expected keys=[apple mango zebra], vals=[50 30 10], got keys=%v vals=%v\n", keys, vals)
	}

	// --- Test Exercise 2 ---
	fmt.Println("\nTesting Exercise 2: CanonicalJSON...")
	params := map[string]string{
		"timestamp": "1700000000",
		"action":    "transfer",
		"amount":    "500",
	}
	jsonStr := CanonicalJSON(params)
	expectedJSON := `{"action":"transfer","amount":"500","timestamp":"1700000000"}`
	if jsonStr == expectedJSON {
		fmt.Printf("  [PASS] CanonicalJSON: %s\n", jsonStr)
	} else {
		fmt.Printf("  [FAIL] got %s\n  expected %s\n", jsonStr, expectedJSON)
	}

	// --- Test Exercise 3 ---
	fmt.Println("\nTesting Exercise 3: CompactingCache...")
	cache := NewCompactingCache(10)
	now := int64(1000)

	// Insert 4 items: 3 will be expired at now=1000, 1 active
	cache.Set("active_1", "v1", 2000)
	cache.Set("expired_1", "v2", 500)
	cache.Set("expired_2", "v3", 600)
	cache.Set("expired_3", "v4", 700)

	pruned, reallocated := cache.PruneAndCompact(now)
	// 3 out of 4 (75% > 50%) expired -> should trigger reallocation
	if pruned == 3 && reallocated && cache.Len() == 1 {
		val, ok := cache.Get("active_1", now)
		if ok && val == "v1" {
			fmt.Println("  [PASS] CompactingCache successfully pruned 3 items and reallocated map")
		} else {
			fmt.Println("  [FAIL] Active item lost during compaction")
		}
	} else {
		fmt.Printf("  [FAIL] Expected pruned=3, reallocated=true, len=1; got pruned=%d, reallocated=%t, len=%d\n",
			pruned, reallocated, cache.Len())
	}

	_ = strings.Builder{}
}
