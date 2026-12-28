# Practise the AI-native SDLC

This repo goes with the course [The AI-native SDLC playbook](https://academy.claude.com/courses/ai-native-sdlc-playbook). You take one feature, **expiring links**, through Plan, Design, Build, Test, Deploy and Maintain.

## Before you start
1. Follow **Getting started** in the [README](README.md).
2. Install [Claude Code](https://code.claude.com/docs/en/setup) and the [GitHub CLI](https://cli.github.com), and sign in to both.
3. Run `make ci` once to check that everything works.
4. This repo is public. To keep your email out of commits, turn on **Keep my email addresses private** in your [GitHub email settings](https://github.com/settings/emails), and run `git config user.email <the no-reply address shown there>`.

Always start `claude` in the repo root. In a subfolder, the project's hooks may not load.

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

**Spoilers:** the `reference` branch has the solution, with commits labelled by stage, and explains the production problem. Open it only after you finish, or compare one stage at a time with `git show`.

## Keys, plans and admin access
Nothing here needs a paid cloud service or an API key.

| Step | Needs | Free option |
| :--- | :--- | :--- |
| Claude sessions, `make evals`, `make diagnose` | Your Claude login. They use your plan's limits | `make evals-check` makes no model calls. For the diagnosis, write the intent yourself |
| Evals in GitHub Actions | An `ANTHROPIC_API_KEY` secret, which costs money | Without it, the job says it skipped them. Run `make evals` locally |
| Approving pull requests | A second GitHub account with write access, such as a teammate's | `make approve` and `make gate` locally |
| Branch and tag protection, and the release approval | Admin on the GitHub repo. Free for public repos | `make gate` locally |
| Managed Code Review from the course | A Claude organization Owner | `/review-changes` |
| Managed settings from the course | Admin on your machine | The project hooks in `.claude/settings.json` |

## Different from the course
- Six evals, not 20 to 50, to limit usage. They run on Claude Haiku.
- Approvals and hooks run under your own account, so they are practice controls. See the [limits](approvals/README.md).
- There are two approvals before production: one for protected code and one for each version tag. GitHub publishes the release, and `make release` on your machine deploys it.
- The metrics detection script is in Go, not Python.
- Claude Design and Claude Tag are left out: there is no interface, and Claude Tag needs Slack.
