---
name: redirect-policy
description: Security policy for redirects and target URLs. Use when changing how links are created, validated, looked up or redirected.
---
# Redirect policy

Owner: security.

1. Every stored target URL passes `urlsafety.Check` first. There is no other way in.
2. Redirects are temporary (302) and send `Cache-Control: no-store`, so a later change to a link takes effect at once.
3. A response that is not a redirect never carries a `Location` header or the target URL. One exception, for the target URL only: the answer to creating a link, and the lookup (`GET /links/{code}`) of a link that has not expired, may show it. The lookup of an expired link never does.
4. Only `http/redirect.go` sends visitors to a URL.
5. The files in `approvals/protected-paths.txt` need a human review. Say which of them you want to change, and why, before you edit them.

Run `scripts/check-policy.sh` and include its output in your summary. It checks rules 2 and 4 and the layer rules; the others need care.
