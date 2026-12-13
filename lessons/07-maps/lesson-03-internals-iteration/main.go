package main

import (
	"fmt"
	"runtime"
	"slices"
)

func main() {
	fmt.Println("=== MOD-07-LES-03: Map Iteration Non-Determinism & Runtime Internals ===")
	fmt.Println()

	// 1. Proof of Map Iteration Randomization
	fmt.Println("--- 1. Iteration Randomization (Deliberate Non-Determinism) ---")
	m := map[string]int{
		"alpha": 1, "beta": 2, "gamma": 3, "delta": 4, "epsilon": 5, "zeta": 6,
	}

	fmt.Println("Iterating 4 times over the exact same map:")
	for run := 1; run <= 4; run++ {
		fmt.Printf("Run %d: ", run)
		for k := range m {
			fmt.Printf("%s ", k)
		}
		fmt.Println()
	}
	fmt.Println("Note: Go's mapiterinit deliberately randomizes the starting bucket on every loop!")
	fmt.Println()

	// 2. Deterministic Sorted Iteration Pattern
	fmt.Println("--- 2. Deterministic Sorted Iteration Pattern ---")
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys) // Go 1.21+ slices.Sort (PDQSort)

	fmt.Printf("Deterministic sorted order: ")
	for _, k := range keys {
		fmt.Printf("%s:%d ", k, m[k])
	}
	fmt.Println("\n")

	// 3. Map Growth & Memory Retention Trap
	fmt.Println("--- 3. Memory Retention Trap (Buckets Never Shrink on delete) ---")
	var memStatsBefore, memStatsGrown, memStatsDeleted runtime.MemStats

	runtime.GC()
	runtime.ReadMemStats(&memStatsBefore)

	// Step A: Populate large map (100,000 entries)
	largeMap := make(map[int]int)
	for i := 0; i < 100000; i++ {
		largeMap[i] = i * 2
	}
	runtime.GC()
	runtime.ReadMemStats(&memStatsGrown)

	// Step B: Delete all 100,000 entries
	for i := 0; i < 100000; i++ {
		delete(largeMap, i)
	}
	runtime.GC()
	runtime.ReadMemStats(&memStatsDeleted)

	allocatedGrownMB := float64(memStatsGrown.Alloc-memStatsBefore.Alloc) / (1024 * 1024)
	allocatedDeletedMB := float64(memStatsDeleted.Alloc-memStatsBefore.Alloc) / (1024 * 1024)

	fmt.Printf("Heap after inserting 100k items: ~%.2f MB (len = %d)\n", allocatedGrownMB, 100000)
	fmt.Printf("Heap after deleting 100k items:  ~%.2f MB (len = %d)\n", allocatedDeletedMB, len(largeMap))
	fmt.Println("Notice: Memory remained allocated! delete() zeroes slots but does NOT free bucket arrays!")

	// Step C: Proper cleanup (re-allocate map or nil out reference)
	largeMap = nil // Drops reference to hmap
	runtime.GC()
	var memStatsFreed runtime.MemStats
	runtime.ReadMemStats(&memStatsFreed)
	fmt.Printf("Heap after largeMap = nil:       ~%.2f MB (GC swept all buckets!)\n", float64(memStatsFreed.Alloc)/(1024*1024))
}
