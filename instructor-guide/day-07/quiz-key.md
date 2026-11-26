# Day 07 — Quiz key

1. `%w` wraps an error so that callers can inspect the cause with `errors.Is` and `errors.As`.
2. `errors.Is` checks for an error condition; `errors.As` finds an error value assignable to a target type.
3. No. A panic can only be recovered in the same goroutine, in a deferred function.
