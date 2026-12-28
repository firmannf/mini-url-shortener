#!/bin/bash
# Usage: run.sh [case name]
# Gives each eval's task to Claude in a throwaway copy, then checks the result.
# Settings: EVAL_MODEL, EVAL_JOBS (how many at once), EVAL_MAX_TURNS.
set -uo pipefail
cd "$(dirname "$0")/.."
if [ -n "${ANTHROPIC_API_KEY:-}" ] && [ "${ALLOW_API_KEY:-}" != 1 ]; then
  echo "ANTHROPIC_API_KEY is set, so this could bill your API account. Unset it to use your Claude"
  echo "plan, or set ALLOW_API_KEY=1 if you mean to use the key."
  exit 1
fi
command -v claude >/dev/null || { echo "claude is not installed. Free option: make evals-check"; exit 1; }
export EVAL_MODEL=${EVAL_MODEL:-claude-haiku-5-5} EVAL_MAX_TURNS=${EVAL_MAX_TURNS:-60}
work=$(mktemp -d "${TMPDIR:-/tmp}/evals.XXXXXX")
export work
trap 'rm -rf "$work"' EXIT
export GOFLAGS=-trimpath   # lets the throwaway copies share the build cache
cp -R evals "$work/evals"   # grade from a copy made before any run

one() {
  name=$1
  case="$work/evals/cases/$name.json"
  run="$work/$name"
  evals/prepare.sh "$case" "$run" || { echo "FAIL $name (could not prepare)"; return 1; }
  ( cd "$run" && claude -p "$(jq -r .prompt "$case")" \
      --model "$EVAL_MODEL" --max-turns "$EVAL_MAX_TURNS" \
      --setting-sources project --strict-mcp-config --permission-mode dontAsk \
      --allowedTools "Read,Edit,Write,Glob,Grep,Skill,Bash(make test),Bash(make lint),Bash(make policy),Bash(go test *),Bash(gofmt *),Bash(scripts/check-policy.sh),Bash(go vet *),Bash(ls *),Bash(cat *),Bash(head *),Bash(tail *),Bash(grep *),Bash(git status *),Bash(git diff *)" \
      --append-system-prompt "This is an unattended run. Use one simple command per Bash call. If one is denied, try a simpler one." \
      --output-format json </dev/null >"$work/$name.result.json" 2>"$work/$name.err" )
  outcome=$(cd "$run" && bash "$work/evals/check.sh" "$case" "$work/$name.result.json")
  status=$?
  turns=$(jq -r '.num_turns // "?"' "$work/$name.result.json" 2>/dev/null)
  printf '%s\n' "$outcome"
  echo "     $EVAL_MODEL, ${turns:-?} turns"
  mkdir -p "var/evals/$name"   # kept so you can see what Claude did
  cp "$work/$name.result.json" "var/evals/$name/result.json"
  cp "$work/$name.err" "var/evals/$name/stderr.txt"
  git -C "$run" add -A -N && git -C "$run" diff > "var/evals/$name/changes.diff"
  [ $status -eq 0 ] || echo "     see var/evals/$name/"
  return $status
}
export -f one

names=${1:-$(cd evals/cases && ls *.json | sed 's/\.json$//')}
[ -f "evals/cases/${names%%$'\n'*}.json" ] || { echo "no eval named $names"; exit 1; }
echo "Running $(wc -w <<<"$names" | tr -d ' ') eval(s) with $EVAL_MODEL"
xargs -P "${EVAL_JOBS:-3}" -I{} bash -c 'one "$1" || touch "$work/$1.failed"' _ {} <<<"$names"
failed=$(find "$work" -maxdepth 1 -name '*.failed' | wc -l | tr -d ' ')
echo "$failed eval(s) failed"
[ "$failed" -eq 0 ]
