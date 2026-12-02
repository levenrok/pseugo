# DECISIONS.md
 
Design decisions for the 9618 pseudocode interpreter.
Source of truth for the language: Cambridge 9618 Pseudocode Guide (2027-2029). "§" means a section of that guide.

## Index
 
| ID | Title | Status | Tag |
|----|-------|--------|-----|
| D-001 | Implementation language | open | internal |
 
---
 
## Entry template
 
```
## D-0xx: <short title>
- Status: open | accepted | superseded by D-0xx
- Date:
- Guide reference: §x.y or "none"
- Question:
- Options:
  - A)
  - B)
- Decision:
- Why:
- Consequences: (lexer? parser? checker? interpreter?)
- Tests: (file names)
```
 
---
 
## D-001: Implementation language
- Status: accepted
- Date: 2026-12-02
- Question: which language is the interpreter written in?
- Options:
    - C/C++: Direct access to low-level hardware features and total control over memory layout
    - Rust: Enums plus pattern matching are ideal for ASTs (`enum Stmt { If{..}, While{..}, ... }`)
    - Go: The fastest to get running, and simple structs and interfaces are good enough for an AST
- Decision: Go
- Why: 
    - Faster development times with the language being less verbose and having an easier syntax
    - Easier memory management with `GOGC`, compared to the manual route with C/C++ or fighting the borrow checker with Rust