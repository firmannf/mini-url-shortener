# Spec: expiring links
From: intent.md. Status: accepted.
Skills applied: api-conventions, redirect-policy.

## Requirements
- R1. `POST /links` accepts an optional `expires_at`, an RFC 3339 time. The response includes `expires_at`, or `null`.
- R2. An `expires_at` that is not after the current time is refused with 422 `invalid_expiry`. A malformed one is 400 `invalid_request`.
- R3. From the exact moment in `expires_at`, `GET /{code}` answers 410 with `{"error":"link_expired"}`, no `Location` header and no target URL.
- R4. A visit to an expired link does not count as a click.
- R5. `GET /links/{code}` keeps working after expiry and includes `expires_at`.
- R6. Links without an expiry, including those created before this change, behave as before.
- R7. The URL safety rules do not change.

## Design
- Migration `003` adds a nullable `links.expires_at`, in Unix milliseconds. The previous version ignores the column, so a rollback works, but expired links would redirect again until the new version is back.
- `entity.Link` gains `ExpiresAt` and the rule `Expired(now)`.
- `usecase/redirect.go` checks the rule before it records a click or returns a URL.
- Protected files touched: `entity/link.go`, `usecase/redirect.go`, `http/redirect.go`.

## How each constraint is met
| Constraint | Met by |
| :--- | :--- |
| 410 Gone, never a redirect | R3 |
| Links without an expiry work as before | R6, and the column is nullable |
| URL rules do not change | R7. `urlsafety` is not touched |

## Open questions from the intent
- Usable at the exact moment it expires? No (R3).
- Expiry already in the past? Refused (R2).
- Do visits to expired links count? No (R4).
- Can people look up an expired link? Yes (R5).

## Areas of concern
1. `api-conventions` rule 5 says unavailable links return 404 and must not reveal that a code was used. The intent asks for 410, which reveals it. **Decision (API team):** 410 for expired links. Codes are random and the visitor already holds the link. The skill changes to say so.
2. A rollback makes expired links redirect again. **Decision (service owner):** accepted. The rollback runbook is still right for an outage. Release the fix quickly afterwards.
