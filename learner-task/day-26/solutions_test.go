package day26

import (
	"bytes"
	"runtime/pprof"
	"testing"
	"time"
)

func profiledWork() uint64 {
	var total uint64
	for i := uint64(1); i < 100_000; i++ {
		total += (i * 31) % 97
	}
	return total
}

type observation struct {
	code  string
	value float64
}

type projection struct {
	code  string
	value float64
}

func projectWithGrowth(input []observation) []projection {
	var output []projection
	for _, item := range input {
		output = append(output, projection{code: item.code, value: item.value})
	}
	return output
}

func projectPreallocated(input []observation) []projection {
	// This version can size its backing array because the input length is known.
	output := make([]projection, 0, len(input))
	for _, item := range input {
		output = append(output, projection{code: item.code, value: item.value})
	}
	return output
}

func TestPreallocatedProjectionPreservesResults(t *testing.T) {
	input := []observation{{code: "TEMP", value: 37.2}, {code: "PULSE", value: 72}}
	got := projectPreallocated(input)
	want := projectWithGrowth(input)
	if len(got) != len(want) {
		t.Fatalf("length = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("result[%d] = %+v, want %+v", i, got[i], want[i])
		}
	}
}

// Keep benchmark output observable so the work is not discarded.
var projectionSink []projection

func BenchmarkProjectionGrowth(b *testing.B) {
	input := make([]observation, 1000)
	for i := range input {
		input[i] = observation{code: "TEMP", value: float64(i)}
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		projectionSink = projectWithGrowth(input)
	}
}

func BenchmarkProjectionPreallocated(b *testing.B) {
	input := make([]observation, 1000)
	for i := range input {
		input[i] = observation{code: "TEMP", value: float64(i)}
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		projectionSink = projectPreallocated(input)
	}
}

func TestCaptureCPUAndHeapProfiles(t *testing.T) {
	var cpu bytes.Buffer
	// CPU profiling is process-wide, so keep this profile capture isolated.
	if err := pprof.StartCPUProfile(&cpu); err != nil {
		t.Fatal(err)
	}
	_ = profiledWork()
	time.Sleep(110 * time.Millisecond)
	pprof.StopCPUProfile()
	if cpu.Len() == 0 {
		t.Fatal("CPU profile is empty")
	}

	var heap bytes.Buffer
	if err := pprof.Lookup("heap").WriteTo(&heap, 0); err != nil {
		t.Fatal(err)
	}
	if heap.Len() == 0 {
		t.Fatal("heap profile is empty")
	}
}

// Keep the computed result observable during the benchmark.
var workSink uint64

func BenchmarkProfiledWork(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		workSink = profiledWork()
	}
}
