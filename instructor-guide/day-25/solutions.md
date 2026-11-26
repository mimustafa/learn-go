# Day 25 — Instructor Guide

Corresponding lesson: [Day 25](../../days/day-25/lesson.md).

Executable Go reference: [solutions_test.go](solutions_test.go). Run `go test ./instructor-guide/day-25`; benchmark with `go test ./instructor-guide/day-25 -bench=BenchmarkProject1000 -benchmem`.

## Teaching Notes

- **Teaching objectives:** produce a representative baseline; explain slice aliasing/retention; interpret allocations and escapes without optimization folklore.
- **Likely misconceptions:** append always allocates; every escape is bad; one benchmark run is conclusive; pooling is a universal fix.
- **Demo:** run the benchmark with `-benchmem`; change capacity and compare; inspect escape diagnostics and discuss why the result alone does not set a target.
- **Discussion:** when does copying a subslice reduce total memory? Which service-level measures would justify a micro-optimization?

## Full Reference Solutions

### Exercise 1 — Projection benchmark

```go
type Observation struct {
	ID, Code string
	Value    float64
}
type Response struct {
	Code  string
	Value float64
}

var responseSink []Response

func project(input []Observation) []Response {
	output := make([]Response, 0, len(input))
	for _, item := range input {
		output = append(output, Response{Code: item.Code, Value: item.Value})
	}
	return output
}

func BenchmarkProject1000(b *testing.B) {
	input := make([]Observation, 1000)
	for i := range input {
		input[i] = Observation{ID: fmt.Sprint(i), Code: "TEMP", Value: float64(i)}
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		responseSink = project(input)
	}
}
```

Run `go test -bench=BenchmarkProject1000 -benchmem`. This reports one output allocation in ordinary circumstances, but compiler/runtime details can vary. The benchmark measures projection only; it does not include JSON encoding or network I/O.

### Exercise 2 — Avoid retaining the large backing array

```go
func firstTen(records []Record) []Record {
	if len(records) < 10 {
		return append([]Record(nil), records...)
	}
	result := make([]Record, 10)
	copy(result, records[:10])
	return result
}
```

The returned small slice no longer keeps the million-element backing array reachable. Copying allocates and copies up to ten values, so it is worse when the original array is short-lived or the result is consumed immediately. Use based on lifetimes and memory pressure.

### Exercise 3 — Escape analysis

```go
func makeValue() *Record {
	value := Record{Code: "TEMP"}
	return &value
}
```

The returned pointer must remain valid after `makeValue` returns, so the compiler arranges storage whose lifetime outlives the stack frame (typically heap). The compiler may apply optimizations, so inspect its output. Replacing it with a value return can avoid an escape in some contexts but may copy a large struct and alter API semantics; benchmark the actual caller.

**Quiz key:** [separate answer key](quiz-key.md).

## Review Notes

`runtime.MemStats.TotalAlloc` is cumulative for the process and includes unrelated activity, so it is illustrative only. Do not compare it as a controlled microbenchmark.
