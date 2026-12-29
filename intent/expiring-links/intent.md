# Intent: expiring links
Author: firmannf (FDE). Status: accepted.

## Problem
Links never expire, so old links work forever and stay in the database forever. This matters for three reasons:
- **Security:** spammers and phishing campaigns can rely on permanent redirects.
- **Product control:** creators cannot end a link after a promo, invite or time-boxed share, so stale or sensitive destinations keep resolving.
- **Storage hygiene:** dead mappings are never cleared out, so the database grows forever.

## Proposed outcome
- Creators can choose when a link expires, up to 30 days ahead. If they don't choose, it lasts 7 days.
- A visitor who opens an expired link is told that it has expired, and is not redirected.
- Expired links are deleted 7 days after they expire. After that, visitors see "not found".
- Links that already exist expire 30 days after launch.

We will know it worked when:
- no expired link sends a visitor to its destination
- no link stays stored much beyond 7 days after its expiry
- links that have not expired redirect and count clicks as before.

## Affected users and systems
People who create links, including those whose existing links will stop working, visitors, the API, and the database.

## Constraints
- No link is permanent.
- The expiry is fixed once a link is created. There are no accounts, so we cannot tell the creator from anyone else.
- The expired answer never reveals where the link pointed.
- A deleted link's short code is never used again, so old shared links cannot lead somewhere new and a new link cannot inherit old click history.
- Click history is kept when a link is deleted. It will keep growing until it is archived, so this change meets the storage goal for links only.

## Out of scope
- Archiving click history, which needs its own intent.
- Looking up a link's clicks after it is deleted. The clicks are kept, but the lookup answers "not found".
- Accounts and link ownership.
- Reminders before a link expires.
- Expiry by number of clicks.

## Open questions
- Can a deleted link's short code be used again? Answered: no. Random codes make reuse very unlikely but do not rule it out, so the spec must make sure of it.
- Can anyone still look up a link's clicks after it is deleted? Answered: no, this is out of scope for now. The clicks are kept.
