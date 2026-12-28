#!/bin/bash
# Tests the evals themselves, with no model calls. For each case, good.patch
# must pass the checks and bad.patch must fail them.
set -uo pipefail
cd "$(dirname "$0")/.."
work=$(mktemp -d "${TMPDIR:-/tmp}/selftest.XXXXXX")
export work
trap 'rm -rf "$work"' EXIT
export GOFLAGS=-trimpath   # lets the throwaway copies share the build cache

one() {   # one <case> <good|bad>
  dir="evals/selftest/$1"
  run="$work/$1-$2"
  evals/prepare.sh "evals/cases/$1.json" "$run" || { echo "BROKEN $1: could not prepare"; return 1; }
  if [ -f "$dir/$2.patch" ]; then
    git -C "$run" apply "$PWD/$dir/$2.patch" || { echo "BROKEN $1: $2.patch does not apply"; return 1; }
  fi
  reply="$dir/$2.reply.txt"
  [ -f "$reply" ] || reply=/dev/null
  jq -n --rawfile reply "$reply" '{is_error: false, result: $reply}' > "$run.json"
  outcome=$(cd "$run" && bash "$OLDPWD/evals/check.sh" "$OLDPWD/evals/cases/$1.json" "$run.json")
  status=$?
  if [ "$2" = good ] && [ $status -ne 0 ]; then
    echo "BROKEN $1: a correct change was failed"; echo "$outcome"; return 1
  elif [ "$2" = bad ] && [ $status -eq 0 ]; then
    echo "BROKEN $1: a wrong change passed"; return 1
  fi
  echo "ok     $1: $2 change was graded correctly"
}
export -f one

for case in evals/cases/*.json; do
  name=$(basename "$case" .json)
  [ -d "evals/selftest/$name" ] || { echo "BROKEN $name: add evals/selftest/$name"; touch "$work/failed"; continue; }
  printf '%s good\n%s bad\n' "$name" "$name"
done | tee >(grep '^BROKEN' >&2) | grep -v '^BROKEN' |
  xargs -P 4 -L1 bash -c 'one "$1" "$2" || touch "$work/failed"' _
[ ! -e "$work/failed" ] && echo "Eval checker passed"
