# Mini URL shortener

A small Go API for practising the AI-native SDLC, based on the course [The AI-native SDLC playbook](https://academy.claude.com/courses/ai-native-sdlc-playbook). You take one feature, **expiring links**, through Plan, Design, Build, Test, Deploy and Maintain.

## Setup
You need Go 1.27 or later, Git and `jq` (`brew install jq`), on macOS or Linux. For the full experience, also [Claude Code](https://code.claude.com/docs/en/setup) signed in to your account, and the [GitHub CLI](https://cli.github.com).

```sh
git clone https://github.com/firmannf/mini-url-shortener.git
cd mini-url-shortener
make setup      # checks tools, creates the database, loads sample links
make ci         # everything CI runs; the first run is slower
make run        # http://localhost:8080
```

In another terminal: `curl -i localhost:8080/godocs1` should answer `302 Found`.

Always start `claude` in the repo root. In a subfolder, the project's hooks may not load.

This repo is public. To keep your email out of commits, use the no-reply address from your [GitHub email settings](https://github.com/settings/emails): `git config user.email <address>`.

## Order to follow
| Exercise | Stage | You finish with |
| :--- | :--- | :--- |
| [0. Setup](exercises/0-setup.md) | | A running app and a tour |
| [1. Plan](exercises/1-plan.md) | Plan | `intent.md` |
| [2. Design](exercises/2-design.md) | Design | `spec.md` |
| [3. Build](exercises/3-build.md) | Build | `plan.md` and the feature |
| [4. Test](exercises/4-test.md) | Test | Tests and an eval you trust |
| [5. Deploy](exercises/5-deploy.md) | Deploy | An approved production release |
| [6. Maintain](exercises/6-maintain.md) | Maintain | A production problem found and fixed |

**Spoilers:** the `reference` branch has the solution, one commit per stage, and explains the production problem. Open it only after you finish, or compare one stage at a time with `git show`.

## The API
| Request | Answer |
| :--- | :--- |
| `POST /links` with `{"url":"https://..."}` | 201 with the short code |
| `GET /{code}` | 302 to the URL, and one click counted |
| `GET /links/{code}` | The link and its clicks |

Only public http and https URLs are accepted. The check reads the URL text and does not look up DNS.

## Layout
| Path | What it is |
| :--- | :--- |
| `modules/shortener/` | The app's one module: `http`, `usecase`, `entity`, `repository`, `urlsafety` |
| `internal/`, `cmd/` | Shared code, the API server and the practice tools |
| `intent/` | `intent.md`, `spec.md` and `plan.md` for each change |
| `CLAUDE.md`, `.claude/` | Instructions, skills, hooks and a subagent for Claude |
| `REVIEW.md` | What a review looks for |
| `evals/` | [Tests of Claude's instructions](evals/README.md) |
| `approvals/` | [Human approvals](approvals/README.md) |
| `ops/` | [Simulated production](ops/README.md) |

Run `make` to list every command.

## Keys, plans and admin access
Nothing here needs a paid cloud service or an API key.

| Step | Needs | Free option |
| :--- | :--- | :--- |
| Claude sessions, `make evals`, `make diagnose` | Your Claude login. They use your plan's limits | `make evals-check` makes no model calls. For the diagnosis, write the intent yourself |
| Evals in GitHub Actions | An `ANTHROPIC_API_KEY` secret, which costs money | Without it, the job says it skipped them. Run `make evals` locally |
| Branch protection and the approval button | Admin on the GitHub repo. Free for public repos | `make gate` locally |
| Managed Code Review from the course | A Claude organization Owner | `/review-changes` |
| Managed settings from the course | Admin on your machine | The project hooks in `.claude/settings.json` |

## Different from the course
- Six evals, not 20 to 50, to limit usage. They run on Claude Haiku.
- Approvals and hooks run under your own account, so they are practice controls. See the [limits](approvals/README.md).
- The metrics detection script is in Go, not Python.
- Claude Design and Claude Tag are left out: there is no interface, and Claude Tag needs Slack.
