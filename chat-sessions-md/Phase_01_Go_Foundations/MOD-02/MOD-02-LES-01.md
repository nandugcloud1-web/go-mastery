# Module 2, Lesson 1: Lexical Structure, Identifiers, Keywords, Literals, and Semicolons

---

### A. Lesson Identification
- **Module Number:** `02` (Variables, Constants and Primitive Data Types)
- **Lesson Number:** `MOD-02-LES-01`
- **Topic:** Lexical Elements: The 25 Keywords, Identifiers, Capitalization as Visibility, Numeric and String Literals, and the Semicolon Insertion Rule
- **Difficulty Level:** Foundational
- **Prerequisites:** Completion of Module 1
- **Learning Objectives:**
  1. Learn the 25 Go keywords and understand what language constructs Go deliberately omits.
  2. Master Go's **Capitalization Rule**: how casing replaces `public` and `private` access modifiers.
  3. Master integer literals (decimal, binary `0b`, octal `0o`, hex `0x`) and underscore digit separators (`1_000_000`).
  4. Distinguish between interpreted string literals (`"..."`) and raw string literals (backticks `` `...` ``).
  5. Understand the 4 formal rules of automatic semicolon insertion.

---

### B. Real-World Problem
When software engineering teams build large, multi-package applications, they face recurring challenges:
1. **Scope and Encapsulation:** How does a developer know whether a function or variable can be modified without breaking external packages?
   - In **Java**: Every declaration is littered with modifiers: `public static final int TIMEOUT = 30;`, `private void log()`. Omitting a modifier defaults to package-private, causing confusing accessibility bugs.
   - In **Python**: Privacy is only a gentleman's agreement: developers prefix variables with `_single_leading_underscore` or `__double_leading_underscore` (name mangling), but the runtime does not enforce boundaries.
2. **Literal Formatting:** Writing regex patterns, JSON strings, or SQL queries in Java or Python often requires escaping backslashes repeatedly (`"\\\\d+"` or `"C:\\\\Users\\\\..."`), making them difficult to read and error-prone to maintain.

Go solves both problems at the **lexical layer**:
- Visibility is governed entirely by whether the **first letter of an identifier is uppercase or lowercase**.
- Raw string literals (using backticks) eliminate escape gymnastics for SQL, regex, and file paths.

---

### C. Why the Concept Exists
1. **Simplicity in Visibility:** By tying exportability to capitalization, you never have to search for a `public` or `private` keyword. Looking at the first letter of `CalculateTax()` vs. `calculateTax()` immediately tells you whether it is accessible outside the package.
2. **Minimal Syntax Burden:** Go has only **25 keywords**—fewer than half of Java’s 50+ keywords.
3. **Clean Multiline Text:** Raw string literals allow embedding configuration, queries, and file paths exactly as they appear.

---

### D. Mental Model: The 25 Keywords & Capitalization

#### The 25 Keywords of Go:
| | | | | |
|---|---|---|---|---|
| `break` | `default` | `func` | `interface` | `select` |
| `case` | `defer` | `go` | `map` | `struct` |
| `chan` | `else` | `goto` | `package` | `switch` |
| `const` | `fallthrough` | `if` | `range` | `type` |
| `continue` | `for` | `import` | `return` | `var` |

*Notice what Go does NOT have:*
- No `class`, `extends`, `implements` (Go uses structs and composition).
- No `public`, `private`, `protected` (Go uses Capitalization).
- No `try`, `catch`, `finally`, `throw` (Go treats errors as regular values).
- No `while`, `do` (Go uses `for` for all loops).

#### The Capitalization Visibility Rule:
```text
┌───────────────────────────────────────────────────────────────┐
│                    Go Visibility Rule                         │
└───────────────────────────────────────────────────────────────┘
                               │
               ┌───────────────┴───────────────┐
               ▼                               ▼
       Starts with UPPERCASE            Starts with lowercase
       (A-Z)                            (a-z or _)
               │                               │
               ▼                               ▼
       EXPORTED (Public)               UNEXPORTED (Package-Private)
   Accessible by ANY package that      Accessible ONLY within
   imports this package.               the SAME package.
   Example: fmt.Println, os.Args       Example: internalKey, dbPool
```

---

### E. Syntax and Language Rules

#### 1. Identifiers
- Must begin with a letter (`A-Z`, `a-z`) or an underscore `_`.
- Followed by letters, digits, or underscores.
- Case-sensitive: `User`, `user`, and `USER` are distinct identifiers.

#### 2. Literals and Digit Separators
Go allows underscores `_` as digit separators to make large numbers immediately readable:
```go
maxTransactions := 50_000_000   // 50 million (decimal)
bitMask         := 0b1111_0000  // Binary literal (0b prefix)
fileMode        := 0o755        // Octal literal (0o prefix)
hexColor        := 0xFF_AA_00   // Hexadecimal literal (0x prefix)
```

