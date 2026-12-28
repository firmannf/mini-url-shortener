# Exercise 5: Deploy

**Goal:** get the change reviewed, approved and released, with a person deciding at each gate.
**Lessons:** [10. AI in the PR review loop](https://academy.claude.com/courses/ai-native-sdlc-playbook/ai-in-the-pr-review-loop) · [11. Hooks as approval gates](https://academy.claude.com/courses/ai-native-sdlc-playbook/hooks-as-approval-gates) · [12. CI/CD integration and deployment](https://academy.claude.com/courses/ai-native-sdlc-playbook/ci-cd-integration-and-deployment)

## Steps

### Review
1. In a new Claude session on your branch, run `/review-changes`. It follows `REVIEW.md` and your spec and plan.
2. Judge each finding: fix it, or say why not. If the same mistake appears twice, add it to `CLAUDE.md`.

### Approve
3. Try `make gate`. It refuses, because the protected code changed.
4. In your own terminal, run `make approve`. Read the diff properly, then approve it. Commit the new file in `approvals/code/`.
5. Run `make ci`, push, and open the pull request. CI runs, and `approval-gate` waits.
6. Approve it on GitHub as you did in exercise 0, then merge. Optional: first push one more commit, and watch the gate ask again.

### Release
7. Put the old version live first, so there is something to roll back to. A ticket covers one version only:
   ```sh
   git switch main && git pull
   make release ENV=staging VERSION=HEAD~1
   make approve-release VERSION=HEAD~1                 # prints a ticket number
   make release ENV=prod VERSION=HEAD~1 TICKET=CHG-0001
   ```
   Use another commit if `HEAD~1` is not the version before your feature.
8. Ask Claude to release the current commit to dev and check its status. Nothing stops it.
9. Ask Claude to release it to staging. The hook asks you first.
10. Rehearse the rollback: ask Claude to roll staging back and confirm which version is live. Then release again.
11. Ask Claude to release it to production. The hook refuses and explains why. Run `make approve-release` yourself, give Claude the ticket number, and let it finish.
12. Check that a link you create on `localhost:8083` expires.

## Expected result
- The pull request could not be merged until you approved the protected code.
- Production refused the release without a ticket for that exact version.
- You rolled staging back and forward again.

## If you are working without GitHub
Skip the pull request steps. Run `make ci` and `make gate`, then merge locally.
