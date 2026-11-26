# Day 28 — Instructor Guide

Corresponding lesson: [Day 28](../../days/day-28/lesson.md).

Executable Go reference: [solutions_test.go](solutions_test.go). Run `go test ./instructor-guide/day-28`.

## Teaching Notes

- **Teaching objectives:** distinguish source modularity from deployment, justify a consumer-owned interface, and record a decision with consequences.
- **Likely misconceptions:** package boundaries imply services; every dependency needs an interface; clean/hexagonal architecture is a folder template; microservices are the default scale solution.
- **Demo:** sketch CareLog module ownership, trace one dependency direction, and compare the local call with the day-29 network boundary.
- **Discussion:** what evidence would change the modular-monolith decision? Which team or data ownership issue is the boundary solving?

## Full Reference Solutions

### Exercise 1 — Boundary map

One reasonable map:

| Module | Owns | Public capability | May depend on |
|---|---|---|---|
| Patient | patient identity and status | `PatientReader` / patient lookup | persistence adapter |
| Observation | validation and recording rules | `RecordObservation` | patient capability, observation repository |
| Jobs | report scheduling/execution | enqueue/cancel job | application operations |
| API | routes, JSON, authentication middleware | HTTP endpoints | application-facing operations |
| Observability | request metadata and instrumentation | middleware/helpers | standard library |

Observation should not mutate patient internals or query private storage directly. An API handler should translate input and call an application operation, not duplicate domain rules. Alternative partitions are valid if ownership and dependency rules are explicit.

### Exercise 2 — Interface judgment

`PatientReader` is justified if observation recording must verify a patient and the capability crosses an ownership boundary or needs deterministic substitution in tests. It keeps Observation dependent on a capability rather than a concrete storage implementation. If the example remains a tiny single package with one stable in-memory implementation, direct composition may be simpler and the interface can be deferred. Avoid adding `PatientReader` merely to mock one method without a meaningful boundary. In Go, the consumer can define the smallest interface it needs.

### Exercise 3 — ADR

Example:

```text
# ADR-006: Keep CareLog a modular monolith for the current milestone

## Context
CareLog has patient and observation responsibilities, but one team owns the
domain, data lifecycle, and release process. The project is still evolving.

## Problem
We need clear ownership without taking on distributed-system operation.

## Options considered
1. Keep one package with shared mutable state.
2. Define internal modules and one deployment.
3. Extract observations into an independently deployed service.

## Decision
Use internal modules with explicit APIs and one deployable process.

## Consequences
We gain local calls, simpler testing, and clearer ownership. We must enforce
package/data boundaries. Extraction remains possible if independent scaling,
ownership, or release requirements emerge; the current choice is not a scale
claim.
```

**Quiz key:** [separate answer key](quiz-key.md).

## Review Notes

The runnable `ObservationModule` is intentionally single-threaded and in-memory. Its interface exists to illustrate a capability boundary, not a blanket rule for all Go code.
