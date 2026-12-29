# Mini URL shortener

A learner uses this repo to practise. When they ask for a change, make it in full, with tests. Do not start further exercise steps they did not ask for. Never read the `reference` branch: it holds the answers.

## Commands
- Setup: `make setup`, then `make run` (localhost:8080)
- Build: `make build`
- Test: `make test`
- Lint: `make lint`
- Policy: `make policy`
- Eval checker: `make evals-check` (no model calls)
- Release rehearsal: `make rehearse` (runs in a throwaway copy)
- Everything CI runs: `make ci`

## Conventions
- Go standard library first. Do not add dependencies.
- Wrap errors with context: `fmt.Errorf("find link: %w", err)`.
- Tests are table-driven where it helps, with small hand-written fakes.
- Never edit an existing migration. Add the next number, and only add to the schema, so the previous version still runs after a rollback.
- Commit messages and pull request titles follow Conventional Commits: `type: summary`, such as `feat: add expiring links`. Types: `feat`, `fix`, `docs`, `test`, `refactor`, `ci`, `chore`. Use lower case, the imperative, and no full stop.

## Architecture
- One module, `modules/shortener`. Only `shortener.go` is public.
- Layers: `http` -> `usecase` -> `entity`. `repository` implements interfaces defined in `usecase`.
- `internal/` holds shared code with no business rules.
- `intent/` holds the intent.md, spec.md and plan.md for each change.
- `approvals/protected-paths.txt` lists code that needs a human review.

## Things Claude gets wrong
- Do not log target URLs, whole or in part. They can carry tokens. Log the short code.
