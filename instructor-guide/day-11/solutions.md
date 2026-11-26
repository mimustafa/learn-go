# Day 11 — Instructor guide

Use after the student lesson; budget answers/review within its 55 minutes. Keep this key separate from student materials.

## Coding solutions
1. Add `Source string `json:"source,omitempty"``. `encoding/json` ignores an absent field while decoding and leaves `Source` at its zero value, so legacy files remain readable. Test both a JSON object with `source` and one without; assert the latter yields `""`.
2. Return `nil, nil` for `errors.Is(err, os.ErrNotExist)` only if the product explicitly defines first run as empty. Return a wrapped decode error for malformed bytes, preserving the cause (`fmt.Errorf("decode observations: %w", err)`). Tests should assert missing-file behavior separately from invalid JSON and should not rely on exact platform-specific error strings.
3. Use `os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+"-*")`; encode/write, `Sync` if the durability policy requires it, check `Close`, then `os.Rename`. Defer removal until rename succeeds. Check every error; do not delete the original before the replacement is ready. Directory sync and platform-specific rename semantics may be needed for stronger durability.

## Quiz key
1. `omitempty` omits a zero-valued field while encoding; it does not change Go visibility. Only an unexported field is inaccessible to `encoding/json`.
2. Empty-on-corruption hides a failure and can overwrite recoverable user data. Preserve and report the decoding error.
3. A same-directory rename is generally atomic on a single filesystem and avoids exposing a partially written destination; it is not a transaction or multi-writer lock.

## Executable reference solution
Run `go run ./instructor-guide/day-11/solutions`. It implements a JSON store, missing-file policy, legacy optional-field decoding, temporary-file save/rename, and executable assertions for round trip and malformed data. It uses a project-local temporary directory and removes it on exit.

## Suggested acceptance tests
Round trip preserves observation fields; absent optional field decodes to zero; missing file follows documented policy; malformed file returns a useful error; write/rename failure does not report success. Use `t.TempDir()` and inject paths rather than changing the process working directory.

## Teaching objectives
- Have learners identify the first-run and corruption policies before they write file code.
- Ask them to trace errors from file operation through the store interface to the caller.

## Common misconceptions
- Same-directory rename is usually atomic, but it does not coordinate writers or guarantee every crash-durability property.
- An absent optional JSON property is not the same as an invalid file.

## Demonstration plan
Run the reference source, remove the file before a load, then replace it with malformed JSON. Compare those outcomes and inspect a saved file's mode and contents.

## Discussion prompts
- Is JSON a suitable source of truth once CareLog runs in two processes?
- What should support staff do when an existing store file is corrupt?
