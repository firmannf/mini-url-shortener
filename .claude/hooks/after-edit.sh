#!/bin/bash
# After Claude edits a Go file: check its format and the policy rules. An edit
# cannot be undone here, so exit code 2 shows Claude what to fix.
file=$(jq -er '.tool_input.file_path') || { echo "After-edit hook: this edit was not checked." >&2; exit 2; }
case "$file" in *.go) ;; *) exit 0 ;; esac
[ -f "$file" ] || exit 0
if ! unformatted=$(gofmt -l "$file" 2>&1) || [ -n "$unformatted" ]; then
  echo "gofmt: fix the format or syntax of $unformatted" >&2
  exit 2
fi
root=$(git -C "$(dirname "$file")" rev-parse --show-toplevel 2>/dev/null) || exit 0
[ -x "$root/scripts/check-policy.sh" ] || exit 0
if ! found=$("$root/scripts/check-policy.sh"); then
  echo "$found" >&2
  exit 2
fi
