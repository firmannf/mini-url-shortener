# Evals

An eval gives Claude a small task under this repo's `CLAUDE.md`, skills and hooks, then checks what it did with plain scripts.

| Path | What it is |
| :--- | :--- |
| `cases/` | The task, the commit it starts from, the folders it may change, and the checks |
| `checks/` | Hidden Go tests that check behavior. Claude never sees them |
| `selftest/` | For each case, a change that must pass and one that must fail |
| `run.sh` | `make evals`: runs the tasks with Claude |
| `selftest.sh` | `make evals-check`: tests the checks, with no model calls |

## Add a case
1. Write `cases/<name>.json`. `name` must match the file name.
2. Set `from` to a commit or tag. Most cases use the tag `eval-base`, the starting app without the feature.
3. Add a hidden test to `checks/` as `<something>_test.go.txt`, with a function that starts with `TestEval`.
4. Add `selftest/<name>/good.patch` and `bad.patch`: make each change in a scratch checkout of `from`, and save `git diff`. Use `git add -N .` first so new files are included.
5. Run `make evals-check`, then `make evals ONLY=<name>`.

## Limits
Each run works in a throwaway copy with a short list of allowed tools. That is tidy, not a sandbox: `make test` runs whatever code Claude wrote.
