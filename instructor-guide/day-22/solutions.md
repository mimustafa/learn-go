# Day 22 — Instructor Guide

Corresponding lesson: [Day 22](../../days/day-22/lesson.md).

Executable Go reference: [solutions_test.go](solutions_test.go). Run `go test ./instructor-guide/day-22`.

## Teaching Notes

- **Teaching objectives:** connect bounded concurrency to backpressure; distinguish retry from idempotency; rehearse intake-stop, drain, timeout, and recovery semantics.
- **Likely misconceptions:** a queue makes work durable; retries are always safe; closing a channel is always a shutdown; WaitGroup cancels work.
- **Demo:** run the example and replay the completed job ID; discuss what would be lost if the process exited with queued work.
- **Discussion:** when should a full queue reject versus block? What storage/outbox contract is needed before promising durable delivery?

## Full Reference Solutions

### Exercise 1 — Two bounded workers

Use a buffered `jobs` channel with capacity four and start exactly two workers. Increment an `active` counter immediately before processing and decrement it with `defer`; protect the counter and `maxActive` with a mutex. Submit four jobs and close the channel only after submission is complete. Each worker ranges over the channel and calls `WaitGroup.Done` when it exits. `maxActive` must be at most two; it can be one if the example work completes before the other worker is scheduled. A semaphore or atomic max loop can also express the counter, but does not change the worker bound.

### Exercise 2 — Bounded, cancellable retry

```go
func retry(ctx context.Context, attempts int, operation func(context.Context) error) error {
	delay := 20 * time.Millisecond
	var err error
	for attempt := 0; attempt < attempts; attempt++ {
		if err = operation(ctx); err == nil {
			return nil
		}
		if errors.Is(err, ErrInvalidInput) {
			return err
		}
		if attempt+1 == attempts {
			break
		}
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
		if delay < 500*time.Millisecond {
			delay *= 2
		}
	}
	return err
}
```

Imports are `context`, `errors`, and `time`; declare `var ErrInvalidInput = errors.New("invalid input")`. In production, add jitter, classify retryable failures explicitly, and ensure the operation itself observes the same context. The bounded delay avoids an unbounded wait.

### Exercise 3 — Shutdown ordering

Stop accepting new submissions first. Then close the queue only after all senders have stopped, wait for workers to finish draining, and use a deadline for that wait. On deadline, cancel active work and report that remaining queued work is abandoned; a process-local queue cannot recover it after exit. A production durable queue should leave unacknowledged jobs available for redelivery. Never close a channel concurrently with senders unless synchronization guarantees no send can occur.

**Quiz key:** [separate answer key](quiz-key.md).

## Review Notes

The example's repeated calls run sequentially and its deduplication map is not synchronized or persistent. It teaches semantics, not a ready-made production queue.
