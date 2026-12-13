// Package main defines the entry point for this standalone executable.
package main

// Grouped (factored) import declaration.
// Go automatically enforces that every imported package must be used.
import (
	"fmt"
	"os"
	"time"
)

// The init() function runs automatically before main().
// It takes no arguments, returns no values, and is used for setup.
func init() {
	fmt.Println("[Lifecycle] 1. init() executed: preparing runtime environment.")
}

// The main() function is the primary entry point of the executable.
// Unlike Java (public static void main(String[] args)) or C (int main(int argc, char *argv[])),
// Go's main() takes NO parameters and returns NO values.
func main() {
	fmt.Println("[Lifecycle] 2. main() started.")

	// Accessing program name and command-line arguments via os.Args
	programName := os.Args[0]
	argCount := len(os.Args)

	// Formatted printing using fmt.Printf and verbs (%s for string, %d for integer)
	fmt.Printf("[Arguments] Program Binary: %s\n", programName)
	fmt.Printf("[Arguments] Total Elements in os.Args: %d\n", argCount)

	// Inspecting current timestamp
	currentTime := time.Now().Format("15:04:05")
	fmt.Printf("[Execution] Current Time: %s\n", currentTime)

	fmt.Println("[Lifecycle] 3. main() completed. Program will now exit with code 0.")
}
