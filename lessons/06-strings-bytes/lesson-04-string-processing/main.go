package main

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"
	"testing"
)

func main() {
	fmt.Println("=== MOD-06-LES-04: High-Performance String & Byte Processing ===")
	fmt.Println()

	// 1. strings.Builder vs. Naive '+' Concatenation
	fmt.Println("--- 1. strings.Builder & Grow() Pre-Allocation ---")
	var sb strings.Builder
	// Pre-allocate buffer to eliminate intermediate reallocation copying
	sb.Grow(64)
	sb.WriteString("Host: ")
	sb.WriteString("api.example.com")
	sb.WriteByte(':')
	sb.WriteString(strconv.Itoa(8443))
	sb.WriteRune(' ')
	sb.WriteString("🚀")

	result := sb.String() // Zero-copy materialization!
	fmt.Printf("Built string: %q (len=%d, cap=%d)\n", result, sb.Len(), sb.Cap())
	fmt.Println()

	// 2. strings.Builder No-Copy Panic Trap
	fmt.Println("--- 2. strings.Builder Value-Copy Trap ---")
	var b1 strings.Builder
	b1.WriteString("hello")
	// Copying b1 by value after use is prohibited!
	// Uncommenting the next lines causes a runtime panic:
	// b2 := b1
	// b2.WriteString(" world") // PANIC: strings: illegal use of non-zero Builder copied by value
	fmt.Println("Rule: Always pass *strings.Builder by pointer, never by value!")
	fmt.Println()

	// 3. strings vs bytes Package Symmetry
	fmt.Println("--- 3. strings and bytes Package Symmetry ---")
	token := "  Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9  "
	trimmed := strings.TrimSpace(token)
	hasPrefix := strings.HasPrefix(trimmed, "Bearer ")
	jwt := strings.TrimPrefix(trimmed, "Bearer ")

	fmt.Printf("Raw:        %q\n", token)
	fmt.Printf("Trimmed:    %q\n", trimmed)
	fmt.Printf("HasPrefix:  %t\n", hasPrefix)
	fmt.Printf("JWT Token:  %q\n", jwt)

	// Symmetrical operation on []byte
	byteToken := []byte("  Bearer secret-token-bytes  ")
	byteTrimmed := bytes.TrimSpace(byteToken)
	byteJWT := bytes.TrimPrefix(byteTrimmed, []byte("Bearer "))
	fmt.Printf("Byte JWT:   %s\n", string(byteJWT))
	fmt.Println()

	// 4. strconv vs fmt.Sprintf Performance
	fmt.Println("--- 4. strconv vs fmt.Sprintf ---")
	port := 8080

	// fmt.Sprintf uses reflection, interface boxing, and runtime format parsing
	fmtStr := fmt.Sprintf("%d", port)
	// strconv.Itoa is a direct, optimized integer-to-ASCII algorithm
	strconvStr := strconv.Itoa(port)
	fmt.Printf("fmt.Sprintf:  %q\n", fmtStr)
	fmt.Printf("strconv.Itoa: %q\n", strconvStr)

	// Parsing numbers
	parsedInt, err := strconv.ParseInt("42", 10, 64)
	parsedFloat, _ := strconv.ParseFloat("3.14159", 64)
	fmt.Printf("ParseInt: %d (err: %v), ParseFloat: %.5f\n", parsedInt, err, parsedFloat)

	// Zero-allocation buffer appending with strconv.AppendInt
	buf := make([]byte, 0, 32)
	buf = append(buf, "Port: "...)
	buf = strconv.AppendInt(buf, int64(port), 10)
	fmt.Printf("strconv.AppendInt result: %s\n", string(buf))
	fmt.Println()

	// 5. Allocation Benchmark Comparison
	fmt.Println("--- 5. Empirical Allocation Benchmark ---")
	words := []string{"Go", "Language", "Mastery", "Production", "Backend", "Systems"}

	// Naive '+' in a loop
	allocsPlus := testing.AllocsPerRun(1000, func() {
		out := ""
		for _, w := range words {
			out += w + " "
		}
		_ = out
	})

	// strings.Builder without Grow
	allocsBuilderNoGrow := testing.AllocsPerRun(1000, func() {
		var b strings.Builder
		for _, w := range words {
			b.WriteString(w)
			b.WriteByte(' ')
		}
		_ = b.String()
	})

	// strings.Builder with Grow
	allocsBuilderGrow := testing.AllocsPerRun(1000, func() {
		var b strings.Builder
		b.Grow(64)
		for _, w := range words {
			b.WriteString(w)
			b.WriteByte(' ')
		}
		_ = b.String()
	})

	// strings.Join
	allocsJoin := testing.AllocsPerRun(1000, func() {
		_ = strings.Join(words, " ")
	})

	fmt.Printf("Naive '+' in loop:              %.1f allocs/op (O(N^2) quadratic churn)\n", allocsPlus)
	fmt.Printf("strings.Builder (default):      %.1f allocs/op\n", allocsBuilderNoGrow)
	fmt.Printf("strings.Builder (with Grow):    %.1f allocs/op (single preallocation!)\n", allocsBuilderGrow)
	fmt.Printf("strings.Join:                   %.1f allocs/op (single preallocation!)\n", allocsJoin)
}