#### 3. String Literals: Interpreted vs. Raw
- **Interpreted Strings (`"..."`):** Double quotes. Evaluates escape sequences (`\n`, `\t`, `\"`). Cannot span multiple lines.
  ```go
  message := "Hello,\tWorld!\n"
  ```
- **Raw Strings (`` `...` ``):** Backticks. Preserves newlines and spaces verbatim. Ignores all escape sequences (a backslash `\` is just a literal backslash character).
  ```go
  // Windows file path without escaping:
  path := `C:\Users\HCR867\Documents\Learn`

  // Multiline SQL query:
  query := `
  SELECT id, username, email 
  FROM users 
  WHERE active = true;`
  ```

#### 4. The Formal Semicolon Insertion Rule
You rarely write semicolons in Go because the lexer automatically inserts a `;` at the end of a line if the line's final token is:
1. An **identifier** (variable name, type name, package name).
2. A **literal** (number, string, rune).
3. One of the keywords: `break`, `continue`, `fallthrough`, or `return`.
4. One of the delimiters/operators: `++`, `--`, `)`, `]`, or `}`.

---

### F. Minimal Runnable Example

We have placed this demonstration in `lessons/02-language-fundamentals/lesson-01-lexical-structure/main.go`:

```go
package main

import (
	"fmt"
)

// AppName is EXPORTED (starts with capital 'A').
const AppName = "LexicalInspector"

// appVersion is UNEXPORTED (starts with lowercase 'a').
const appVersion = "2.1.0"

func main() {
	fmt.Println("==================================================")
	fmt.Println("  Go Mastery — Module 2, Lesson 1: Lexical Rules")
	fmt.Println("==================================================")

	// 1. Exported vs Unexported
	fmt.Printf("Exported:   %s\n", AppName)
	fmt.Printf("Unexported: %s\n", appVersion)

	// 2. Numeric Literals & Digit Separators
	million   := 1_000_000 // Decimal with digit separator
	binaryVal := 0b1010    // Binary literal
	hexVal    := 0xFF      // Hexadecimal literal
	octalVal  := 0o755     // Octal literal

	fmt.Printf("Decimal:    %d\n", million)
	fmt.Printf("Binary:     %d\n", binaryVal)
	fmt.Printf("Hex:        %d\n", hexVal)
	fmt.Printf("Octal:      %d\n", octalVal)

	// 3. String Literals
	interpreted := "Line 1\nLine 2\t(Tabbed)"
	raw := `Path: C:\Users\Go
Query: SELECT * FROM users
WHERE active = true;`

	fmt.Println("\n--- Interpreted String Literal ---")
	fmt.Println(interpreted)

	fmt.Println("\n--- Raw String Literal (Backticks) ---")
	fmt.Println(raw)
	fmt.Println("==================================================")
}
```

#### Run with:
```powershell
go run .\lessons\02-language-fundamentals\lesson-01-lexical-structure\main.go
```

#### Output:
```text
==================================================
  Go Mastery — Module 2, Lesson 1: Lexical Rules
==================================================
Exported:   LexicalInspector
Unexported: 2.1.0
Decimal:    1000000
Binary:     10
Hex:        255
Octal:      493

--- Interpreted String Literal ---
Line 1
Line 2	(Tabbed)

--- Raw String Literal (Backticks) ---
Path: C:\Users\Go
Query: SELECT * FROM users
WHERE active = true;
==================================================
```

---

### G. Internal Execution: How the Lexer Tokenizes Source Code
When the Go compiler processes a file:
1. **Scanning (Lexical Analysis):** The lexer scans UTF-8 characters and converts them into tokens: Keywords, Identifiers, Literals, Operators, and Delimiters.
2. **Whitespace Stripping:** Spaces and tabs separate tokens.
3. **Semicolon Insertion:** If a newline immediately follows an identifier, literal, `return`, `++`, `)`, or `}`, the lexer injects a `;` token before proceeding to the next line.
4. **Parsing:** The parser consumes the tokens (including the injected semicolons) to construct the AST.

---

### H. Practical Implementation: Multi-line SQL & Configuration

In production Go backend services, raw string literals are the standard way to write database schemas and queries:

```go
package main

import "fmt"

func GetSchema() string {
	// Raw string keeps multiline formatting clean without concatenation (+)
	return `
	CREATE TABLE accounts (
		id         SERIAL PRIMARY KEY,
		owner      VARCHAR(100) NOT NULL,
		balance    BIGINT NOT NULL DEFAULT 0,
		created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
	);`
}

