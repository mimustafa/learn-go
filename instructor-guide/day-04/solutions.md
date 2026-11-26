# Day 04 — Instructor guide

## Instructor teaching objectives
- Practice signatures that return both useful values and explicit errors.
- Make evaluation time and LIFO execution of `defer` observable.

## Complete coding solutions
`solutions/main.go` implements blank-input rejection, count/total/average with a defined empty result, an encounter-label closure, and two deferred calls. Run it with `go run ./instructor-guide/day-04/solutions`.

## Exercise review
The parser should reject whitespace-only input before numeric conversion. For empty aggregation, either document zero average or return an explicit absence/error; accept either contract if used consistently. The closure captures its encounter prefix. Deferred arguments are evaluated at registration, while calls execute in reverse registration order.

## Common misconceptions to correct
- Errors should be printed inside every helper instead of returned to the caller.
- A variadic parameter can appear anywhere.
- Deferred calls execute in source order or evaluate their arguments at return.
- Named return values are idiomatic by default.

## Demonstration notes
Run the parser against valid and blank inputs. Register two defers with distinguishable output; mutate a variable between registration and return to expose evaluation timing.

## Discussion notes
Ask which functions should have side effects and why a pure parser/summarizer is easier to test. Compare the trade-offs of empty-average contracts.

Quiz answers are kept separately in [quiz-key.md](quiz-key.md).
