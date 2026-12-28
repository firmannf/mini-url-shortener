#!/bin/bash
# Usage: prepare.sh <case.json> <folder>
# Fills folder with the code the eval starts from and the Claude configuration
# under test, as a new repo with one commit and no history to look through.
set -euo pipefail
root=$(git rev-parse --show-toplevel)
from=$(jq -r .from "$1")
mkdir -p "$2"
git -C "$root" archive "$from" | tar -xf - -C "$2"
rm -rf "$2/evals" "$2/.claude" "$2/CLAUDE.md"
cp -R "$root/.claude" "$root/CLAUDE.md" "$2/"
rm -f "$2/.claude/settings.local.json"
cp "$root/scripts/check-policy.sh" "$2/scripts/"
cp "$root/approvals/protected-paths.txt" "$2/approvals/"
mkdir -p "$2/.github" && cp "$root/.github/CODEOWNERS" "$2/.github/"
cd "$2"
git init -q
git add -A
git -c user.name=evals -c user.email=evals@example.com -c commit.gpgsign=false commit -qm "start"
