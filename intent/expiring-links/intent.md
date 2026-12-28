# Intent: expiring links
Author: reference solution (marketing). Status: accepted.

## Problem
We share links to event pages and files that should stop working after a while. Today a short link works forever, so people land on pages that are out of date or no longer meant for them.

## Proposed outcome
The person who creates a link can choose when it expires. After that, visitors are told the link is gone and are never sent on.

## Affected users and systems
People who create links, visitors, the API and the database.

## Constraints
- Expired links answer 410 Gone and never redirect.
- Links without an expiry, including every existing link, work exactly as before.
- The rules for which URLs are allowed do not change.

## Out of scope
Changing or removing an expiry later, deleting expired links, and default expiries.

## Open questions
- Is a link still usable at the exact moment it expires?
- What happens if the expiry is already in the past when the link is created?
- Do visits to an expired link count as clicks?
- Can people still look up an expired link's clicks?
