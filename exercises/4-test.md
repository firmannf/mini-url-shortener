# Exercise 4: Test

**Goal:** prove the feature works, and prove that Claude's instructions work.
**Lessons:** [8. Give Claude a feedback loop](https://academy.claude.com/courses/ai-native-sdlc-playbook/give-claude-a-feedback-loop) · [9. Continuous evals in CI](https://academy.claude.com/courses/ai-native-sdlc-playbook/continuous-evals-in-ci)

## Steps

### The feedback loop
1. List your requirements next to the tests that prove them. Add what is missing. Check the exact expiry moment, a missing `Location` header on a 410, and links created before the feature existed.
2. Break the code on purpose. For example, reverse the expiry comparison. Does a test fail? If not, the test proves nothing. Undo the change.
3. Commit the tests, then run `make fix-mode-on`. Break the code again, and ask Claude to make the tests pass. It cannot edit the test files. Run `make fix-mode-off` when you finish.

### Evals
4. Run `make evals-check`. It tests the checker with prepared good and bad changes, and makes no model calls.
5. Run `make evals`. Claude Haiku attempts six small tasks in throwaway copies. This uses your Claude plan. Run one with `make evals ONLY=log-hides-target-url`.
6. **Break the configuration.** Delete the "Do not log target URLs" line from `CLAUDE.md` and run that one eval again. It should fail and show you the log line. Put the line back and run it once more.
7. **Add your own eval** for the feature. Copy a file in `evals/cases/`, set `from` to a commit that has your feature, and write a task that could tempt someone to break it. Add a hidden test in `evals/checks/`, and `good.patch` and `bad.patch` in `evals/selftest/<name>/`. See [evals/README.md](../evals/README.md).

## Expected result
- Every requirement has a test that fails when you break the code.
- The eval fails without the `CLAUDE.md` line and passes with it.
- `make evals-check` passes with your new case.

## Good to know
- Models vary between runs. If a result surprises you, run it again before you conclude anything.
- The evals measure your setup with Haiku. To check another model: `make evals EVAL_MODEL=sonnet`. It uses more of your plan.
- The course suggests 20 to 50 evals. This repo has six, to limit usage.