func main() {
	fmt.Println(GetSchema())
}
```

---

### I. Incorrect vs. Correct Practice

#### ❌ Incorrect (Attempting Java/Python Access Modifiers):
```go
package config

// SYNTAX ERROR: "public" is undefined in Go!
public var DatabaseURL = "localhost:5432"

// SYNTAX ERROR: "private" is undefined in Go!
private var dbPassword = "secret"
```

####  Correct (Capitalization Rule):
```go
package config

// EXPORTED: Accessible by other packages as config.DatabaseURL
var DatabaseURL = "localhost:5432"

// UNEXPORTED: Private to package config.
var dbPassword = "secret"
```

---

### J. Java and Python Comparison

| Feature | Go | Java | Python |
|---|---|---|---|
| **Keywords** | 25 | 50+ | 35+ |
| **Visibility** | First character casing (`Exported` vs `unexported`) | Keywords (`public`, `private`, `protected`) | Naming convention (`_var`, `__var`) |
| **Semicolons** | Optional in syntax; inserted automatically by lexer | Mandatory `;` after every statement | Not used (newline terminates statements) |
| **Multiline Strings** | Raw backticks: `` `...` `` | Text blocks: `"""..."""` | Triple quotes: `"""..."""` or `'''...'''` |
| **Digit Separators** | `1_000_000` | `1_000_000` | `1_000_000` |

---

### K. Engineering Decisions
- **Export only what is strictly necessary:** Start everything with a lowercase letter (unexported). Only capitalize identifiers that form the intended public API of your package.
- **Use raw strings for regex and file paths:** Avoid escaping backslashes manually with `"C:\\Users\\..."`. Use `` `C:\Users\...` `` for cleaner code.
- **Always keep `{` on the same line:** Never split control flow headers and their opening braces across lines.

---

### L. Hands-On Exercises

Your exercise workspace has been created at:
- **Exercise Spec:** `exercises/02-language-fundamentals/lesson-01-lexical-structure/exercise.md`
- **Starter File:** `exercises/02-language-fundamentals/lesson-01-lexical-structure/main.go`

#### Exercise 1: Multi-Format Literal Showcase
In `exercises/02-language-fundamentals/lesson-01-lexical-structure/main.go`:
1. Declare an integer `maxRequests` representing **25 million** using underscore separators (`25_000_000`).
2. Declare a binary literal `networkMask` representing binary `11110000` (`0b1111_0000`).
3. Declare a raw string literal (backticks) named `sqlQuery` containing a multi-line SQL statement with newlines, spaces, and double quotes without any `\` escapes.
4. Declare a raw string literal named `windowsPath` containing `C:\Users\HCR867\go\bin` without double backslashes.
5. Print all four variables using `fmt.Printf` or `fmt.Println`.
6. Run: `go run .\exercises\02-language-fundamentals\lesson-01-lexical-structure\main.go`

#### Exercise 2: Visibility Audit
1. Define an exported constant `DefaultTimeout = 30`.
2. Define an unexported constant `internalApiKey = "alpha-secret"`.
3. In your response: If another package `auth` imports this package, which constant can `auth` read, and which one will fail compilation?

#### Exercise 3: Semicolon Insertion Prediction
Look closely at these two multiline slice declarations:

```go
// Snippet A:
names := []string{
    "Alice",
    "Bob",
    "Charlie", // <-- Note the trailing comma
}

// Snippet B:
names := []string{
    "Alice",
    "Bob",
    "Charlie"  // <-- No trailing comma!
}
```
Based on the **4 automatic semicolon insertion rules**, which snippet compiles and which snippet fails? Why does Go require a trailing comma before a closing `}` on a new line?

---

### M. Knowledge Verification
1. **Access Modifiers:** How does Go distinguish between public and private identifiers without keywords like `public` or `private`?
2. **String Types:** When would you use a raw string literal (`` `...` ``) instead of an interpreted string (`"..."`)?
3. **Digit Separators:** What is the purpose of writing `1_000_000` instead of `1000000`? Does the underscore affect the compiled binary or runtime value in any way?

---

### N. Summary
- **Key Takeaways:** Go has only 25 keywords. Casing dictates visibility: Uppercase = exported, lowercase = unexported. Semicolons are inserted automatically. Raw strings preserve formatting and backslashes verbatim.
- **Rule of Thumb:** Use raw string literals for SQL, regex, and Windows file paths; use digit separators for large numeric constants.
- **What Comes Next:** `MOD-02-LES-02`: Variable Declarations — `var`, short declaration (`:=`), scope, shadowing, lifetime, and zero values.

---

**Next step:** Implement the exercises in `exercises/02-language-fundamentals/lesson-01-lexical-structure/main.go`, test them with `go run`, and reply with your answers to the Knowledge Verification and prediction questions!