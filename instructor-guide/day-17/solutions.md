# Day 17 — Instructor guide

## Coding solutions
1. Put trusted identity in request context only after an authentication layer validates credentials. Pass both principal and patient identifiers to the application policy; ensure the patient check occurs before listing or mutating observations. Test allowed and denied principals, choosing 404 or 403 consistently with the anti-enumeration policy.
2. A complete answer chooses a maintained Argon2id/bcrypt implementation, pins/updates it responsibly, sets work factors using current library guidance and deployment benchmarks, stores the encoded verifier plus parameters/salt (as the library prescribes), and plans rehash after successful login when parameters change. It explicitly rejects custom cryptographic code and avoids committing secrets.
3. Matrix: anonymous → 401; authenticated owner → allowed; other authenticated principal → denied; expired credential → authentication denied; revoked credential → denied. Add malformed credential and unknown resource cases; assert response does not reveal sensitive ownership information.

## Quiz key
1. Authentication establishes an identity; authorization decides whether that identity may perform an operation on a resource.
2. Fast hashes permit attackers to test enormous password guesses cheaply. Password hashing should be intentionally costly, salted, and maintained by a vetted adaptive KDF.
3. No. Signature validity authenticates token integrity/claims; application policy must still authorize the principal for the requested resource.

## Executable reference solution
Run `go run ./instructor-guide/day-17/solutions`. It demonstrates an authorization matrix after a deliberately fake principal is supplied and uses `crypto/rand` only to show safe opaque-token entropy. It does not implement passwords, token validation, or production authentication.

## Teaching objectives
- Separate identity verification from patient-level authorization.
- Ensure learners can reject a custom password hash and name a vetted implementation/provider.

## Common misconceptions
- The demo's caller-controlled header is forgeable and is never authentication.
- A signed, unexpired token does not itself authorize every patient resource.
- The reference project's bcrypt/JWT use is educational, single-account sample code, not production-ready identity management.

## Demonstration plan
Run the source with anonymous, owner, and other-principal cases. Discuss where real identity would be verified and passed through context; do not generate or log real credentials.

## Discussion prompts
- How will tokens be revoked or signing keys rotated?
- How can error behavior avoid account/resource enumeration while remaining observable?

## Review notes
The example's caller-controlled header is intentionally forgeable. Its only purpose is to make ownership checks visible under `httptest`; never deploy it as authentication. The reference project illustrates bcrypt and a signed JWT library but is a single-account learning sample; recommend a vetted identity provider and independent security review before any real credentials or personal data are exposed.
