# Day 09 — Instructor guide

## Instructor teaching objectives
- Teach table-driven testing, named subtests, and the difference between continuing and fatal test failures.
- Show how a small fake verifies application behavior without standing up a database.

## Complete coding solutions
`solutions/main.go` and `solutions/main_test.go` are the complete, executable exercise implementation and tests. Run `go test ./instructor-guide/day-09/solutions` and `go run ./instructor-guide/day-09/solutions`.

## Exercise review
The table includes whitespace-only label and negative-value failures. A fake writer stores calls and accepts an injected error; assert wrapped propagation with `errors.Is`. Successful recording must save exactly one matching observation. A real database test is an integration test and requires a controlled database environment.

## Common misconceptions to correct
- A test should mirror implementation branches instead of asserting observable behavior.
- Any non-nil error is sufficient when callers distinguish error categories.
- A unit test needs the live external service.
- A fake should reproduce the entire production database interface.

## Demonstration notes
Run the test suite, temporarily break a validation rule, and show the named test failure. Restore behavior and rerun. Point out that the fake both records calls and injects failure.

## Discussion notes
Ask which database semantics a fake cannot validate (schema, transaction behavior, driver integration) and where those integration tests belong.

Quiz answers are kept separately in [quiz-key.md](quiz-key.md).
