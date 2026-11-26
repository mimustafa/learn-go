# Day 01 — Instructor guide

## Instructor teaching objectives
- Coach learners to find `main`, follow argument flow, and distinguish execution from build tooling.
- Establish input-boundary validation as a CLI responsibility, not a medical decision.

## Complete coding solutions
`solutions/main.go` is the complete, executable reference for the progressive CLI exercises: usage handling, optional unit, blank-label rejection, and output/error separation. Run it with `go run ./instructor-guide/day-01/solutions`.

## Exercise review
Expected observations: no arguments produce usage output; a valid label/value pair is accepted; an optional unit appears only when supplied; whitespace-only labels are rejected safely. Exercise 3 uses `gofmt`, `go vet`, and `go build`; remove the resulting binary after the demonstration. These tools supplement, but do not prove, correctness.

## Common misconceptions to correct
- `os.Args[0]` is the first user argument (it is the executable name).
- `go run` bypasses compilation (it builds before running).
- A non-empty string is a clinically valid observation.

## Demonstration notes
Run the student example with zero and two user arguments, then demonstrate the complete solution with optional units and blank labels. Use `go fmt` and `go vet` on the example package.

## Discussion notes
Ask where syntax/argument failures belong versus domain rules, and what the user-facing message should reveal. Avoid turning this first step into a parser-framework design.

Quiz answers are kept separately in [quiz-key.md](quiz-key.md).
