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
5. **Unknown links** return 404 `link_not_found`. **Expired links** return 410 `link_expired`. No other response reveals whether a code was ever used.
6. Every new behavior has a route test in `modules/shortener/shortener_test.go`.
