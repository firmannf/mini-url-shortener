# Plan: click counts (from intent.md and spec.md)

## Files that change
- `migrations/002_create_clicks.up.sql` (new)
- `repository/click.go`, `usecase/stats.go`, `http/stats.go` (new)
- `usecase/redirect.go` (protected), `shortener.go`

## Order of work
1. Table and repository (R1, R3).
2. Record the click during a redirect (R1).
3. `GET /links/{code}` (R2).

## Risks
Step 2 changes protected code, so it needs a human review.

## Proof
`TestRedirectCountsClicks` covers R1 and R2. The table definition shows R3.
