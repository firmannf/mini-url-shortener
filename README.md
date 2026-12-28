# Mini URL shortener

A small HTTP API in Go. It turns a long URL into a short code, redirects visitors, and counts clicks. Data is stored in SQLite.

## Requirements
- Go 1.27 or later
- Git and `jq` (`brew install jq`)
- macOS or Linux

## Getting started
```sh
git clone https://github.com/firmannf/mini-url-shortener.git
cd mini-url-shortener
make setup      # checks tools, creates the database, loads sample links
make run        # http://localhost:8080
```

In another terminal:

```sh
curl -i -X POST localhost:8080/links -d '{"url":"https://go.dev/blog/"}'
curl -i localhost:8080/godocs1         # 302 to go.dev
curl -s localhost:8080/links/godocs1   # its clicks
```

## API
| Request | Answer |
| :--- | :--- |
| `POST /links` with `{"url":"https://...","expires_at":"2027-01-31T12:00:00Z"}` | 201 with the short code. `expires_at` is optional |
| `GET /{code}` | 302 to the URL, and one click counted. 410 once the link has expired |
| `GET /links/{code}` | The link and its clicks |

Only public http and https URLs are accepted. The check reads the URL text and does not look up DNS.

Errors look like `{"error":"link_not_found"}`.

## Configuration
Settings come from the environment, or from a `.env` file when you use `make`. See [.env.sample](.env.sample) for the names and defaults.

## Development
| Command | What it does |
| :--- | :--- |
| `make test` | Tests, with the race detector |
| `make lint` | Formatting, `go vet` and `staticcheck` |
| `make policy` | Layer and redirect rules |
| `make ci` | Everything a pull request must pass. The first run is slower |

Run `make` to list every command.

Changes reach `main` through a pull request. Redirect and URL safety code also needs a [human approval](approvals/README.md).

## Project layout
| Path | What it is |
| :--- | :--- |
| `cmd/` | The API server, database commands and release tools |
| `internal/` | Shared code with no business rules |
| `modules/shortener/` | The shortener module: `http`, `usecase`, `entity`, `repository`, `urlsafety` |
| `intent/` | The intent, spec and plan behind each change |
| `ops/` | [Traffic, metrics and alert rules](ops/README.md) |
| `evals/` | [Tests of Claude's instructions](evals/README.md) |
| `CLAUDE.md`, `.claude/`, `REVIEW.md` | Instructions for working with Claude Code |

## Releases
Dev, staging and production are simulated as local processes on ports 8081, 8082 and 8083.

```sh
make release ENV=dev
make status ENV=dev
make rollback ENV=dev    # once there is an earlier release
make stop
```

Merging does not release anything. Production takes a version tag from `main`, plus an approved ticket for that tag:

```sh
git tag -a v1.0.0 -m "What changed" && git push origin v1.0.0
make approve-release VERSION=v1.0.0    # a person approves, and gets a ticket number
make release ENV=prod VERSION=v1.0.0 TICKET=CHG-0001
```

Pushing the tag also starts the Release workflow on GitHub. It checks the version, waits for an approval, and publishes the release notes.

---
This repo is also a hands-on course exercise. See [COURSE.md](COURSE.md).
