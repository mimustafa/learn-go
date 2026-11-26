# Day 23 — Quiz Key

1. A structured log field: request IDs are high-cardinality and inappropriate as metric dimensions.
2. No. A request ID can correlate logs, but tracing requires span creation, context propagation, and collection/export.
3. Readiness controls traffic eligibility; liveness indicates whether restarting the process is appropriate.
4. Detailed dependency errors may expose internal topology, credentials, or operational state; return a small status and log safe details internally.
