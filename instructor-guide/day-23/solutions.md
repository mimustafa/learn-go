# Day 23 — Instructor Guide

Corresponding lesson: [Day 23](../../days/day-23/lesson.md).

Executable Go reference: [solutions_test.go](solutions_test.go). Run `go test ./instructor-guide/day-23`.

## Teaching Notes

- **Teaching objectives:** distinguish logs, metrics, traces, and health signals; use request context without treating IDs as identity; discuss cardinality and sensitive data.
- **Likely misconceptions:** a request ID is a trace; any field is a safe metric label; `/healthz` proves every dependency works; logging more data always helps.
- **Demo:** send a valid and invalid request ID through middleware and inspect the response/log; contrast a route template with a patient-ID metric label.
- **Discussion:** which health checks should be shallow? Which data belongs in logs, metrics, traces, or nowhere?

## Full Reference Solutions

### Exercise 1 — Validate or generate request ID

Use an allow-list such as ASCII letters, digits, `-`, and `_`; require length 1–64. The lesson example currently checks only empty/length, so replace that test with a loop:

```go
func validRequestID(id string) bool {
	if len(id) == 0 || len(id) > 64 {
		return false
	}
	for _, ch := range id {
		if !(ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' ||
			ch >= '0' && ch <= '9' || ch == '-' || ch == '_') {
			return false
		}
	}
	return true
}
```

In middleware, generate a fresh server-side identifier when `validRequestID` is false. Use `crypto/rand` and a defined encoding in production; the fixed ID in the runnable sample is intentionally only a demonstration. Echo only the chosen safe ID.

### Exercise 2 — Bounded metric labels

Use a route template such as `/observations/{id}` and a fixed status class such as `2xx`, `4xx`, or `5xx`. An example key is `(route="/observations/{id}", class="2xx")`. A patient identifier has effectively unbounded possible values and may be sensitive; every distinct label set creates another time series. Store high-cardinality IDs in access-controlled logs only when justified and redacted.

### Exercise 3 — Trace design

Root server span: `GET /observations`; child application span: `ObservationService.List`; outgoing client span: `GET practitioner-directory/...`. Propagate the trace context using an established format and instrument both HTTP client and server. Carry cancellation/deadline context. Missing pieces include trace SDK/exporter, sampling, semantic conventions, error/status recording, propagation, and retention. A log field alone is not a trace.

**Quiz key:** [separate answer key](quiz-key.md).

## Review Notes

The sample's incoming request ID validation is intentionally incomplete before Exercise 1; the fixed generated ID is not a secure random production identifier. The metrics endpoint is illustrative text, not a standardized exporter.
