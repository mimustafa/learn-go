# Day 14 — Instructor guide

## Coding solutions
1. Parse environment values with `strconv.Atoi`/`time.ParseDuration`; use defaults only for absent values, reject malformed/out-of-range values, and return errors naming the setting without printing secrets. Table-test absent, valid, malformed, and boundary values.
2. Handler should select on `r.Context().Done()` versus the work channel and return without calling the write operation on cancellation. In an integration-level unit test, use a cancelable request context, cancel it, and assert a fake store recorded no mutation. Production services pass `ctx` down rather than inventing a second lifetime.
3. Create `signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)`, start `ListenAndServe` in a goroutine, wait for signal/server failure, then call `Shutdown` with a finite `context.WithTimeout`; close resources after handlers drain. Treat `http.ErrServerClosed` as normal. Test lifecycle with an ephemeral listener or an injected server; avoid relying on wall-clock timing.

## Quiz key
1. It lets cancellation/deadlines reach the database driver and release resources when the client goes away.
2. Liveness indicates process viability; readiness indicates ability to accept useful traffic (including required dependencies).
3. An unbounded drain can prevent deployment/host shutdown forever; the deadline establishes an upper bound, after which remaining work is canceled/forced.

## Executable reference solution
Run `go run ./instructor-guide/day-14/solutions`. It validates config, demonstrates health/version routes and context deadlines, and includes a compilable `serveUntil` helper showing finite graceful shutdown. The sample does not install OS signal handlers in `main`; the student project exercise wires `signal.NotifyContext`.

## Teaching objectives
- Distinguish readiness from liveness and request cancellation from process shutdown.
- Trace one request deadline through each downstream boundary.

## Common misconceptions
- A health endpoint should not expose secrets or make every dependency outage a liveness failure.
- `Shutdown` needs a finite deadline; a request context should not be stored for later work.
- Config defaults do not excuse failing to validate explicitly configured values.

## Demonstration plan
Run the source, then inspect `serveUntil`: explain the serve-result channel, cancellation branch, shutdown context, and normal `ErrServerClosed` result. Ask learners to identify where a signal context enters.

## Discussion prompts
- What does readiness mean for the observation service if its patient API is unavailable?
- What should happen to an in-flight database operation when the client disconnects?

## Review notes
Validate configured durations as positive and reasonable. Ensure startup fails on invalid configuration rather than silently using an unsafe value. Versioned routes are a public contract; health paths are operational endpoints.
