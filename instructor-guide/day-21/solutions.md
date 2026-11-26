# Day 21 — Instructor Guide

See the student brief in [Day 21](../../days/day-21/lesson.md). Suggested emphasis: ask learners to state the invariant before choosing a primitive.

Executable Go reference: [solutions_test.go](solutions_test.go). Run `go test ./instructor-guide/day-21` (including race-sensitive store and cancellation tests).

## Teaching Notes

- **Teaching objectives:** make learners articulate the protected invariant; distinguish joining work from canceling it; reason about lock ordering and channel ownership.
- **Likely misconceptions:** RWMutex is always faster; atomics protect adjacent fields; WaitGroup stops goroutines; the race detector proves correctness.
- **Demo:** run the example under `go run -race ./days/day-21/examples`, then return a mutable map from a store method and ask what the lock still protects.
- **Discussion:** when would one owner plus channels be clearer than a mutex? Which shared state needs an atomic transaction?

## Full Reference Solutions

### Exercise 1 — Protect a cache

Add a read method that copies the map value while holding the read lock; do not return mutable internal state:

```go
func (s *Store) Get(key string) (int, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.data[key]
	return value, ok
}
```

The supplied example already launches four concurrent writers and joins them. For concurrent readers, launch additional goroutines that call `Get` or `Snapshot` while writers run, and include each in the `WaitGroup`. Run with `GO111MODULE=off go run -race ./days/day-21/examples`; all accesses to the map must remain under the same lock. Return values are integers, so copying the value is sufficient.

### Exercise 2 — Lock-order deadlock

Interleaving: goroutine A holds `patientMu` and waits for `observationMu`; goroutine B holds `observationMu` and waits for `patientMu`. Neither can proceed. A consistent order such as `patientMu` before `observationMu` in every code path prevents this cycle. If the two values are always changed atomically, one mutex around their aggregate state may be simpler. Do not attempt to fix this by adding sleeps.

### Exercise 3 — Cancel a producer

```go
func produce(ctx context.Context, out chan<- int, done *sync.WaitGroup) {
	defer done.Done()
	for value := 0; ; value++ {
		select {
		case <-ctx.Done():
			return
		case out <- value:
		}
	}
}
```

Create `ctx, cancel := context.WithCancel(context.Background())`, start the producer after `done.Add(1)`, then call `cancel()` and `done.Wait()` when the consumer is finished. The select makes both sending and cancellation selectable. A wait group only waits; without cancellation or a drained channel, the send may remain blocked forever.

**Quiz key:** [separate answer key](quiz-key.md).

## Review Notes

The example's atomic count is independent of the protected map. The snapshot gives callers a detached map, so callers cannot mutate the store through an alias.
