#!/bin/bash
# Checks the tools this project needs.
missing=0
need() {
  if command -v "$1" >/dev/null; then
    printf '  ok       %s\n' "$1"
  else
    printf '  MISSING  %-8s %s\n' "$1" "$2"
    [ "$3" = optional ] || missing=1
  fi
}
need go     "install Go 1.27 or later from https://go.dev/dl"
need git    "install Git"
need jq     "the hooks and evals need it: brew install jq"
need curl   "used to check releases"
need claude "needed for the Claude steps: https://code.claude.com/docs/en/setup" optional
need gh     "needed for the GitHub steps: https://cli.github.com" optional
exit $missing
