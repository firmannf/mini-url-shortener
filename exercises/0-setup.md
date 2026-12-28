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
5. On GitHub, open the pull request titled **Try the approval gate**. The `approval-gate` check is waiting for you.
   1. Read **Files changed**. Do not use **Review changes** there: GitHub never lets you approve your own pull request.
   2. Go back to **Conversation**, find the waiting `human-review` check, and open its details.
   3. In the workflow run, choose **Review deployments**, tick `protected-code-review`, then **Approve and deploy**. Despite the name, nothing is deployed.
   4. The `approval-gate` check turns green. Close the pull request without merging it.

   If no check is waiting, choose **Update branch** first.

## Expected result
- `make ci` ends with `CI passed`.
- The redirect works and the localhost URL is refused.
- The pull request could not be merged until you approved it.
