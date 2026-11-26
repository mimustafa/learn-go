# Day 18 — Instructor guide

## Coding solutions
1. Protect reads with the same mutex used by writes; `read` locks, copies the value, unlocks (or defers unlock), then returns the copy. A read lock is optional here; do not expose mutable internals.
2. `wg.Add(n)` before launching goroutines; each goroutine defers `Done`; wait, then assert expected value. Use `go test -race`. Keep assertions in the test goroutine unless the testing API explicitly supports concurrent use.
3. An unsynchronized increment is a read-modify-write of the same memory location. A race report identifies the conflicting access stacks. Add one mutex covering both increment and reads, or use `atomic.Int64` for a simple independent numeric counter. Re-run the exact test under race detection; do not “fix” the test by reducing concurrency.

## Quiz key
1. Two goroutines access the same memory concurrently, at least one writes, and there is no synchronization ordering the accesses.
2. No. It detects races only on executed paths and does not prove correctness or absence of deadlocks.
3. Otherwise `Wait` could see zero and return before the goroutine is accounted for, depending on timing.

## Executable reference solution
Run `go run ./instructor-guide/day-18/solutions`; validate it with `go test -race ./instructor-guide/day-18/solutions`. It demonstrates concurrent reads/writes protected by one mutex and waits before checking the exact invariant.

## Teaching objectives
- Read race reports as evidence of unsynchronized conflicting accesses.
- Compare synchronization with single-owner/immutable designs before adding locks.

## Common misconceptions
- A data-race-free program can still have deadlocks or incorrect ordering.
- The race detector only covers executed paths.
- A lock must protect reads as well as writes to the same mutable state.

## Demonstration plan
Run the source normally and under the race detector. Have learners remove one lock locally, observe the report, and restore safe behavior.

## Discussion prompts
- Which access belongs inside the critical section to preserve the invariant?
- Why can this process-local lock not protect data across CareLog replicas?

## Review notes
The example uses Go 1.22 integer range syntax (`for range n`), supported by Go 1.26 and the 1.27.3 target. An alternative for older language versions is `for i := 0; i < n; i++`. Mutex safety does not provide cross-process coordination.
