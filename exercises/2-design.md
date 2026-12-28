# Exercise 2: Design

**Goal:** turn the accepted intent into `spec.md`, and settle every flagged concern before any code exists.
**Lesson:** [3. Requirements and design](https://academy.claude.com/courses/ai-native-sdlc-playbook/requirements-and-design)

## Steps
1. `git switch main && git pull && git switch -c expiring-links-spec`
2. In a new Claude session, run `/write-spec intent/expiring-links`.
3. Read **Areas of concern** first. At least one skill contradicts your intent. If the spec does not flag it, ask: *"Which rules in our skills does this intent break?"*
4. Decide each concern as the policy owner would, and have Claude record the decision and the reason. A decision may mean that a skill has to change. Write that down; you make the change in exercise 3.
5. Check every requirement: could you write a test for it? Do the open questions have answers?
6. Commit, open a pull request, review it as product owner, and merge it.

## Expected result
`spec.md` sits beside `intent.md`, with numbered requirements that cover:
- creating a link with and without an expiry, and refusing a bad expiry
- 410 Gone with no `Location` header, including at the exact expiry moment
- links without an expiry

It names the protected files the change will touch, and every concern has a decision.

## Measure it
Compare the commit times of `intent.md` and `spec.md`. Later, count the commits to `spec.md` made after `plan.md`: those are rework.
