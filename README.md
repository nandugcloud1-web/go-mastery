# Go Language Mastery — Personal Learning Workspace

Welcome to your dedicated, first-principles Go mastery repository. This repository tracks your progression from foundational concepts to production-grade distributed systems, runtime internals, and software architecture.

---

## Environment & Toolchain

- **Go Version:** `go1.27.2 windows/amd64`
- **Host OS:** Windows (`amd64`)
- **Module Name:** `go-mastery`
- **Compiler / Runtime:** Native 64-bit Go Toolchain
- **CGO:** Disabled (`CGO_ENABLED=0`) for pure, statically linked Go binaries

---

## Core Teaching & Exercise Contract

1. **Zero Prior Go Knowledge Assumed:** You are experienced in Python and Java, but completely new to Go.
2. **Strict Prerequisites:** Never assign exercises that require syntax, language keywords, or standard library features that have not yet been taught in the current or prior lessons. Every single feature needed for an exercise must be introduced, explained, and demonstrated in that lesson first.
3. **Appropriate Exercise Scope:** For conceptual, architectural, or environment lessons (e.g. toolchain, compilation, GOROOT/GOPATH), exercises are hands-on inspection drills, command executions, and guided code edits, NOT expecting unlearned Go code from scratch.
4. **Teach First, Then Practice:** Syntax and mechanics are broken down line by line before any coding task.

---

## Repository Structure

```text
go-mastery/
├── GO_COURSE.md          # Master course specification & instructor guidelines
├── README.md             # Repository overview & learning workflow
├── CURRICULUM.md         # Full 9-phase syllabus with stable lesson identifiers
├── PROGRESS.md           # Live progress tracker & mastery matrix
├── SPEC_COVERAGE.md      # Mapping of official Go Language Specification to lessons
├── LEARNING_LOG.md       # Discoveries, benchmark notes & runtime experiments
├── REVISION_NOTES.md     # Concise revision summaries of mastered topics
├── go.mod                # Root module definition
├── lessons/              # Lesson walkthroughs, runnable theory & diagrams
│   └── 01-environment/
├── exercises/            # Hands-on challenge tasks (solved independently by you)
├── experiments/          # Compiler, GC, scheduler & benchmark experiments
├── projects/             # Milestones & progressive domain projects
├── benchmarks/           # Performance comparisons & micro-benchmarks
└── capstone/             # Final production-grade distributed job platform
```

---

## Interactive Workflow Commands

You can steer our sessions at any time using standard commands:

| Command | Action |
|---|---|
| `NEXT` | Advance to the next lesson once the current topic is mastered |
| `SKIP_NEXT` | Skip current lesson exercises & quiz; creates exercise starter files in background, marks status `Skipped` (`0/n`), and advances |
| `REVISIT_EXERCISE` | Target earliest `Skipped` lesson one-by-one: presents exercises, verifies code, runs quiz, and updates to `Mastered` |
| `REVISIT_EXERCISE_ALL` | Batch verify all pending `Skipped` lessons: reviews all exercise files, conducts quizzes, and marks all `Mastered` |
| `RESUME` | Read progress and resume the unfinished topic |
| `EXPLAIN DEEPER` | Step into a first-principles breakdown of the current concept |
| `WHY` | Explain the engineering motivation and practical need |
| `INTERNALS` | Dive into compiler, runtime, stack/heap, and scheduler mechanics |
| `VISUALIZE` | Generate execution timelines, memory layouts, or ASCII/Mermaid diagrams |
| `JAVA COMPARISON` | Deep dive into semantic differences between Go and Java |
| `PYTHON COMPARISON` | Deep dive into semantic differences between Go and Python |
| `SHOW REAL USE CASE`| Demonstrate a production scenario |
| `EDGE CASES` | Explore zero values, boundary failures, and runtime panics |
| `EXPERIMENT` | Design a controlled test or benchmark |
| `EXERCISE` | Request another exercise without revealing the solution |
| `HINT` | Get an incremental hint on an exercise |
| `SOLUTION` | Reveal and discuss the complete solution |
| `REVIEW MY CODE` | Get a rigorous, senior-engineer code review on your implementation |
| `DEBUG` | Diagnose compiler errors, race conditions, or logic issues interactively |
| `QUIZ` | Test understanding with conceptual and code-reading questions |
| `PROGRESS` | Inspect current topic, pending items, and mastery status |
