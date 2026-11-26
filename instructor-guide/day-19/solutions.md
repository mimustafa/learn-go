# Day 19 — Instructor guide

## Coding solutions
1. Create a jobs channel, two workers, and one result channel. The producer is the only sender of jobs and closes it after all IDs are sent. A `WaitGroup` tracks workers; one coordinator waits then closes results. The main goroutine drains results into a map and asserts each expected ID occurs exactly once. Propagate `ctx.Done()` in blocked sends and receives.
2. Use a cancelable context and make both worker receive and result send selects include `ctx.Done()`. Cancel, wait for workers, then close/drain the output in the coordinator. A test should assert completion through a `done` channel with a bounded test timeout; never rely on arbitrary sleep as proof of exit.
3. The coordinator that waits for all producers is the sole closer of output. Do not close until every send is impossible. A bounded channel limits queued output; consumers must drain it or cancellation must unblock blocked sends.

## Quiz key
1. The sender that knows no further sends will occur closes the channel; close signals end-of-stream, not cancellation of the sender.
2. No. A blocked send must be in a `select` with `ctx.Done()` (or have another unblocking plan).
3. Fan-out distributes work to multiple consumers; fan-in combines results from multiple producers.

## Executable reference solution
Run `go run ./instructor-guide/day-19/solutions`; validate with `go test -race ./instructor-guide/day-19/solutions`. It demonstrates fan-out, fan-in, sole channel ownership, context-aware blocking operations, joining workers, and cancellation.

## Teaching objectives
- Make ownership and closing conditions explicit for every channel.
- Require a termination path for each goroutine before code is accepted.

## Common misconceptions
- Closing a channel does not cancel its sender.
- A context does not automatically interrupt a blocked channel send/receive.
- A collector must drain results or the producer/workers may remain blocked.

## Demonstration plan
Run the source and identify sender, receiver, closer, and cancellation case per channel. Then start with an already-canceled context and observe clean return.

## Discussion prompts
- Who closes jobs; who closes results; what proves no sends remain?
- At what point would this in-memory design need a durable job queue?

## Review notes
Workers in the example accept the worker ID but do not use it; this is harmless but can be removed or included in results for tracing. The producer owns and closes `jobs`; a separate coordinator closes `results` only after workers exit.
