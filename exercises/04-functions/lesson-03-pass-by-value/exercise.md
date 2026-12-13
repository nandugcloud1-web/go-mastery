# Exercises: Module 4, Lesson 3 (Pass-by-Value & Memory Semantics)

These exercises test your understanding of pass-by-value semantics, memory copying, argument evaluation order, and functional state updates.

Work in [exercises/04-functions/lesson-03-pass-by-value/main.go](exercises/04-functions/lesson-03-pass-by-value/main.go).

---

## Exercise 1: Value Isolation Drill (Beginner)

### Objective
Demonstrate that function parameters cannot alter caller variables, and implement the idiomatic return-and-reassign pattern.

### Requirements
1. Implement `TryDeposit(balance, amount int)`:
   - Add `amount` to `balance`.
   - Print `fmt.Printf("Inside TryDeposit: balance = %d\n", balance)`.
   - Does not return anything.
2. In `main()`:
   - Set `currentBalance := 1000`.
   - Call `TryDeposit(currentBalance, 500)`.
   - Print `currentBalance` in `main()` to verify it is still `1000`.
3. Implement `Deposit(balance, amount int) int`:
   - Return `balance + amount`.
4. In `main()`:
   - Call `currentBalance = Deposit(currentBalance, 500)` and print the updated balance (`1500`).

---

## Exercise 2: Account State Transition Engine (Intermediate)

### Objective
Implement an explicit state transition machine where state updates must be returned and reassigned by value.

### Requirements
1. Define an enum using `iota`:
   ```go
   type AccountState int
   const (
       StateInactive AccountState = iota
       StateActive
       StateSuspended
       StateClosed
   )
   ```
2. Write `Transition(current AccountState, action string) (AccountState, bool)`:
   - `"ACTIVATE"`: valid only from `StateInactive` -> returns `StateActive, true`.
   - `"SUSPEND"`: valid only from `StateActive` -> returns `StateSuspended, true`.
   - `"REINSTATE"`: valid only from `StateSuspended` -> returns `StateActive, true`.
   - `"CLOSE"`: valid from `StateActive` or `StateSuspended` -> returns `StateClosed, true`.
   - Any invalid transition -> returns `current, false`.
3. In `main()`:
   - Start with `state := StateInactive`.
   - Transition with `"ACTIVATE"` (verify state becomes `StateActive`).
   - Transition with `"SUSPEND"` (verify state becomes `StateSuspended`).
   - Attempt invalid transition `"SUSPEND"` while already suspended (verify returns `false` and state remains `StateSuspended`).
   - Transition with `"CLOSE"` (verify state becomes `StateClosed`).

---

## Exercise 3: Argument Evaluation Order (Advanced)

### Objective
Verify that function arguments are strictly evaluated left-to-right prior to function entry.

### Requirements
1. Implement helper:
   ```go
   func traceArg(label string, value int) int {
       fmt.Printf("Eval: %s = %d\n", label, value)
       return value
   }
   ```
2. Implement `ExecuteOrder(first, second, third int) int` that returns `first + second + third`.
3. In `main()`:
   - Declare `base := 10`.
   - Invoke `ExecuteOrder(traceArg("Arg1", base+1), traceArg("Arg2", base+2), traceArg("Arg3", base+3))`.
   - Verify the printed evaluation order matches `Arg1`, `Arg2`, `Arg3`, followed by the returned sum (`36`).
