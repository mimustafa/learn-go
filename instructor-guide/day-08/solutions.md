# Day 08 — Instructor guide

## Instructor teaching objectives
- Distinguish a source package, package clause, import path, and module path.
- Guide learners to propose cohesive boundaries and inward dependency direction without prematurely proliferating packages.

## Complete coding solutions
`solutions/main.go` is the executable companion demonstrating exported and unexported identifiers with standard-library imports. Run it with `go run ./instructor-guide/day-08/solutions`. The package/module diagrams and module-init exercise are design/tooling tasks rather than runtime behavior.

## Exercise review
Accept a diagram where CLI/application uses domain policy and an infrastructure adapter implements the behavior required by an inward-facing consumer. Export only names needed by another package. The `go mod init` exercise belongs in a separate scratch workspace, not at repository root.

## Common misconceptions to correct
- Directory name, package clause, and module import path are the same thing.
- Every helper should be exported.
- More packages automatically mean better architecture.
- Domain policy should import a concrete database driver.

## Demonstration notes
Inspect a standard-library import path in the source and identify its package clause. Show how an uppercase identifier differs in visibility from a lowercase helper. Do not initialize a module in the shared repository.

## Discussion notes
Ask learners to draw compile-time dependency arrows and identify the stable policy versus volatile details. Explain that this single-package demo is intentionally not the final application layout.

Quiz answers are kept separately in [quiz-key.md](quiz-key.md).
