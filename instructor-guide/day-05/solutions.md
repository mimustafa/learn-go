# Day 05 — Instructor guide

## Instructor teaching objectives
- Help learners state domain invariants before choosing fields, methods, constructors, or receiver types.
- Demonstrate defined domain types and value-copy behavior without overusing pointers.

## Complete coding solutions
`solutions/main.go` includes a defined observation ID, required-field validation, display behavior, and non-mutating label normalization. Run it with `go run ./instructor-guide/day-05/solutions`.

## Exercise review
Invalid blank labels or units should fail validation before display. A value-receiver normalizer can return a changed copy while preserving the original. A pointer receiver is appropriate for intentional in-place mutation; accept a reasoned alternative if its semantics are explicit.

## Common misconceptions to correct
- A struct assignment creates a shared object automatically.
- Every method needs a pointer receiver.
- A constructor protects invariants when fields remain exported and directly writable.
- A type alias creates a new, distinct domain type.

## Demonstration notes
Copy an observation, modify a scalar field through the copy, and compare the original. Show a nil pointer dereference is unsafe; do not imply all domain methods should accept nil.

## Discussion notes
Ask which fields should be writable from outside a package and how that choice affects invariant enforcement. The example timestamp is fixed for repeatability, not a clinical record.

Quiz answers are kept separately in [quiz-key.md](quiz-key.md).
