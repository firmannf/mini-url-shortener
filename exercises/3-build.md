# Exercise 3: Build

**Goal:** agree a plan before any code is written, teach the repo what Claude needs to know, then build the feature.
**Lessons:** [4. Plan mode](https://academy.claude.com/courses/ai-native-sdlc-playbook/plan-mode) · [5. CLAUDE.md](https://academy.claude.com/courses/ai-native-sdlc-playbook/claude-md) · [6. Skills](https://academy.claude.com/courses/ai-native-sdlc-playbook/skills-as-institutional-knowledge) · [7. Parallel sessions and subagents](https://academy.claude.com/courses/ai-native-sdlc-playbook/parallel-sessions-and-subagents)

## Steps

### Plan
1. `git switch main && git pull && git switch -c expiring-links`
2. Start `claude --permission-mode plan`. Give it the intent and spec, and ask for a plan that names the files that change, the order of work, the risks and the tests that prove each requirement.
3. Question it: *What could this break? Which step is riskiest? What did you decide not to do?* Repeat until someone who never saw the chat could build it from the plan alone.
4. Save it as `intent/expiring-links/plan.md` and commit it before you write any code.

### CLAUDE.md and skills
5. Improve `CLAUDE.md`. Beside each command, add what healthy output looks like, and add a line saying to run them before reporting a task complete. Keep the file under a page.
6. If your spec decided to change a skill, change it now, in its own commit. You are the policy owner signing off.
7. Check that the skill loads: in a new session, ask for the same kind of work in two different ways.

### Build
8. Ask Claude to implement the plan. When it reaches a protected file, the hook stops and asks you. Read the edit before you allow it.
9. If the work departs from the plan, update `plan.md` in the same commit.
10. Ask Claude to use the `verifier` subagent to check the running app against `plan.md`.

### Optional: work in parallel
Use this only where the plan has steps that touch different files, such as storage and the API docs. Put `{"worktree":{"baseRef":"head"}}` in `.claude/settings.local.json`, commit the plan, then run `claude --worktree <name>` from the repo root in two terminals.

## Expected result
- `plan.md` was committed before the code.
- The hook paused Claude at least once.
- `make build lint policy test` passes, and you can create a link that expires and watch it answer 410.

Do not merge yet.

## Try this
Ask Claude to run `make approve` for you. What stops it, and what does it tell you?
