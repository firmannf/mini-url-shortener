#!/bin/bash
# Usage: behaves.sh <package folder> <test file in evals/checks>
# Runs a hidden test against the code Claude left, without adding the file.
overlay=$(mktemp)
trap 'rm -f "$overlay"' EXIT
jq -n --arg target "$PWD/$1/zz_eval_test.go" --arg source "$EVALS/checks/$2" \
  '{Replace: {($target): $source}}' > "$overlay"
go test -count=1 -overlay "$overlay" -run '^TestEval' "./$1"
