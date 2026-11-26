# Day 30 — Instructor Guide

Corresponding lesson: [Day 30](../../days/day-30/lesson.md).

Executable Go reference: [solutions_test.go](solutions_test.go). Run `go test ./instructor-guide/day-30` for contract and concurrency tests.

## Teaching Notes

- **Teaching objectives:** assess integrated implementation and explain guarantees; conduct a prioritized production review; distinguish production-oriented from production-ready.
- **Likely misconceptions:** successful compile means safe; in-memory idempotency is durable; passing tests prove untested requirements; observability endpoints equal operational readiness.
- **Demo:** ask learners to present one guarantee and one limitation, then trace a replay through the implementation and test.
- **Discussion:** what evidence and approvals are required before real data use? Which next change reduces the highest risk?

## Full Reference Solutions

### Exercise 1 — Build the service slice

The runnable reference is [the complete example](../../days/day-30/examples/main.go). It includes strict JSON fields, a body limit, identifier/code/value checks, a mutex-protected idempotency store, duplicate replay, an HTTP readiness route, structured logging without patient fields, and a contract exercise through `httptest`.

Important limitations to require learners to state:

- The store is in-memory, not durable, not shared across instances, and not transactionally committed.
- The request ID is a predictable counter used only for correlation; the example is not an authentication mechanism.
- There is no authentication or patient-level authorization.
- The `/readyz` route reports process reachability only; it checks no dependency.
- No production configuration, TLS listener, graceful server shutdown, metrics exporter, tracing SDK, retention, or audit trail is implemented.
- `go run` executes a demonstration; it does not replace tests. Learners should add `_test.go` coverage for store semantics, malformed/oversized input, duplicate key/payload conflict, and concurrent calls.

A representative test outline:

```go
func TestIdempotentCreate(t *testing.T) {
	store := &Store{byKey: make(map[string]Observation)}
	input := createRequest{PatientID: "patient-1", Code: "TEMP", Value: 37.2}
	first, duplicate, err := store.Create("key-1", input)
	if err != nil || duplicate {
		t.Fatalf("first create: duplicate=%t err=%v", duplicate, err)
	}
	second, duplicate, err := store.Create("key-1", input)
	if err != nil || !duplicate || second != first {
		t.Fatalf("replay: got (%+v, %t, %v), want original result", second, duplicate, err)
	}
	input.Value++
	if _, _, err := store.Create("key-1", input); err == nil {
		t.Fatal("expected conflicting payload error")
	}
}
```

### Exercise 2 — Production review

High-priority gaps include:

1. No authentication or authorization for the patient.
2. In-memory, non-durable/non-distributed persistence.
3. Idempotency key is not scoped to an authenticated principal and has no expiry.
4. No payload-size/connection read deadline policy beyond a 4 KiB body cap.
5. Key syntax is only length-checked; define accepted characters and entropy.
6. `/readyz` always succeeds and is not distinct from liveness.
7. Predictable request ID and no incoming ID validation/trace propagation.
8. No TLS configuration, secret management, or dependency lifecycle.
9. No metrics, tracing, audit controls, or log redaction policy beyond omission in this handler.
10. No graceful shutdown or persisted job recovery.
11. The sample rejects non-finite values, but teams must still decide whether the demonstration's generic numeric range is meaningful for each clinical measurement.
12. No database transaction, migration, database tests, or cross-service semantics.

Prioritize authorization and durable/idempotent storage before real patient use. Fix non-finite numeric validation and boundary tests next. Deployment concerns (TLS, shutdown, configuration, alerts) must be addressed before exposure. Priorities depend on threat model and intended environment; learners should justify them.

### Exercise 3 — Architecture decision

Default recommendation: keep the module inside the modular monolith until there is evidence of independently owned release cadence, scaling needs, isolation requirements, or a team boundary that outweighs network and operational costs. Record options and consequences in an ADR. If extraction is chosen, require durable idempotency, authenticated service-to-service communication, versioned contract, deadlines, telemetry propagation, and failure/reconciliation policy before production use.

**Quiz key:** [separate answer key](quiz-key.md).

## Review Notes

This final sample intentionally provides a useful but incomplete slice. Reviewers should still challenge domain-specific numeric ranges, the persistence guarantee, and every security/operational boundary before treating it as deployable.
