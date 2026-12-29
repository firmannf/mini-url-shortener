# Intent: expiring links
Author: firmannf (FDE). Status: accepted.

## Problem
Links never expire, so old links work forever and stay in the database forever. This matters for three reasons:
- **Security:** spammers and phishing campaigns can rely on permanent redirects.
- **Product control:** creators cannot end a link after a promo, invite or time-boxed share, so stale or sensitive destinations keep resolving.
- **Storage hygiene:** dead mappings are never cleared out, so the database grows forever.

## Proposed outcome
- Creators can choose when a link expires, up to 30 days ahead.
- Links without an expiry, including all links that already exist, keep working exactly as they do now.
- A visitor who opens an expired link gets 410 Gone, and is not redirected.
- Expired links are deleted 7 days after they expire. After that, visitors get 404 "not found".

We will know it worked when:
- no expired link sends a visitor to its destination
- no link stays stored much beyond 7 days after its expiry
- links without an expiry, and links that have not expired yet, redirect and count clicks as before.

## Affected users and systems
People who create links, visitors, the API, and the database.

## Constraints
- Expiry is optional, so no link that people have already shared breaks. The cost is that links without an expiry stay permanent, so the security and storage goals are only partly met.
- The expiry is fixed once a link is created. There are no accounts, so we cannot tell the creator from anyone else.
- The 410 answer never reveals where the link pointed.
- A deleted link's short code is never used again, so old shared links cannot lead somewhere new and a new link cannot inherit old click history.
- Click history is kept when a link is deleted. It will keep growing until it is archived, so storage is freed for expired links only.

## Out of scope
- Archiving click history, which needs its own intent.
- Looking up a link's clicks after it is deleted. The clicks are kept, but the lookup answers "not found".
- Accounts and link ownership.
- Reminders before a link expires.
- Expiry by number of clicks.

## Open questions
- What happens at the exact expiry moment: does the link still work, or is it already expired? Answered: it is already expired.
- What happens if the requested expiry is in the past, or more than 30 days ahead? Answered: we refuse to create the link and say why.
- Do visits to an expired link count as clicks? Answered: no, because nobody reached the destination.
- Does the API team agree to 410 for expired links? Their convention is 404 for unavailable links, without revealing that a code was ever used. Answered: yes, as an exception for expired links.
- What does the click lookup show for a link that has expired but is not deleted yet? Answered: everything, as today, including where the link pointed. We accept that anyone with the short code can still find the destination there for those 7 days.
- Can a deleted link's short code be used again? Answered: no. Random codes make reuse very unlikely but do not rule it out, so the spec must make sure of it.
- Can anyone still look up a link's clicks after it is deleted? Answered: no, this is out of scope for now. The clicks are kept.
