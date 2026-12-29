# Spec: expiring links
From: [intent.md](intent.md) (accepted). Status: accepted.
Skills applied: api-conventions, redirect-policy.

"C1" to "C6" refer to the areas of concern at the end. A requirement marked with one follows that decision.

## Requirements

### Creating a link
- **R1.** `POST /links` accepts an optional `expires_at`, an RFC 3339 time. If it is missing or `null`, the link never expires.
- **R2.** The expiry must be later than now and at most 30 days (720 hours) after now. Exactly 30 days is accepted. "Now" is the server's clock, read once per request and also used for `created_at`.
- **R3.** An expiry at or before now is refused with 422 `expiry_in_past`. An expiry more than 30 days ahead is refused with 422 `expiry_too_far`. No link is stored.
- **R4.** An `expires_at` that is not an RFC 3339 string, including `""`, is refused with 400 `invalid_request`. So is a time with a non-zero UTC offset (C4). No link is stored.
- **R5.** The expiry is cut to whole milliseconds before it is checked, stored and returned, so every response shows the value that is enforced.
- **R6.** If both the URL and the expiry are refused, the answer is `url_not_allowed`.
- **R7.** The 201 response includes `expires_at` in UTC, or `null` for a link without an expiry.

### Opening a link
- **R8.** Before its expiry, a link answers 302 with the same `Location` and `Cache-Control: no-store` as today, and counts one click.
- **R9.** From the exact expiry moment onwards, `GET /{code}` answers 410 `{"error":"link_expired"}`.
- **R10.** The 410 has no `Location` header, does not contain the target URL, and sends `Cache-Control: no-store`.
- **R11.** Opening an expired link does not count a click.
- **R12.** Links without an expiry, including all links created before this change, redirect and count clicks as today.
- **R13.** An unknown code still answers 404 `link_not_found`.

### Looking up a link
- **R14.** `GET /links/{code}` answers 200 for an expired link, with its clicks (C2). The answer does not contain the target URL: `url` is `null` (C1).
- **R15.** The lookup response includes `expires_at` in UTC, or `null` (C5).

### Always
- **R16.** No endpoint changes the expiry of an existing link.
- **R17.** No log line contains a target URL, whole or in part. Log the short code.
- **R18.** The previous version still starts, creates links and redirects on the new schema (see C3 for what it does with expired links).

## Design

### API
| Request | Case | Answer |
| :--- | :--- | :--- |
| `POST /links` | valid, with or without `expires_at` | 201, now with `expires_at` |
| `POST /links` | malformed or non-UTC `expires_at` | 400 `invalid_request` |
| `POST /links` | expiry at or before now | 422 `expiry_in_past` |
| `POST /links` | expiry more than 30 days ahead | 422 `expiry_too_far` |
| `GET /{code}` | expired | 410 `link_expired` |
| `GET /links/{code}` | not expired, or no expiry | 200, now with `expires_at` |
| `GET /links/{code}` | expired | 200, with `url` set to `null` |

Example request: `{"url":"https://example.com/promo","expires_at":"2027-01-15T09:00:00Z"}`

### Data
- New migration `003_add_link_expiry.up.sql` adds a nullable `expires_at INTEGER` column to `links`, in Unix milliseconds. `NULL` means no expiry, so existing links need no update.
- Migrations 001 and 002 do not change. No index is needed: links are still found by code.

### Code
| File | Change | Protected |
| :--- | :--- | :--- |
| `internal/entity/link.go` | Optional expiry, and one rule for whether a link is expired at a given time | **Yes** |
| `internal/usecase/redirect.go` | Read the clock once after finding the link. If expired, return a new "link expired" error before recording a click. Otherwise use the same time for the click | **Yes** |
| `internal/http/redirect.go` | Turn that error into the 410. `no-store` is already set before any answer | **Yes** |
| `internal/usecase/create.go` | Accept and check the expiry (R2, R3, R5, R6) | No |
| `internal/http/create.go` | Request and response field, new error codes | No |
| `internal/usecase/stats.go` | Read the clock and leave out the target URL if the link has expired | No |
| `internal/http/stats.go` | New `expires_at` field, and `url` can be `null` | No |
| `internal/repository/link.go` | Store and read the column | No |
| `README.md` | API table | No |

Paths are inside `modules/shortener/`, except `README.md`. The three protected files need a human review because they decide who gets redirected. `internal/urlsafety/` does not change, and every URL still passes `urlsafety.Check` before it is stored.

`internal/metrics` does not change: it counts only 5xx answers as errors, so a 410 does not raise the redirect error rate.

### Tests
- Route tests in `modules/shortener/shortener_test.go` cover every new behavior. To test an expired link, they move `expires_at` into the past in the test database.
- Use case tests with a fixed clock cover the exact limits: one millisecond before expiry, the expiry moment itself, exactly 30 days, and one millisecond over.
- A rollback check proves R18. It runs the previous version on a database that the new version has migrated, and checks that:
  - it starts, creates a link, and redirects that link
  - it redirects an existing link without an expiry
  - it redirects an expired link, which is the risk accepted in C3
  - the expired link answers 410 again once the new version is back

  `make rehearse` does not cover this: after a rollback it only checks which version is live. `plan.md` will say how to run the check.

