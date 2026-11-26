# Day 09 — Quiz key

1. Test source filenames end in `_test.go`.
2. `t.Errorf` reports failure and continues; `t.Fatalf` reports failure and stops the current test goroutine.
3. A fake is preferable when testing consumer behavior at a dependency boundary without needing the actual external service; it is generally faster and more deterministic.
