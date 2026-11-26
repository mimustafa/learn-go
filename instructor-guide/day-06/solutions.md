# Day 06 — Instructor guide

## Instructor teaching objectives
- Contrast composition with inheritance and explain implicit interface satisfaction.
- Evaluate whether a narrow interface seam solves an actual substitution or testing need.

## Complete coding solutions
`solutions/main.go` implements the writer seam, an in-memory implementation, optional capability checks, and a type switch. Run it with `go run ./instructor-guide/day-06/solutions`.

## Exercise review
The in-memory writer satisfies `ObservationWriter` through its method set. Keep the interface limited to operations required by the consumer. Use comma-ok assertions and a default type-switch case; removing the interface is a valid choice if no consumer need for substitution exists.

## Common misconceptions to correct
- A type must explicitly declare `implements`.
- Embedding is subclassing or guarantees override dispatch.
- A one-result type assertion is safe for arbitrary interface values.
- Interfaces should be created for every concrete type, regardless of need.

## Demonstration notes
Pass the memory writer to the consumer function, then query its optional count capability. Pass a type without that capability and show the safe default path.

## Discussion notes
Ask which package should own the consumer's interface and what test would be harder without the seam. Distinguish composition (building values) from interfaces (describing required behavior).

Quiz answers are kept separately in [quiz-key.md](quiz-key.md).
