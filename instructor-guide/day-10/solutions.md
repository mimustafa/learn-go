# Day 10 — Instructor guide

## Instructor teaching objectives
- Explain type parameters and constraints as compile-time contracts.
- Build judgment about when generic reuse clarifies code and when concrete domain behavior is better.

## Complete coding solutions
`solutions/main.go` implements integer, named-integer, and floating-point sums, a generic comparable set with membership, and a concrete observation formatter. Run it with `go run ./instructor-guide/day-10/solutions`.

## Exercise review
The `~float64` term accepts floating-point inputs and named types with that underlying type. A set's map key requires comparability. Keep observation formatting concrete when label/unit semantics matter; accept a generic formatter only with a real second use case and a clear constraint.

## Common misconceptions to correct
- Constraints validate runtime values or medical ranges.
- Any similar storage type is semantically interchangeable.
- Generic code is automatically faster or simpler.
- Floating-point addition is exact.

## Demonstration notes
Run sums on built-in and defined numeric types. Attempt to add a struct to the numeric constraint and read the compiler diagnostic. Demonstrate set membership and contrast with concrete observation formatting.

## Discussion notes
Ask learners to name an actual second caller before introducing a generic abstraction. Discuss call-site clarity, duplication, and measurement rather than presumed performance.

Quiz answers are kept separately in [quiz-key.md](quiz-key.md).
