package main

import (
	"fmt"
	"maps"
	"sync"
)

// ThreadSafeCache wraps a standard Go map with sync.RWMutex for safe concurrent access.
type ThreadSafeCache struct {
	mu    sync.RWMutex
	store map[string]int
}

func NewThreadSafeCache() *ThreadSafeCache {
	return &ThreadSafeCache{
		store: make(map[string]int),
	}
}

func (c *ThreadSafeCache) Get(key string) (int, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	val, ok := c.store[key]
	return val, ok
}

func (c *ThreadSafeCache) Set(key string, val int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.store[key] = val
}

func main() {
	fmt.Println("=== MOD-07-LES-04: Map Concurrency & Standard maps Package ===")
	fmt.Println()

	// 1. Thread-Safe Concurrent Map Operations via sync.RWMutex
	fmt.Println("--- 1. Synchronized Concurrent Access (sync.RWMutex) ---")
	cache := NewThreadSafeCache()
	var wg sync.WaitGroup

	// Launch 5 concurrent writers
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				key := fmt.Sprintf("worker_%d_item_%d", workerID, j)
				cache.Set(key, j)
			}
		}(i)
	}

	// Launch 5 concurrent readers
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				key := fmt.Sprintf("worker_%d_item_%d", workerID, j)
				_, _ = cache.Get(key)
			}
		}(i)
	}

	wg.Wait()
	fmt.Println("Successfully executed 1,000 concurrent reads & writes with zero race conditions!")
	fmt.Println()

	// 2. The Standard Library 'maps' Package (Go 1.21+)
	fmt.Println("--- 2. Standard 'maps' Package (Go 1.21+) ---")
	original := map[string]int{"cpu": 4, "ram_gb": 16, "disk_gb": 512}

	// maps.Clone: shallow copy
	cloned := maps.Clone(original)
	fmt.Printf("Original:    %v\n", original)
	fmt.Printf("maps.Clone:  %v\n", cloned)
	fmt.Printf("maps.Equal:  %t\n", maps.Equal(original, cloned))

	// Mutate clone; verify independence
	cloned["ram_gb"] = 32
	fmt.Printf("After mutating clone: maps.Equal = %t\n", maps.Equal(original, cloned))
	fmt.Println()

	// maps.Copy: copy src into dst
	dst := map[string]int{"os_version": 11}
	maps.Copy(dst, original)
	fmt.Printf("maps.Copy into dst: %v\n", dst)
	fmt.Println()

	// maps.DeleteFunc: conditional deletion
	fmt.Println("--- 3. maps.DeleteFunc Filtering ---")
	serviceMetrics := map[string]int{
		"auth_errors":  0,
		"db_errors":    5,
		"cache_misses": 120,
		"api_errors":   0,
	}
	fmt.Printf("Before DeleteFunc: %v\n", serviceMetrics)

	// Filter out all zero metrics
	maps.DeleteFunc(serviceMetrics, func(key string, val int) bool {
		return val == 0
	})
	fmt.Printf("After removing 0 values: %v\n", serviceMetrics)
}
