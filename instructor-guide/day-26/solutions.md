# Day 26 — Instructor Guide

Corresponding lesson: [Day 26](../../days/day-26/lesson.md).

Executable Go reference: [solutions_test.go](solutions_test.go). Run `go test ./instructor-guide/day-26`; benchmark with `go test ./instructor-guide/day-26 -bench=BenchmarkProfiledWork -benchmem`.

## Teaching Notes

- **Teaching objectives:** select a profile type for a question, interpret call paths and heap views, and require controlled before/after evidence.
- **Likely misconceptions:** top profile function is automatically the cause; allocation-space means leak; a microbenchmark gain guarantees service latency improvement.
- **Demo:** run the executable profile test, inspect a local pprof profile from a representative benchmark, and explain `alloc_space` versus `inuse_space`.
- **Discussion:** what workload is representative? What controls are needed before enabling pprof on a service?

## Full Reference Solutions

### Exercise 1 — CPU profile

Add a benchmark or run the application under a deterministic representative load; capture with `go test -cpuprofile=cpu.prof -bench=BenchmarkHandler` or `go tool pprof http://127.0.0.1:6060/debug/pprof/profile?seconds=20` on an isolated local/admin listener. Inspect `top`, `list`, and call graphs. A valid answer names a dominant application-owned path and its proportion; “the first function shown” without a workload and call path is insufficient. Verify the proposed cost in a focused benchmark before changing it.

### Exercise 2 — Heap profile

`alloc_space` aggregates allocated bytes over the profile interval, including objects already collected; `inuse_space` describes currently live heap. A request that allocates many short-lived temporary buffers can have large allocation space but modest in-use space. A retained slice or global cache that keeps old request data reachable may increase in-use space across intervals. Repeat captures after comparable workloads/GC and inspect object ownership; one profile alone does not establish a leak.

### Exercise 3 — Optimization report

A complete solution is the measured exercise report, not a predetermined code change. Required workflow:

1. Save benchmark baseline (`go test -bench=... -benchmem`) and profile.
2. State the single bottleneck hypothesis.
3. Make one behavior-preserving code change.
4. Run unit/integration and race tests.
5. Repeat the same benchmark/profile environment and compare multiple runs.
6. Keep the change only if the result is repeatable and relevant; otherwise revert.

Example hypothesis: preallocate a response slice using a known input length, then compare allocations and ns/op. Do not prescribe a fixed percentage because hardware and Go versions vary.

**Quiz key:** [separate answer key](quiz-key.md).

## Review Notes

The runnable sample creates synthetic profiles in memory, not a claim about a service bottleneck. `pprof` tooling should be deployed with deliberate access control.
