# Intent: redirects fail for visitors with a long referrer
Author: monitoring agent (redirect_error_rate, 3 sigma), corrected by the service owner. Status: accepted, fix now.

## Problem
About 5% of redirects in production answer 500. The normal rate is 0.2%. These visitors never reach the page.

## Evidence
- `app.log`: `record click: insert click: constraint failed: CHECK constraint failed: length(referrer) <= 200`.
- The visits come from a newsletter whose links carry long tracking parameters. The `Referer` header is about 275 characters.
- The error happens on every link, not only on expiring ones.

## Proposed outcome
Every valid link redirects, whatever the visitor's browser sends. Click counting never decides whether a visitor gets through.

## Affected users and systems
Visitors, `usecase/redirect.go` (protected) and the `clicks` table.

## Constraints
Clicks from these visitors still count. No change to the schema.

## Action already taken
None. The code and the limit are older than the last release, so a rollback would not help.

## Open questions
- Do we need the full referrer? No. The first 200 characters name the site.
