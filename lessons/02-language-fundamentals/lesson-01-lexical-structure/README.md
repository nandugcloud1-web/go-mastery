# Module 2, Lesson 1: Lexical Structure, Identifiers, Keywords, Literals, and Semicolons

- **Identifier:** `MOD-02-LES-01`
- **Difficulty:** Foundational
- **Prerequisites:** Module 1 (`MOD-01-LES-01` through `MOD-01-LES-05` & `MOD-01-PROJ`)
- **Estimated Study Time:** 25-30 minutes

---

## 1. Real-World Engineering Problem

When reading code across large microservice architectures, engineers constantly need to answer three questions:
1. **Can external packages access this function or variable?** (Scope & Visibility)
2. **What does this literal represent?** (Readability of numbers, paths, SQL queries, regex)
3. **Where does a statement end?** (Parsing and execution ambiguity)

- In **Java**: Visibility requires verbose access modifiers on every member: `public static final int MAX_RETRIES = 5;`, `private void process()`. Forgetting a modifier defaults to package-private, causing confusing access errors. Multiline strings traditionally required ugly `+` concatenations or text blocks (`"""..."""`).
- In **Python**: Privacy is only a naming convention (single underscore `_private` or name mangling with double underscore `__private`). The language does not enforce visibility. Python uses whitespace indentation rather than braces, which can lead to indentation errors when copying snippets between editors.

Go solves these problems with **radical lexical simplicity**:
- Visibility is governed entirely by the **first letter's capitalization**.
- There are only **25 keywords** in the entire language.
- Semicolons are inserted automatically by a deterministic grammar rule.
- Raw string literals (backticks) preserve multiline formatting and backslashes without escape gymnastics.

---

## 2. The 25 Go Keywords

Go has fewer keywords than almost any modern language:

| | | | | |
|---|---|---|---|---|
| `break` | `default` | `func` | `interface` | `select` |
| `case` | `defer` | `go` | `map` | `struct` |
| `chan` | `else` | `goto` | `package` | `switch` |
| `const` | `fallthrough` | `if` | `range` | `type` |
| `continue` | `for` | `import` | `return` | `var` |

**Notice what is missing compared to Java and Python:**
- No `class`, `extends`, `implements` (Go uses composition and structural interfaces).
- No `public`, `private`, `protected` (Go uses capitalization).
- No `try`, `catch`, `finally`, `throw`, `throws` (Go treats errors as regular values).
- No `while`, `do` (Go uses `for` for all loops).
- No `lambda` (Go uses anonymous `func`).
- No `self`, `this`, `super` (Go uses explicit method receivers).

---

## 3. Identifiers & The Capitalization Visibility Rule

An identifier names a variable, constant, function, type, or package.
- It must start with a letter (`a-z`, `A-Z`) or an underscore `_`.
- It can be followed by letters, digits, and underscores.
- Go is strictly case-sensitive: `user`, `User`, and `USER` are three completely distinct identifiers.

### The Capitalization Rule (Exported vs. Unexported)
In Go, package visibility is determined by the **casing of the first character**:

1. **Exported (Public):**
   If an identifier starts with a **capital letter** (e.g., `ServeHTTP`, `Config`, `Version`, `Println`):
   - It is exported.
   - Any package that imports this package can access it.
2. **Unexported (Package-Private):**
   If an identifier starts with a **lowercase letter** or an underscore (e.g., `calculateTax`, `dbPool`, `_helper`):
   - It is unexported.
   - It can **only** be accessed from within the same package.

```go
package bank

var AccountBalance = 1000 // EXPORTED: Accessible by other packages as bank.AccountBalance
var secretKey = "XYZ"     // UNEXPORTED: Private to package bank. Inaccessible from outside!
```

---

## 4. The Formal Semicolon Insertion Rule

In Go, you almost never write semicolons `;` at the end of lines. The lexer inserts them automatically.

### The Rule (From the Official Go Language Specification):
A semicolon `;` is automatically inserted immediately after a line's final token if that token is:
1. An **identifier** (e.g., variable name, package name).
2. A **literal** (integer, float, string, rune).
3. One of the keywords: `break`, `continue`, `fallthrough`, or `return`.
4. One of the operators or delimiters: `++`, `--`, `)`, `]`, or `}`.

### Why this rule mandates K&R brace placement:
```go
// ❌ FAILS TO COMPILE:
func main() 
{
// Because the line ends with ')', Rule #4 triggers!
// The lexer inserts a semicolon: func main();
// The compiler sees: func main(); { ... } -> SYNTAX ERROR
```

```go
//  COMPILES CLEANLY:
func main() {
// Line ends with '{', which does NOT trigger semicolon insertion!
```

---

## 5. Literals in Go

A literal denotes a fixed value directly in source code.

### 1. Integer Literals & Digit Separators
Go supports decimal, binary (`0b`), octal (`0o`), and hexadecimal (`0x`). You can use underscores `_` as digit separators to make large numbers readable:
```go
salary := 1_000_000    // Decimal (1 million)
mask   := 0b1111_0000  // Binary
perms  := 0o755        // Octal (POSIX file permissions)
color  := 0xFF_AA_00   // Hexadecimal
```

### 2. String Literals: Interpreted vs. Raw
Go provides two distinct string literal syntaxes:

| Type | Delimiter | Behavior | Best Use Case |
|---|---|---|---|
| **Interpreted** | Double quotes: `"..."` | Evaluates escape sequences (`\n`, `\t`, `\"`, `\\`). Cannot span multiple lines directly. | Normal single-line text, log messages, JSON keys. |
| **Raw** | Backticks: `` `...` `` | Preserves newlines verbatim. Ignores all escape characters (e.g. `\n` is literally `\` and `n`). | Multiline text, SQL queries, regex patterns, Windows file paths (`C:\Users\...`). |

```go
// Windows file path with raw string (no need for double backslashes C:\\Users\\...):
filePath := `C:\Users\HCR867\Documents\Learn`

// Multiline SQL query:
query := `
SELECT id, name, balance 
FROM accounts 
WHERE balance > 0 
ORDER BY balance DESC;`
```
