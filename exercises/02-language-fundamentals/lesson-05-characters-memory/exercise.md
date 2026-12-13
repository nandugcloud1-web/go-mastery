# Exercises: Module 2, Lesson 5 (Characters, UTF-8 & Memory Primitives)

These exercises test your understanding of `byte` (uint8), `rune` (int32), UTF-8 encoding behavior, and the distinction between byte counts and character counts in strings.

---

## Exercise 1: Character Literals & Sizing

### Objective
Practice declaring character literals using single quotes and inspecting their memory footprint in [exercises/02-language-fundamentals/lesson-05-characters-memory/main.go](C:/Users/HCR867/Documents/Learn/go-mastery/exercises/02-language-fundamentals/lesson-05-characters-memory/main.go).

### Requirements
1. Declare an ASCII character `var initial byte = 'Z'` using single quotes.
2. Declare an international Unicode character `var symbol rune = '🎯'` (target emoji) or `'日'` (sun/day) using single quotes.
3. For both variables, print:
   - The numeric integer value (`%d`).
   - The formatted character representation (`%c`).
   - The memory size in bytes using `unsafe.Sizeof(...)`.

---

## Exercise 2: The String Byte Count vs. Character Count Demonstration

### Objective
Directly observe the difference between `len()` (bytes) and `utf8.RuneCountInString()` (Unicode characters).

### Requirements
1. Declare a string:
   ```go
   var message = "Go 🚀 语言"
   ```
2. Print `len(message)` (total byte length).
3. Print `utf8.RuneCountInString(message)` (total Unicode character count).
4. In your response or comments, explain:
   - How many bytes does the space take?
   - How many bytes does `'🚀'` take?
   - How many bytes do `'语'` and `'言'` take?
   - Why does `len()` report a significantly higher number than `RuneCountInString()`?

---

## Exercise 3: Quotes and Type Rules (Code Reading)

Examine the following two declarations. Which one fails to compile, and why?

```go
1: var ch1 byte = 'A'
2: var ch2 byte = "A"
```
- Line 1: Compiles or Error?
- Line 2: Compiles or Error?
- What is the difference in Go between `'A'` and `"A"`?
