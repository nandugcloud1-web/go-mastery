package main

import (
	"fmt"
	"unsafe"
)

type Coordinate struct {
	X int
	Y int
}

type UserSession struct {
	ID   string
	Role string
}

func main() {
	fmt.Println("=== MOD-07-LES-01: Map Declarations, Nil Maps & Key Comparability ===")
	fmt.Println()

	// 1. Map Anatomy & Pointer Nature
	fmt.Println("--- 1. Map Anatomy (8-Byte Pointer to runtime.hmap) ---")
	var nilMap map[string]int
	fmt.Printf("nilMap value:        %v (is nil? %t)\n", nilMap, nilMap == nil)
	fmt.Printf("sizeof(map[string]int): %d bytes (pointer to runtime.hmap)\n", unsafe.Sizeof(nilMap))
	fmt.Println()

	// 2. The Nil Map Read vs. Write Behavior
	fmt.Println("--- 2. Nil Map Behavior: Safe Read vs. Fatal Write ---")
	// Safe read: returns zero value
	readVal := nilMap["non_existent_key"]
	fmt.Printf("Reading from nil map: nilMap[\"non_existent_key\"] = %d (Safe!)\n", readVal)

	// Writing to a nil map triggers a fatal runtime panic!
	fmt.Println("Attempting `nilMap[\"key\"] = 10` causes RUNTIME PANIC:")
	fmt.Println("  'panic: assignment to entry in nil map'")
	fmt.Println("Why? Because a nil map has no allocated hmap struct or bucket memory.")
	fmt.Println()

	// 3. Map Initialization: Literal vs. make() vs. make() with Hint
	fmt.Println("--- 3. Proper Map Initialization ---")
	// Empty literal
	m1 := map[string]int{}
	m1["first"] = 100 // Safe!

	// make() with default capacity
	m2 := make(map[string]int)
	m2["second"] = 200 // Safe!

	// make() with capacity hint (PRE-ALLOCATION)
	// In high-performance backend code, always provide a hint when size is known!
	m3 := make(map[string]int, 1000)
	m3["third"] = 300 // Pre-allocated buckets eliminate dynamic reallocation churn!

	fmt.Printf("m1 len: %d, m2 len: %d, m3 len: %d\n", len(m1), len(m2), len(m3))
	fmt.Println()

	// 4. Key Comparability Constraints
	fmt.Println("--- 4. Valid Map Key Types (Strictly Comparable) ---")

	// Primitive keys
	counts := map[int]string{1: "One", 2: "Two"}
	fmt.Printf("Integer keys:      %v\n", counts)

	// Struct keys (Valid because Coordinate has only comparable fields: int, int)
	grid := map[Coordinate]string{
		{X: 0, Y: 0}: "Origin",
		{X: 1, Y: 5}: "Waypoint Alpha",
	}
	fmt.Printf("Struct key lookup: %q\n", grid[Coordinate{X: 1, Y: 5}])

	// Array keys (Valid because [3]int is comparable; slices []int are NOT!)
	colorRGB := map[[3]uint8]string{
		{255, 0, 0}:   "Red",
		{0, 255, 0}:   "Green",
		{0, 0, 255}:   "Blue",
	}
	fmt.Printf("Array key lookup:  %q\n", colorRGB[[3]uint8{255, 0, 0}])

	// Pointer keys
	u1 := &UserSession{ID: "usr_1", Role: "admin"}
	activeAdmins := map[*UserSession]bool{u1: true}
	fmt.Printf("Pointer key match: %t\n", activeAdmins[u1])
	fmt.Println()

	// 5. Prohibited Map Key Types
	fmt.Println("--- 5. Prohibited Map Key Types (Compile-Time Errors) ---")
	fmt.Println("The following types CANNOT be map keys because they are not comparable:")
	fmt.Println("  1. Slices:      map[[]byte]int       (INVALID: slices are not comparable)")
	fmt.Println("  2. Maps:        map[map[string]int]int (INVALID: maps are not comparable)")
	fmt.Println("  3. Functions:   map[func()]int       (INVALID: functions are not comparable)")
	fmt.Println("  4. Structs containing slices/maps/funcs (INVALID)")
}
