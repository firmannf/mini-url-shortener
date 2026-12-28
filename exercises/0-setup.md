# Exercise 0: Setup

**Goal:** run the app, meet the repo, and use the approval gate once.
**Lesson:** [1. What changes and where to start](https://academy.claude.com/courses/ai-native-sdlc-playbook/introduction)

## Steps
1. Follow **Before you start** in [COURSE.md](../COURSE.md).
2. Start the app with `make run`. In a second terminal:
   ```sh
   curl -i -X POST localhost:8080/links -d '{"url":"https://go.dev/blog/"}'
   curl -i localhost:8080/godocs1            # 302 to go.dev
   curl -s localhost:8080/links/godocs1      # clicks went up
   curl -i -X POST localhost:8080/links -d '{"url":"http://localhost/admin"}'   # 422
   ```
3. Read `intent/click-counts/`: a finished intent, spec and plan for a feature the app already has.
4. Read `approvals/protected-paths.txt`: the code a person must review.
5. On GitHub, open the pull request titled **docs: try the approval gate**. It changes protected code, so it cannot be merged yet.
   1. Sign in as the code owner named in `.github/CODEOWNERS`. A separate browser profile saves switching. GitHub never lets you approve your own pull request, so this must be a second person or account.
   2. Open **Files changed** and read the change.
   3. Choose **Review changes**, then **Approve**, and submit.
   4. The pull request can now be merged. Close it without merging.

## Expected result
- `make ci` ends with `CI passed`.
- The redirect works and the localhost URL is refused.
- The pull request could not be merged until the code owner approved it.
