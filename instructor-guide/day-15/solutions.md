# Day 15 — Instructor guide

## Coding solutions
1. Example statements:
   - `INSERT INTO observations (id, patient_id, code, value, unit, observed_at, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7)`
   - `SELECT id, patient_id, code, value, unit, observed_at, created_at FROM observations WHERE id = $1`
   - `UPDATE observations SET value = $1, unit = $2 WHERE id = $3`
   Bind every supplied field through `ExecContext`/`QueryRowContext` arguments. Never use `fmt.Sprintf` for client values.
2. Migration 1: `ALTER TABLE observations ADD COLUMN source text NULL;`. A follow-up migration can run `ALTER TABLE observations ALTER COLUMN source SET DEFAULT 'manual'; UPDATE observations SET source = 'manual' WHERE source IS NULL; ALTER TABLE observations ALTER COLUMN source SET NOT NULL;`. For large production tables, backfill in batches and assess locks; do not make a required-column migration incompatible with rolling application versions.
3. Use `row := db.QueryRowContext(ctx, query, id)` then `Scan(&observation.ID, &observation.PatientID, &observation.Code, &observation.Value, &observation.Unit, &observation.ObservedAt, &observation.CreatedAt)`. If `errors.Is(err, sql.ErrNoRows)`, return the domain/store not-found sentinel; otherwise wrap the error with `%w`. Return the populated observation only after a successful scan.

## Quiz key
1. `sql.Open` validates/configures a driver handle but commonly does not establish a network connection; `PingContext` checks reachability.
2. Binding keeps data separate from SQL syntax and prevents input from changing the query structure.
3. No. SQL parameters represent values. Dynamic identifiers must come from a fixed trusted allowlist and be quoted correctly for the database.

## Executable reference solution
Run `go run ./instructor-guide/day-15/solutions`. It contains the CareLog observation INSERT/SELECT/UPDATE statements, their bound argument order, a `QueryRowContext`/`Scan` method that maps `sql.ErrNoRows`, and two safe schema-change stages. No database or nonstandard package is required for the demonstration; execution against PostgreSQL belongs in the project integration tests.

## Teaching objectives
- Show `database/sql` as the standard API and pgx as the driver implementation.
- Require values to be supplied separately from SQL text and errors to be checked.

## Common misconceptions
- `sql.Open` does not prove connectivity; use `PingContext`.
- A placeholder is for a value, not a table or column identifier.
- An executable SQL illustration is not proof of PostgreSQL integration behavior.

## Demonstration plan
Run the source and inspect the query separately from args. Ask learners to find where a semicolon-concatenated input would alter SQL, then compare with bound arguments.

## Discussion prompts
- What is the operational risk of editing a migration after it was applied?
- Which schema changes are safe during a rolling deployment?

## Review notes
The lesson example deliberately does not import pgx or connect. In the actual module, add pgx as an approved dependency, use its `stdlib` driver registration, and test repository behavior against PostgreSQL rather than treating a mock as proof of SQL semantics.
