# Day 27 — Instructor Guide

Corresponding lesson: [Day 27](../../days/day-27/lesson.md).

Executable Go reference: [solutions_test.go](solutions_test.go). Run `go test ./instructor-guide/day-27` for timeout and limiter tests.

## Teaching Notes

- **Teaching objectives:** classify retryable versus permanent errors; model ambiguous outcomes; threat-model input, identity, transport, secrets, and dependencies.
- **Likely misconceptions:** TLS is authorization; local rate limits are global; `go mod verify` scans vulnerabilities; timeouts mean remote work stopped.
- **Demo:** run the timeout/limiter tests and inspect how a request deadline bounds waiting; use a whiteboard failure matrix for a POST.
- **Discussion:** which controls belong in application code versus deployment? How do we keep observability useful without exposing health data?

## Full Reference Solutions

### Exercise 1 — Timeout/retry policy

For an idempotent GET, use one overall context deadline, a small bounded attempt count, backoff with jitter, and retry only selected transient transport errors or statuses such as 502/503/504. Do not retry context cancellation or validation/auth failures. Stop when the deadline leaves insufficient budget.

For a side-effecting POST, do not blindly repeat after timeout. Send a stable idempotency key and require the server to atomically deduplicate that key with the side effect and return the prior outcome on replay. If the operation is not idempotent and no deduplication contract exists, surface an ambiguous outcome for reconciliation rather than pretending it failed.

### Exercise 2 — Threat review

An acceptable answer includes at least:

1. **Forged patient ID / IDOR:** authenticate and authorize access to the specific patient for every request.
2. **Malformed or oversized body:** bound request size, decode once, validate identifier/value shape and allowed ranges.
3. **Injection:** parameterize all SQL; do not concatenate user input into queries.
4. **Sensitive logging:** redact payloads and tokens; log stable request correlation IDs and safe outcome codes.
5. **Network interception:** use verified TLS; reject invalid certificates.
6. **Resource exhaustion:** request body limits, deadlines, concurrency/backpressure, and deployment-appropriate rate limits.
7. **Replay/duplicate write:** define idempotency semantics for retried submissions.
8. **Error leakage:** return generic public errors and retain safe internal diagnostics.

### Exercise 3 — Dependency review procedure

Record `go version`, run `go mod tidy` and inspect the diff, `go mod verify` to check cached/downloaded module content against recorded checksums, and `govulncheck ./...` for known vulnerabilities reachable through analyzed code. Review direct/transitive dependency provenance and maintenance, keep updates automated/reviewed, and rerun tests/race checks. `go mod verify` does not prove benign behavior or absence of vulnerabilities; `govulncheck` can miss unknown issues and does not replace patch policy. `govulncheck` may need to be installed separately in the course module's development environment.

**Quiz key:** [separate answer key](quiz-key.md).

## Review Notes

The code uses a demo token and an in-memory limiter, and constructs TLS settings without making an HTTPS request. The `len` guard means this simple comparison is suitable only for fixed-length tokens. Do not copy these pieces as a complete production security implementation.
