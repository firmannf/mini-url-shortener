# Spec: click counts
From: intent.md. Status: accepted.
Skills applied: api-conventions, redirect-policy.

## Requirements
- R1. Every redirect adds one click to its link.
- R2. `GET /links/{code}` returns the number of clicks.
- R3. No visitor identity is stored: no IP address, cookie or user agent.

## Design
- New `clicks` table with the link code, the referring page and the time.
- `usecase/redirect.go` (protected) records the click. `usecase/stats.go` reads the total.

## How each constraint is met
| Constraint | Met by |
| :--- | :--- |
| Visitors are redirected as before | The response does not change |
| We do not store who the visitor is | R3 |

## Open questions from the intent
- Do visits from bots count? Yes. We cannot detect them reliably.

## Areas of concern
1. A cached redirect would hide repeat visits. `Cache-Control: no-store` prevents it. Owner: security.
