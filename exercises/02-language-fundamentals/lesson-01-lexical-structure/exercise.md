# Exercises: Module 2, Lesson 1 (Lexical Structure, Literals & Semicolons)

These exercises test your understanding of Go's 25 keywords, the capitalization visibility rule, integer literals, raw vs. interpreted strings, and the automatic semicolon insertion rules.

---

## Exercise 1: Multi-Format Literal Showcase

### Objective
Practice writing clean, readable numeric and string literals in [exercises/02-language-fundamentals/lesson-01-lexical-structure/main.go](C:/Users/HCR867/Documents/Learn/go-mastery/exercises/02-language-fundamentals/lesson-01-lexical-structure/main.go).

### Requirements
1. Declare an integer `maxRequests` representing **25 million** using underscore digit separators (`25_000_000`).
2. Declare a binary literal `networkMask` representing binary `11110000` (`0b1111_0000`).
3. Declare a raw string literal (using backticks `` ` ``) named `sqlQuery` containing a multi-line SQL statement with newlines, spaces, and double quotes without any `\` escape characters.
4. Declare a raw string literal named `windowsPath` containing `C:\Users\HCR867\go\bin` without double backslashes.
5. Print all four variables using `fmt.Printf` or `fmt.Println`.
6. Run your code:
   ```powershell
   go run .\exercises\02-language-fundamentals\lesson-01-lexical-structure\main.go
   ```

---

## Exercise 2: Visibility & Capitalization Audit

### Objective
Verify your understanding of Go's package export rules.

### Requirements
In your code or response:
1. Define an exported constant `DefaultTimeout` (value `30`).
2. Define an unexported constant `internalApiKey` (value `"alpha-secret"`).
3. Answer:
   - If another package `auth` imports this package, can it access `DefaultTimeout`? Can it access `internalApiKey`?
   - How does Go's capitalization rule compare to Java's `public`/`private` keywords and Python's `_underscore` convention?

---

## Exercise 3: Semicolon Insertion Prediction

Examine these two snippets. Based on the **4 automatic semicolon insertion rules**, predict which snippet compiles cleanly and which snippet fails:

#### Snippet A:
```go
package main

import "fmt"

func main() {
    names := []string{
        "Alice",
        "Bob",
        "Charlie",
    }
    fmt.Println(names)
}
```

#### Snippet B:
```go
package main

import "fmt"

func main() {
    names := []string{
        "Alice",
        "Bob",
        "Charlie"
    }
    fmt.Println(names)
}
```

*Hint:* Look closely at the trailing comma after `"Charlie"`. Which token ends the line before `}` in each snippet?