## How each constraint is met
| Constraint | Source | Met by |
| :--- | :--- | :--- |
| Links already shared do not break | Intent | R1, R12: `NULL` means no expiry |
| The expiry is fixed after creation | Intent | R16 |
| The 410 never reveals where the link pointed | Intent, api-conventions 5, redirect-policy 3 | R9, R10 |
| Errors use `{"error":"snake_case_code"}`, 400 for malformed, 422 for refused | api-conventions 1 | R3, R4, R9 |
| Unknown request fields are rejected | api-conventions 2 | Unchanged: `decode` rejects them |
| RFC 3339 in UTC, stored as Unix milliseconds | api-conventions 3 | R4, R5, R7, R15, migration 003 |
| Optional response fields are present as `null` | api-conventions 4 | R7, R15 |
| Unavailable links return 404, except when opening an expired link | api-conventions 5 | R9, R13. R14 for the lookup of an expired link, which the rule now allows: C2 |
| Every new behavior has a route test | api-conventions 6 | Tests |
| Every stored URL passes `urlsafety.Check` | redirect-policy 1 | Unchanged |
| Redirects are 302 with `no-store` | redirect-policy 2 | R8, R10 |
| No target URL in a response that is not a redirect | redirect-policy 3 | R10 for the 410, R14 for the lookup of an expired link. The create answer and the lookup of other links are an exception in the rule: C1 |
| Only `http/redirect.go` redirects visitors | redirect-policy 4 | Unchanged |
| Protected files are named before they are edited | redirect-policy 5 | Code table |
| Migrations only add, so a rollback still runs | CLAUDE.md | R18, migration 003 |
| No target URLs in logs | CLAUDE.md | R17 |

## Open questions from the intent
All five are answered in the intent. The last answer was changed on 2026-12-29 to match C1.

| Question | Answer | Where |
| :--- | :--- | :--- |
| Does the link work at the exact expiry moment? | No, it is already expired | R9 |
| What if the expiry is in the past or over 30 days ahead? | We refuse, and the error code says why | R3 |
| Do visits to an expired link count as clicks? | No | R11 |
| Does the API team agree to 410? | Yes, recorded as an exception in api-conventions 5 | R9 |
| What does the lookup show for an expired link? | Its details and clicks, but not where it pointed | R14, C1, C2 |

## Areas of concern
Decided by firmannf on 2026-12-29 as product owner. In this practice repo firmannf also plays the policy owners, and agreed as security (C1, C3) and as the API team (C2, C4, C6).

1. **C1. The lookup shows the target URL, which redirect-policy 3 forbids.** Owner: security.
   - **Conflict:** the policy says a response that is not a redirect never carries the target URL. The intent first said the lookup of an expired link still shows it. The current code already breaks the rule for every link, in both `GET /links/{code}` and the `POST /links` answer. This change makes it matter more: anyone who gets a 410 can add `/links` to the address and read the destination.
   - **Decided for expired links:** follow the policy. The lookup of an expired link does not show the target URL (R14). Reason: the policy takes priority over the intent, and otherwise the lookup would reveal what the 410 hides. The intent's last answered question now says the same.
   - **Decided for other links:** the create answer and the lookup of links that have not expired keep showing the URL. Reason: anyone with the code can still open such a link and see where it goes, and removing the URL could break existing clients. Rule 3 now has an exception for these two answers.
2. **C2. api-conventions 5 does not clearly allow the lookup of an expired link.** Owner: API team.
   - **Conflict:** unavailable links return 404, and the only exception is for *opening* an expired link. Read strictly, `GET /links/{code}` should then answer 404. The intent wants the full answer.
   - **Decided:** answer 200 with the clicks (R14). Reason: creators can still see the results after a link ends. Rule 5 now says that the lookup keeps answering for expired links until they are deleted.
3. **C3. A rollback makes expired links work again.** Owner: product owner and security, with whoever runs the release.
   - **Conflict:** CLAUDE.md requires that the previous version runs after a rollback. That version ignores `expires_at`, so it would redirect expired links and count the clicks, while the intent first said no expired link ever redirects. It would also refuse new requests that contain `expires_at`, with 400.
   - **Decided:** accept this for the length of a rollback, state it in the release ticket, and prefer a quick forward fix. The stored expiries survive, so they apply again as soon as the new version is back. Reason: this avoids splitting the change into two releases. The intent now has this exception.
4. **C4. Should a time with another offset be accepted, such as `+07:00`?** Owner: API team.
   - **Unclear:** api-conventions 3 says times cross the API in UTC, but not what to do with a valid time in another offset.
   - **Decided:** refuse it with 400 (R4). Reason: this is the strict reading. Accepting and converting it is friendlier, and can be added later without breaking anyone.
5. **C5. The answers for links without an expiry gain a field.** Owner: product owner.
   - **Conflict:** the intent says links without an expiry "keep working exactly as they do now". api-conventions 4 requires optional fields to be present as `null`, so both answers gain `"expires_at": null`.
   - **Decided:** add the field. Reason: redirects do not change, and without it nobody could look up when a link expires.
6. **C6. The new error codes become part of the API.** Owner: API team.
   - **Unclear:** no skill names codes for these cases, and they are hard to rename once clients use them.
   - **Decided:** use `link_expired`, `expiry_in_past` and `expiry_too_far`. Reason: the error format has no message field, so the code alone must "say why".
