# Day 25 — Quiz Key

1. Length is the number of accessible elements; capacity is available elements from the start through the backing array's end.
2. No. It reuses the backing array while capacity permits; growth may allocate.
3. No. Escape analysis reports lifetime/placement decisions, not whether the cost matters to the workload.
4. `-benchmem` (and `b.ReportAllocs()` in the benchmark).
