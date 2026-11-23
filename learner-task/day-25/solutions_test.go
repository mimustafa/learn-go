package day25

import (
	"fmt"
	"testing"
)

type record struct {
	ID, Code string
	Value    float64
}

type response struct {
	Code  string
	Value float64
}

func project(input []record) []response {
	// Preallocate for the known output size to avoid repeated slice growth.
	output := make([]response, 0, len(input))
	for _, item := range input {
		output = append(output, response{Code: item.Code, Value: item.Value})
	}
	return output
}

func firstTenCopy(records []record) []record {
	if len(records) > 10 {
		records = records[:10]
	}
	result := make([]record, len(records))
	// Copying detaches the small result from a potentially large backing array.
	copy(result, records)
	return result
}

// The package-level sink keeps benchmark results observable.
var responseSink []response

func BenchmarkProject1000(b *testing.B) {
	input := make([]record, 1000)
	for i := range input {
		input[i] = record{ID: fmt.Sprint(i), Code: "TEMP", Value: float64(i)}
	}
	b.ReportAllocs()
	// Exclude fixture setup from the timed benchmark loop.
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		responseSink = project(input)
	}
}

func TestSmallSliceDoesNotRetainMutableAlias(t *testing.T) {
	input := make([]record, 100)
	input[0].Code = "TEMP"
	result := firstTenCopy(input)
	input[0].Code = "CHANGED"
	if result[0].Code != "TEMP" {
		t.Fatalf("copied result changed with source: %q", result[0].Code)
	}
}

func makePointer() *record {
	value := record{Code: "TEMP"}
	return &value
}

func TestEscapingPointer(t *testing.T) {
	if got := makePointer(); got.Code != "TEMP" {
		t.Fatalf("code = %q", got.Code)
	}
}
