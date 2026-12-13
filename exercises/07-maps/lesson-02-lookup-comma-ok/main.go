package main

import (
	"fmt"
)

// Exercise 1: Zero-Value Disambiguation & Player Status
//
// Disambiguate score=0 from missing player using the comma-ok idiom:
// - Missing player: (0, "NOT_FOUND")
// - Player exists with score 0: (0, "UNRANKED")
// - Player exists with score > 0: (score, "ACTIVE")
func GetPlayerStatus(scores map[string]int, player string) (score int, status string) {
	// TODO: Implement comma-ok lookup
	return 0, "NOT_FOUND"
}

// Exercise 2: Overcoming Struct Non-Addressability

type Session struct {
	Token       string
	AccessCount int
	IsActive    bool
}

// ValueSessionStore holds map of Session values
type ValueSessionStore struct {
	store map[string]Session
}

func NewValueSessionStore() *ValueSessionStore {
	return &ValueSessionStore{store: make(map[string]Session)}
}

func (s *ValueSessionStore) Touch(token string) bool {
	// TODO: Read, mutate AccessCount, and reassign struct value
	return false
}

func (s *ValueSessionStore) Revoke(token string) {
	// TODO: Delete token from store
}

// PointerSessionStore holds map of *Session pointers
type PointerSessionStore struct {
	store map[string]*Session
}

func NewPointerSessionStore() *PointerSessionStore {
	return &PointerSessionStore{store: make(map[string]*Session)}
}

func (s *PointerSessionStore) Touch(token string) bool {
	// TODO: Directly mutate session pointer
	return false
}

func (s *PointerSessionStore) Revoke(token string) {
	// TODO: Delete token from store
}

// Exercise 3: High-Throughput Batch Buffer with clear()

type BatchBuffer struct {
	data map[string]int64
}

func NewBatchBuffer(capacityHint int) *BatchBuffer {
	return &BatchBuffer{data: make(map[string]int64, capacityHint)}
}

func (b *BatchBuffer) Record(key string, val int64) {
	// TODO: Record or increment key
}

func (b *BatchBuffer) Read(key string) (int64, bool) {
	// TODO: Comma-ok read
	return 0, false
}

func (b *BatchBuffer) Len() int {
	return len(b.data)
}

func (b *BatchBuffer) Reset() {
	// TODO: Use clear() to empty map while retaining bucket memory
}

func main() {
	fmt.Println("=== Exercises 7.2: Lookup, Comma-Ok, Deletion, and Addressability ===")

	// --- Test Exercise 1 ---
	fmt.Println("\nTesting Exercise 1: GetPlayerStatus...")
	leaderboard := map[string]int{
		"Alice": 150,
		"Bob":   0, // Registered, 0 score
	}

	s1, st1 := GetPlayerStatus(leaderboard, "Alice")
	if s1 == 150 && st1 == "ACTIVE" {
		fmt.Println("  [PASS] Alice: score=150, status=ACTIVE")
	} else {
		fmt.Printf("  [FAIL] Alice: got score=%d, status=%q\n", s1, st1)
	}

	s2, st2 := GetPlayerStatus(leaderboard, "Bob")
	if s2 == 0 && st2 == "UNRANKED" {
		fmt.Println("  [PASS] Bob (0 score): score=0, status=UNRANKED")
	} else {
		fmt.Printf("  [FAIL] Bob: got score=%d, status=%q\n", s2, st2)
	}

	s3, st3 := GetPlayerStatus(leaderboard, "Charlie")
	if s3 == 0 && st3 == "NOT_FOUND" {
		fmt.Println("  [PASS] Charlie (missing): score=0, status=NOT_FOUND")
	} else {
		fmt.Printf("  [FAIL] Charlie: got score=%d, status=%q\n", s3, st3)
	}

	// --- Test Exercise 2 ---
	fmt.Println("\nTesting Exercise 2: Struct Addressability Stores...")
	valStore := NewValueSessionStore()
	valStore.store["tok_1"] = Session{Token: "tok_1", AccessCount: 1, IsActive: true}
	if valStore.Touch("tok_1") && valStore.store["tok_1"].AccessCount == 2 {
		fmt.Println("  [PASS] ValueSessionStore successfully incremented access count to 2")
	} else {
		fmt.Printf("  [FAIL] ValueSessionStore Touch failed: %v\n", valStore.store["tok_1"])
	}

	ptrStore := NewPointerSessionStore()
	ptrStore.store["tok_2"] = &Session{Token: "tok_2", AccessCount: 10, IsActive: true}
	if ptrStore.Touch("tok_2") && ptrStore.store["tok_2"].AccessCount == 11 {
		fmt.Println("  [PASS] PointerSessionStore successfully incremented access count to 11")
	} else {
		fmt.Printf("  [FAIL] PointerSessionStore Touch failed: %v\n", ptrStore.store["tok_2"])
	}

	ptrStore.Revoke("tok_2")
	if _, exists := ptrStore.store["tok_2"]; !exists {
		fmt.Println("  [PASS] Revoke successfully deleted session")
	} else {
		fmt.Println("  [FAIL] Revoke failed to delete session")
	}

	// --- Test Exercise 3 ---
	fmt.Println("\nTesting Exercise 3: BatchBuffer with clear()...")
	buffer := NewBatchBuffer(100)
	buffer.Record("item_1", 100)
	buffer.Record("item_2", 200)

	if buffer.Len() == 2 {
		fmt.Println("  [PASS] BatchBuffer recorded 2 items")
	} else {
		fmt.Printf("  [FAIL] Expected Len=2, got %d\n", buffer.Len())
	}

	buffer.Reset()
	if buffer.Len() == 0 {
		_, found := buffer.Read("item_1")
		if !found {
			fmt.Println("  [PASS] BatchBuffer.Reset() cleared all items with clear()")
		} else {
			fmt.Println("  [FAIL] item_1 still found after Reset")
		}
	} else {
		fmt.Printf("  [FAIL] Expected Len=0 after Reset, got %d\n", buffer.Len())
	}
}
