---
name: api-conventions
description: HTTP API conventions for this service. Use when adding or changing an endpoint, a request field, a response or an error.
---
# API conventions

Owner: API team.

1. **Errors** are `{"error":"snake_case_code"}` with a 4xx or 5xx status. Use `writeError`. Use 400 for a malformed request and 422 for a value we refuse.
2. **Unknown request fields** are rejected.
3. **Times** cross the API as RFC 3339 in UTC, and are stored as Unix milliseconds.
4. **Optional response fields** are present with `null`, not left out.
5. **Unavailable links** return 404 `link_not_found`. Do not reveal whether a code was ever used. One exception: opening an expired link returns 410 until the link is deleted, then 404. The 410 never reveals where the link pointed. Looking up an expired link (`GET /links/{code}`) still returns 200, with `url` as `null`, until the link is deleted.
6. Every new behavior has a route test in `modules/shortener/shortener_test.go`.
