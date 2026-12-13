// Starter workspace for MOD-01-LES-01 exercises.
// You can edit this file or create separate files to solve the exercises.
package main

import (
	"fmt"
	"os"
	"runtime"
	"strings"
)

func main() {
	fmt.Println("Exercise workspace ready. Implement your solution here.")
	// TODO: Implement Exercise 1, 2, or 3
	// Exercise 1
	fmt.Println(runtime.Version())
	fmt.Println(runtime.GOOS)
	fmt.Println(runtime.GOARCH)
	fmt.Println(runtime.NumCPU())
	currDir, err := os.Getwd()
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println(currDir)
	}

	// Exercie 2
	border := strings.Repeat("=", 50)
	fmt.Println(border)
	fmt.Println("Service Name: Inventory-Core")
	fmt.Println("Environment: production")
	fmt.Println("Go Version:", runtime.Version())
	fmt.Println("GOMAXPROCS:", runtime.GOMAXPROCS(0))
	fmt.Println("Goroutine Count:", runtime.NumGoroutine())
	fmt.Println(border)
}
