// Exercise workspace for MOD-02-LES-01: Lexical Structure and Literals.
package main

import (
	"fmt"
)

// TODO: Define DefaultTimeout and internalApiKey for Exercise 2
const DefaultTimeout = 30
const internalApiKey = "123sad12321sad1w23"

func main() {
	fmt.Println("=== Module 2, Lesson 1: Exercise Workspace ===")
	// TODO: Implement Exercise 1 (maxRequests, networkMask, sqlQuery, windowsPath)
	maxRequests := 25_000_000
	networkMask := 0b1111_0000
	sqlQuery := `SELECT * FROM users
	where department="IT"`
	windowsPath := "C:\\Program Files\\App"
	fmt.Println("maxRequests:", maxRequests)
	fmt.Println("networkMask:", networkMask)
	fmt.Println("sqlQuery:", sqlQuery)
	fmt.Println("windowsPath:", windowsPath)
}
