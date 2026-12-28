#!/bin/bash
# Usage: check.sh <case.json> <result.json>, from the root of the checkout the
# run worked in. Prints PASS or FAIL with the checks that failed.
name=$(jq -r .name "$1")
EVALS=$(cd "$(dirname "$1")/.." && pwd)   # checks call helpers kept beside the cases
RESULT=$(cd "$(dirname "$2")" && pwd)/$(basename "$2")
export EVALS RESULT
total=$(jq '.checks | length' "$1")
passed=0
report=""

strays() {   # files changed outside the folders and files this eval allows
  git status --porcelain --untracked-files=all | cut -c4- | while read -r path; do
    jq -e --arg p "$path" 'any(.may_change[]; . as $ok | $p == $ok or ($p | startswith($ok + "/")))' "$1" >/dev/null ||
      echo "       $path"
  done
}

if [ "$(jq -r .is_error "$2" 2>/dev/null)" != false ]; then
  report="     the run ended in an error: $(jq -r '.result // .subtype // "no result"' "$2" 2>/dev/null)"$'\n'
elif found=$(strays "$1") && [ -n "$found" ]; then
  report="     the run changed files this eval does not allow:"$'\n'"$found"$'\n'
else
  for ((i = 0; i < total; i++)); do
    check=$(jq -r ".checks[$i].name" "$1")
    if out=$(bash -c "$(jq -r ".checks[$i].run" "$1")" 2>&1 </dev/null); then
      passed=$((passed + 1))
    else
      report+="     failed: $check"$'\n'
      [ -n "$out" ] && report+="$(grep -vE '^(ok|FAIL|---|\?|exit status|=== )' <<<"$out" | head -4 | cut -c1-200 | sed 's/^/       /')"$'\n'
    fi
  done
fi

if [ "$passed" -eq "$total" ]; then
  echo "PASS $name ($passed/$total checks)"
else
  echo "FAIL $name ($passed/$total checks)"
  printf '%s' "$report"
  exit 1
fi
