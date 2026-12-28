# Exercise 1: Plan

**Goal:** turn an idea into `intent/expiring-links/intent.md`, in the originator's words.
**Lesson:** [2. Capture as intent.md](https://academy.claude.com/courses/ai-native-sdlc-playbook/capture-intent)

You play the originator and the product owner. The idea:

> Some links should stop working after a while, like a link to an event page or a file. People who create a link can choose when it expires. After that, visitors must not be sent on: the service answers 410 Gone. Links without an expiry keep working exactly as they do now.

## Steps
1. `git switch -c expiring-links-intent`
2. Start `claude` in the repo root. The first time, it asks whether to trust the folder and its deploy servers. Look at `.mcp.json`, then allow them.
3. Describe the idea in your own words and ask for an intent. The `write-intent` skill should load and ask you questions.
4. Think about what you have not decided yet. For example: what happens at the exact expiry moment? Can an expiry be in the past? Can it be changed later? Do visits to an expired link count as clicks? Leave what you are unsure of under **Open questions**.
5. Correct what Claude misunderstood. Check that it did not slip in a design.
6. Commit, push and open a pull request (`gh pr create`). As product owner, read it once more and merge it yourself. The merge records your decision.

## Expected result
`intent/expiring-links/intent.md` is on `main`, is under a page, and has a problem, outcome, constraints and open questions. It says nothing about tables or functions.

## Measure it
`git log --format='%ad %s' -- intent/expiring-links` shows when the intent was committed. You compare it with the spec next.
