# Day 20 — Instructor guide

## Coding solutions
1. Increment an `atomic.Int64` immediately after a worker accepts a job and decrement with `defer`; update a max using a compare-and-swap loop or guard counters with a mutex. Assert the observed maximum is `<= workerCount` and is greater than zero for a nonempty workload. Avoid timing-only assertions.
2. For stop-on-first-error, use a cancelable context and a buffered/single-consumer error channel; first failure records the cause and cancels, all send/receive paths observe cancellation, and the coordinator still waits for workers. For collect-all, return one indexed outcome per input. State the contract, preserve item identity, and test that successful and failed inputs are represented as promised.
3. Make queue size an explicit positive configuration value and create `make(chan Job, capacity)`. When full, a producer blocks until capacity opens, providing backpressure; with cancellation it returns instead. A zero-capacity queue is valid rendezvous behavior if intentionally supported. Test producer cancellation while blocked.

## Quiz key
1. A full bounded queue blocks the producer until a worker frees capacity, slowing upstream generation instead of accumulating unlimited work.
2. No. Workers finish in nondeterministic order. Tag results with an index and reorder at collection if order is part of the contract.
3. Workers may each occupy a DB connection; too many can cause pool waits or overload the database. Budget concurrency across all service replicas and workloads.

## Executable reference solution
Run `go run ./instructor-guide/day-20/solutions`; validate with `go test -race ./instructor-guide/day-20/solutions`. It provides a bounded job queue, fixed worker count, indexed result fan-in, an atomic active-worker maximum, per-item errors, and collect-all semantics.

## Teaching objectives
- Require an explicit max for active and queued work plus an overload/error policy.
- Relate worker count to database and downstream dependency capacity.

## Common misconceptions
- A buffered channel bounds queued items, not the producer's entire input slice or returned outcomes.
- Worker pools do not preserve result order unless the collector restores it.
- Collect-all is a policy choice; partial failures must not disappear silently.

## Demonstration plan
Run the source with a failing observation value. Inspect indexed outcomes and bounded channels. Change worker and queue sizes and discuss how backpressure manifests.

## Discussion prompts
- Should this operation stop on first failure, collect all, or retry per item?
- What persistence and idempotency guarantees are missing if the process exits mid-batch?

## Review notes
The example tags results with their input indexes and restores input order after workers finish. In a real CareLog import, use observation IDs as well as indexes so failed or reordered outcomes map back to source records. Both job and result channels have fixed capacity; the consumer drains results as workers finish.
