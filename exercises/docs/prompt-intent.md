/write-intent help me write an intent.md for expiring links in this mini-url-shortener project.

The problem: links never expire, so old links work forever and stay in the database forever. This matters for three reasons:
- Security: Anonymous or free shorteners often set short lifetimes so spammers and phishing campaigns can't rely on permanent redirects.
- Product control: Creator expire links after promos, invites, or time-boxed shares so stale or sensitive destinations stop resolving.
- Storage hygiene: clears out dead mappings so databases don't grow forever.

For each question, give your recommended answer and why. If I'm not sure, don't decide for me and record it under Open questions.

Cover at least:
- who sets the expiry, and whether there is a default
- what a visitor sees when they open an expired link
- whether expired links are deleted, and when
- what happens to links that already exist
- what is out of scope, and how we will know it worked

Keep to what should happen and why, not how to build it: no tables, functions or background jobs.

When every topic is either decided or recorded as an open question, summarise my decisions and the open questions, and ask me to confirm. Then write intent/expiring-links/intent.md, following the template, in my own words and under a page. Put how we will know it worked under Proposed outcome.

Stop there: no spec, plan or code.