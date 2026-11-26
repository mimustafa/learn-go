# Day 13 — Instructor guide

## Coding solutions
1. Use `strings.TrimSpace` to reject empty codes and `len(code) > 64` to match the domain's byte-length rule. Return stable codes such as `code_required` and `code_too_long`; test ordinary, whitespace-only, and over-limit values. Be explicit whether limits count bytes or runes.
2. Parse into a nonnegative integer, default invalid/absent values according to the documented API policy (prefer rejecting malformed values rather than silently changing them), and return an empty slice when offset is at/after length. Slice only after bounds checks to avoid panic. Test zero, exact end, beyond end, malformed, and negative offsets.
3. Generate an ID per request with a collision-resistant/random mechanism or a properly synchronized monotonic generator; set `X-Request-ID` before calling next and include the same value in a structured log. Do not reuse a shared unsynchronized counter as an ID. Test propagation using a test logger or injected ID generator.

## Quiz key
1. Decode errors mean bytes do not match the wire representation; validation errors mean decoded values violate application rules.
2. A cap protects memory, CPU, response size, and database work regardless of client behavior.
3. Raw errors can disclose schema, query, host, or sensitive data. Log wrapped causes with access controls; send a stable generic error code/message.

## Executable reference solution
Run `go run ./instructor-guide/day-13/solutions`. It applies domain-length validation, emits a stable JSON error envelope, caps pagination, and propagates/logs a random request ID using `log/slog`.

## Teaching objectives
- Separate malformed representation from semantic validation.
- Make learners state a pagination and error-response contract before implementing it.

## Common misconceptions
- A status code alone is not a stable machine-readable error contract.
- `limit` is an untrusted resource request; a cap is part of server policy.
- Request IDs aid correlation but are not authentication credentials.

## Demonstration plan
Run the source for an invalid POST and a paged GET. Try blank, multibyte, and 65-byte codes, then inspect response IDs and status/error code.

## Discussion prompts
- What order should validation, authorization, and storage operations use?
- When does offset pagination become unstable, and what would cursor pagination change?

## Review notes
The runnable demo uses a request counter only to illustrate wrapper flow; shared mutable counter state would need synchronization in a real server. Validate query parameters independently from JSON body validation.
