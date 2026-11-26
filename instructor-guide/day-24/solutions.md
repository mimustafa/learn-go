# Day 24 — Instructor Guide

Corresponding lesson: [Day 24](../../days/day-24/lesson.md).

Executable Go reference: [solutions_test.go](solutions_test.go). Run `go test ./instructor-guide/day-24`; fuzz with `go test ./instructor-guide/day-24 -fuzz=FuzzValidCode -fuzztime=10s`.

## Teaching Notes

- **Teaching objectives:** choose test seams, build a real HTTP contract test, coordinate concurrency without sleeps, and state a fuzzed property.
- **Likely misconceptions:** clean race test proves no race exists; fuzzing is random test coverage; mocks make all tests reliable; coverage equals quality.
- **Demo:** run the package tests with `-race`, then fuzz the validator and inspect any minimized corpus entry.
- **Discussion:** what does an in-memory integration test not prove about PostgreSQL? Which boundary should own each assertion?

## Full Reference Solutions

### Exercise 1 — HTTP contract test

```go
func TestCreateObservationHTTP(t *testing.T) {
	store := &Store{data: make(map[string]string)}
	server := httptest.NewServer(handler(store))
	defer server.Close()

	resp, err := http.Post(server.URL+"/observations/obs-1?code=TEMP", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusCreated)
	}

	resp, err = http.Post(server.URL+"/missing", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusNotFound)
	}
}
```

The teaching handler currently reads a query parameter and does not decode JSON. For the malformed-JSON case, first implement a JSON request contract and return 400 on `json.Decoder.Decode` failure; then post `{` and assert `StatusBadRequest`. A contract test should test the intended API, not merely preserve an intentionally simplified sample.

### Exercise 2 — Concurrent inserts

The sample already has the core pattern: a `WaitGroup`, unique keys, a mutex around map writes, and a count after `Wait`. Convert it into a test by moving the 100 inserts into `TestConcurrentCreates`, asserting `store.count() == 100`, and running `go test -race`. The test must not read `data` directly without its lock.

### Exercise 3 — Fuzz validator

```go
func FuzzValidCode(f *testing.F) {
	f.Add("TEMP")
	f.Add("")
	f.Add("A-1")
	f.Fuzz(func(t *testing.T, code string) {
		accepted := validCode(code)
		if accepted && (len(code) < 1 || len(code) > 12) {
			t.Fatalf("accepted invalid length %q", code)
		}
		for _, r := range code {
			if accepted && !(r >= 'A' && r <= 'Z' || r >= '0' && r <= '9') {
				t.Fatalf("accepted invalid character %q", code)
			}
		}
	})
}
```

One matching validator:

```go
func validCode(code string) bool {
	if len(code) < 1 || len(code) > 12 {
		return false
	}
	for _, r := range code {
		if !(r >= 'A' && r <= 'Z' || r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}
```

Place both functions in a `_test.go` test file as appropriate. The property is intentionally about accepted values; the fuzz target should not assume arbitrary Unicode byte length equals rune count.

**Quiz key:** [separate answer key](quiz-key.md).

## Review Notes

`httptest` is standard library. The sample intentionally demonstrates concurrency and a real HTTP round trip but omits JSON validation; learners should evolve the contract rather than mistake the sketch for a complete API.
