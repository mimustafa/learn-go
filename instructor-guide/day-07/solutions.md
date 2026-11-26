# Day 07 — Instructor guide

## Instructor teaching objectives
- Teach error values as explicit control flow and preserve causes across operation boundaries.
- Set a conservative boundary between ordinary errors and panic/recovery.

## Complete coding solutions
`solutions/main.go` includes sentinel and typed validation errors, wrapping, `errors.Is`/`errors.As`, boundary reporting, and a same-goroutine recovery demonstration. Run it with `go run ./instructor-guide/day-07/solutions`.

## Exercise review
The sentinel and typed error can both be inspected through the wrapped chain. The CLI should present concise actionable context while retaining the cause internally. A parent goroutine cannot recover a child goroutine's panic; after demonstrating that fact, remove the unrecovered panic.

## Common misconceptions to correct
- Error strings are stable identifiers.
- Panic is an ordinary way to reject user input.
- `recover` works outside a deferred function or across goroutines.
- Repeated logging at every layer improves diagnostics.

## Demonstration notes
Inspect both sentinel and typed causes with `errors.Is` and `errors.As`. Run the isolated panic demo, then discuss why production recovery must not silently hide defects.

## Discussion notes
Ask where to add operation context, who owns final reporting, and which details should not appear in health-data logs. Compare a recoverable parse error with a violated programmer invariant.

Quiz answers are kept separately in [quiz-key.md](quiz-key.md).
