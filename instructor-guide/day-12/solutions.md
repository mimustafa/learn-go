# Day 12 — Instructor guide

## Coding solutions
1. Route with `mux.HandleFunc("GET /patients/{id}", ...)`; parse `r.PathValue("id")` (and reject invalid identifiers), then ask the application service for the patient. Map not-found to 404. Test both found and absent cases through `mux.ServeHTTP`.
2. Define request and response structs explicitly, e.g. request `{Note string}` and response `{ID int, Note string}`. Keep an internal field such as `OwnerID` off the response DTO. Marshal or encode the response and assert the JSON does not contain the field/value.
3. Decode before calling the service or mutating storage. On decode error write 400 and return; test that the stub service's create-call count remains zero.

## Quiz key
1. DTOs own the external wire shape; domain types own business meaning and invariants.
2. `httptest` exercises the real handler/mux synchronously, avoids port allocation and timing, and permits direct assertions on status, headers, and body.
3. Before the first body write (and before `WriteHeader`, unless set through a helper whose behavior is understood); otherwise the response may default to `text/plain`.

## Executable reference solution
Run `go run ./instructor-guide/day-12/solutions`. It implements method-aware collection/detail routes, distinct request/response DTOs, not-found behavior, bounded body reads, and an executable malformed-body/no-mutation check.

## Teaching objectives
- Keep the distinction between transport DTO, domain type, and service operation explicit.
- Evaluate handlers through `httptest` rather than networking setup.

## Common misconceptions
- A successful JSON decode alone does not mean the business request is valid.
- An internal field is hidden from the wire only when the response shape deliberately excludes it or its tag says `json:"-"`.
- Sequential in-memory handler state is not safe for a real concurrent server.

## Demonstration plan
Run the source; change the request to malformed JSON, then request an absent patient. Inspect the content type and serialized response to show the internal field is absent.

## Discussion prompts
- Which layer should own not-found mapping and why?
- How should the API evolve without forcing internal model changes on clients?

## Review notes
The example's state is intentionally single-request-sequence in one goroutine; it is not safe for a production concurrent server. It also simplifies request validation and error handling, which is the subject of Day 13. Avoid treating ignored encoder errors as an application pattern.
