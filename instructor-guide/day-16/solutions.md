# Day 16 — Instructor guide

## Coding solutions
1. Begin with `tx, err := db.BeginTx(ctx, nil)`, then immediately `defer tx.Rollback()`. Loop over the observation batch and execute each parameterized insert with the same `tx`; return on any insert error so rollback runs. Call `Commit` only after all inserts succeed, and return its error. The unique ID constraint ensures duplicates abort the whole batch. A single insert does not require this transaction wrapper.
2. Choose conservative values based on the DB's allocated connection budget and expected service replicas (for example 5 open/2 idle for a single small local instance), then explain that each replica multiplies the maximum. Set connection lifetime/idle limits only from deployment needs; inspect `db.Stats()` and alert on sustained wait counts/durations. Never log the DSN.
3. Prefer a database constraint when the invariant is expressible (e.g. `CHECK (daily_total >= 0)`). For read-modify-write, use a conditional atomic update or lock the relevant row; under serializable isolation, catch and retry serialization failures with a bounded policy. Integration-test concurrent attempts and assert the invariant, not a particular scheduling order.

## Quiz key
1. It ensures every early return attempts cleanup; after a successful commit, rollback returns `ErrTxDone` and has no effect.
2. The database can run out of connection capacity, queue/deny other services, and increase context waits. Per-replica pools multiply across replicas.
3. No. Serializable transactions may abort due to detected conflicts and must handle serialization errors; commit can fail.

## Executable reference solution
Run `go run ./instructor-guide/day-16/solutions`. It implements a transaction-scoped `importBatch`, an adapter-shaped `Beginner`/`Tx` interface, and a fake transaction that proves commit on success and rollback after an injected mid-batch failure. It is an executable control-flow reference, not a PostgreSQL isolation test.

## Teaching objectives
- Tie a transaction to an explicit all-or-nothing business operation.
- Have learners count connection budgets across all service replicas.

## Common misconceptions
- Every single-row SQL statement does not need an explicit transaction wrapper.
- `defer Rollback` handles early exits but does not hide a `Commit` failure.
- A process mutex does not provide database isolation across replicas.

## Demonstration plan
Run the source once for success and once with a failure at the second insert. Trace which calls use the same transaction and when deferred rollback occurs.

## Discussion prompts
- Which isolation anomaly would violate the selected import invariant?
- How would five replicas, each with a 12-connection pool, affect DB capacity?

## Review notes
The runnable ledger models rollback by restoring slices under a mutex. It does not model isolation, process crashes, or database failures. Require actual PostgreSQL tests for repository transaction behavior.
