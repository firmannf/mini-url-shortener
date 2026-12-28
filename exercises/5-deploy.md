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
5. Run `make ci`, push, and open the pull request. CI runs, and GitHub waits for the code owner.
6. Approve it as the code owner, as you did in exercise 0, then merge it from your own account. Optional: before merging, push one more commit and watch GitHub cancel the approval.

### Release
Merging accepted the code. A version tag says "ship this", and it has its own approval.

7. Put the old version live first, so there is something to roll back to:
   ```sh
   git switch main && git pull
   git tag -a v0.1.0 -m "Before expiring links" HEAD~1
   make approve-release VERSION=v0.1.0                 # prints a ticket number
   make release ENV=staging VERSION=v0.1.0
   make release ENV=prod VERSION=v0.1.0 TICKET=CHG-0001
   ```
   Use another commit if `HEAD~1` is not the version before your feature.
8. Tag the version with your feature and push it. A pushed version tag cannot be moved or deleted, so check the commit first:
   ```sh
   git tag -a v0.2.0 -m "Expiring links"
   git show --stat v0.2.0
   git push origin v0.2.0
   ```
9. On GitHub, open **Actions**, then the **Release** run. When its checks pass, choose **Review deployments** and approve `production`. It publishes the release notes. It cannot deploy, because production is simulated on your machine.
10. Ask Claude to release `v0.2.0` to dev and check its status. Nothing stops it.
11. Ask Claude to release it to staging. The hook asks you first.
12. Rehearse the rollback: ask Claude to roll staging back and confirm which version is live. Then release again.
13. Ask Claude to release `v0.2.0` to production. The hook refuses and explains why. Run `make approve-release VERSION=v0.2.0` yourself, give Claude the ticket number, and let it finish.
14. Check that a link you create on `localhost:8083` expires.

## Expected result
- The pull request could not be merged until the code owner approved the protected code.
- Production refused a version without a tag and a ticket for that exact tag.
- `v0.2.0` is published under **Releases** on GitHub.
- You rolled staging back and forward again.

## If you are working without GitHub
Skip the pull request steps and `git push`. Run `make ci` and `make gate`, merge locally, and tag as above.
