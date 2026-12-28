# Plan: expiring links (from intent.md and spec.md)

## Files that change
- `migrations/003_add_links_expires_at.up.sql` (new)
- `entity/link.go` (protected): `ExpiresAt`, `Expired(now)`
- `repository/link.go`: store and read the column
- `usecase/create.go`: refuse an expiry that is not in the future
- `usecase/redirect.go` (protected): `ErrLinkExpired`, checked before the click
- `http/create.go`, `http/stats.go`: `expires_at` in requests and responses
- `http/redirect.go` (protected): 410 `link_expired`
- `.claude/skills/api-conventions/SKILL.md`: 410 for expired links (spec concern 1)

## Order of work
1. Migration, entity and repository (R5, R6).
2. Create with an expiry (R1, R2).
3. Redirect decision and the 410 response (R3, R4).
4. Stats response (R5).

## Risks
- Comparing times: the database keeps milliseconds, so cut the expiry to milliseconds before checking it (R2, R3).
- Counting the click before the check would break R4.
- Step 3 changes protected code and needs `make approve`.

## Proof
- `TestRedirectHonorsExpiry` uses a fixed clock for just before, exactly at and after the expiry (R3, R4).
- `TestExpiredLinkIsGone` checks the 410 response and headers (R3, R5).
- `TestCreateWithExpiry` covers R1 and R2.
- `TestLinksFromBeforeExpiryStillWork` migrates a database that already holds a link (R6).
- The `urlsafety` tests pass unchanged (R7).
