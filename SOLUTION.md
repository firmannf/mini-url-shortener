# Reference solution

One possible solution. Yours can differ and still be right: judge it against your own spec.

Commits are labelled by stage. Compare one at a time, for example `git log --oneline main..reference` and then `git show <commit>`.

| Stage | Look at |
| :--- | :--- |
| 1. Plan | `intent/expiring-links/intent.md` |
| 2. Design | `intent/expiring-links/spec.md`, especially the areas of concern |
| 3. Build | `plan.md`, `CLAUDE.md`, the `api-conventions` skill, `Link.Expired` |
| 4. Test | `usecase/redirect_test.go`, `expiry_test.go`, `evals/cases/stats-show-expired.json` |
| 5. Deploy | The record in `approvals/code/`. In your own repo you also have the `v0.1.0` and `v0.2.0` tags |
| 6. Maintain | `intent/incident-redirect-errors/`, the tests, the fix, `evals/cases/referrer-without-query.json` |

The approval records on this branch are marked "not a human review". They only let the branch run through the release tools.

## The planted problem
**Symptom:** about 5% of production redirects answer 500.

**Cause:** the `clicks` table refuses a referrer longer than 200 characters (`migrations/002`), and `usecase/redirect.go` treated a failed click as a failed redirect. Production traffic includes a newsletter whose tracking parameters make the `Referer` header about 275 characters long.

**Why nothing caught it earlier:** no test sent a long `Referer`, and the smoke traffic that `make status` sends has none either. It was there from the first commit, so rolling back does not help.

**Fix, in two parts:**
1. The cause: shorten the referrer before storing it.
2. The design flaw: a click that cannot be stored is logged and the visitor is still redirected. Without this part, the next surprise in click storage takes redirects down again.

Fixing only the first part turns the alert off and leaves the weakness. Fixing only the second hides the lost clicks.

**A good follow-up:** add a long referrer to `ops/traffic/smoke.json`, so staging would have caught it.
