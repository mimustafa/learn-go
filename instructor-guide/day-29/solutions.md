# Day 29 — Instructor Guide

Corresponding lesson: [Day 29](../../days/day-29/lesson.md).

Executable Go reference: [solutions_test.go](solutions_test.go). Run `go test ./instructor-guide/day-29` for idempotency and ambiguous-timeout tests.

## Teaching Notes

- **Teaching objectives:** reason about uncertain remote outcomes; propagate deadlines; specify a durable idempotency contract; choose REST/gRPC based on consumers.
- **Likely misconceptions:** timeout means no commit; retry with a new key is safe; gRPC eliminates distributed failure; using HTTP alone creates microservices.
- **Demo:** run the example and observe first-call timeout followed by replay; identify where the side effect committed.
- **Discussion:** how should the receiver handle same key/different payload? Which costs make extraction worth it?

## Full Reference Solutions

### Exercise 1 — Failure matrix

| Failure | Caller knowledge | Suggested behavior |
|---|---|---|
| Connection refused before request | Likely no server processed it, but maintain a bounded policy | Retry transiently within deadline; safe key still useful |
| Timeout before commit | Caller cannot prove whether execution started | Retry only with stable idempotency key |
| Timeout after commit | Side effect may exist despite error | Replay with the same key and return stored outcome |
| 4xx validation/auth | Request is invalid or unauthorized | Do not retry unchanged request; return stable client-facing error |
| 5xx | Server may have failed before or after commit | Retry only selected transient statuses, with stable key and bounded attempts |

Never infer “no effect” solely from a timeout. Include retry budget and overall deadline.

### Exercise 2 — Idempotency contract

One reasonable contract: scope the key by authenticated tenant and operation; bind it to a request hash; store key, hash, and result in the same transaction as the write; return the saved result for same-key/same-payload replay; reject same-key/different-payload with 409; retain records longer than the maximum client retry window and document cleanup. Authenticate and authorize before exposing an existing result. Test with two requests carrying the same key and assert one stored observation and equivalent result. The sample only uses a mutex-protected memory map and does not survive restart or compare payload hashes.

### Exercise 3 — REST or gRPC

For this small HTTP-facing CareLog boundary, REST/JSON is a defensible default because it is inspectable and interoperable with existing HTTP clients. gRPC becomes attractive with many internal typed clients, streaming needs, generated schema discipline, and compatible tooling. Revisit based on measured payload/latency constraints, consumer ecosystem, support for proxies, deployment, and team capability. Neither protocol removes timeout, auth, versioning, idempotency, or operational requirements.

**Quiz key:** [separate answer key](quiz-key.md).

## Review Notes

The first downstream attempt commits before sleeping and times out at the API's client. A replay with the same key returns the stored result. This illustrates ambiguity and deduplication but omits durable storage, payload binding, authorization, and a production retry policy.
