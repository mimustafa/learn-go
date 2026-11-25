# Learner Tasks

Run commands from the repository root with the course toolchain (Go 1.27.3).
Read the matching [day-by-day lesson](../days/README.md) before running a task.
Days 01–20 are runnable programs; Days 21–30 are test-based exercises and run
with `go test`.

| Day | Lesson | Run or test |
|---:|---|---|
| 01 | [Toolchain and first Go program](../days/day-01/lesson.md) | `go run ./learner-task/day-01 "blood pressure" 118` |
| 02 | [Values, types and control flow](../days/day-02/lesson.md) | `go run ./learner-task/day-02` |
| 03 | [Strings, bytes, slices and maps](../days/day-03/lesson.md) | `go run ./learner-task/day-03` |
| 04 | [Functions, closures and defer](../days/day-04/lesson.md) | `go run ./learner-task/day-04` |
| 05 | [Structs, methods and pointers](../days/day-05/lesson.md) | `go run ./learner-task/day-05` |
| 06 | [Composition and interfaces](../days/day-06/lesson.md) | `go run ./learner-task/day-06` |
| 07 | [Errors and failure boundaries](../days/day-07/lesson.md) | `go run ./learner-task/day-07` |
| 08 | [Packages and module structure](../days/day-08/lesson.md) | `go run ./learner-task/day-08` |
| 09 | [Unit and table-driven tests](../days/day-09/lesson.md) | `go test ./learner-task/day-09` and `go run ./learner-task/day-09` |
| 10 | [Generics and constraints](../days/day-10/lesson.md) | `go run ./learner-task/day-10` |
| 11 | [JSON and file persistence](../days/day-11/lesson.md) | `go run ./learner-task/day-11` |
| 12 | [HTTP handlers and JSON APIs](../days/day-12/lesson.md) | `go run ./learner-task/day-12` |
| 13 | [Validation, middleware and pagination](../days/day-13/lesson.md) | `go run ./learner-task/day-13` |
| 14 | [Context, configuration and shutdown](../days/day-14/lesson.md) | `go run ./learner-task/day-14` |
| 15 | [PostgreSQL and database/sql](../days/day-15/lesson.md) | `go run ./learner-task/day-15` |
| 16 | [Transactions and database testing](../days/day-16/lesson.md) | `go run ./learner-task/day-16` |
| 17 | [Authentication and security basics](../days/day-17/lesson.md) | `go run ./learner-task/day-17` |
| 18 | [Goroutines and race conditions](../days/day-18/lesson.md) | `go run -race ./learner-task/day-18` |
| 19 | [Channels and cancellation](../days/day-19/lesson.md) | `go run ./learner-task/day-19` |
| 20 | [Worker pools and pipelines](../days/day-20/lesson.md) | `go run ./learner-task/day-20` |
| 21 | [Synchronization and concurrency bugs](../days/day-21/lesson.md) | `go test -race ./learner-task/day-21` |
| 22 | [Background jobs and idempotency](../days/day-22/lesson.md) | `go test -race ./learner-task/day-22` |
| 23 | [Structured logs and observability](../days/day-23/lesson.md) | `go test -race ./learner-task/day-23` |
| 24 | [Integration, concurrent and fuzz tests](../days/day-24/lesson.md) | `go test -race ./learner-task/day-24` |
| 25 | [Benchmarks, allocations and memory](../days/day-25/lesson.md) | `go test ./learner-task/day-25`; benchmark: `go test ./learner-task/day-25 -bench=BenchmarkProject1000 -benchmem` |
| 26 | [Profiling with pprof](../days/day-26/lesson.md) | `go test ./learner-task/day-26`; profile demo: `go test ./learner-task/day-26 -run TestCaptureCPUAndHeapProfiles` |
| 27 | [Resilience and security review](../days/day-27/lesson.md) | `go test -race ./learner-task/day-27` |
| 28 | [Architecture and service boundaries](../days/day-28/lesson.md) | `go test ./learner-task/day-28` |
| 29 | [Two-service communication](../days/day-29/lesson.md) | `go test -race ./learner-task/day-29` |
| 30 | [Final build and architecture review](../days/day-30/lesson.md) | `go test -race ./learner-task/day-30` |

Day 24's fuzz target can also be run for a bounded interval:

```sh
go test ./learner-task/day-24 -fuzz=FuzzValidCode -fuzztime=10s
```

Days 21–30 use `_test.go` files as their executable references, so `go run`
does not apply to those folders. For project-wide application checks, use the
commands in the [project guide](../project/carelog/README.md).
