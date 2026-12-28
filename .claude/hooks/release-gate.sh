#!/bin/bash
# Release gate. dev: allow. staging: ask. prod: approved code and an approved
# change ticket for this version tag, or deny. The deploy tool checks again.
jq=$(command -v jq) || { echo "Release gate: jq is missing, so this release is blocked." >&2; exit 2; }
input=$(cat)
tool=$("$jq" -er '.tool_name' <<<"$input") || { echo "Release gate: unreadable input." >&2; exit 2; }
version=$("$jq" -r '.tool_input.version // empty' <<<"$input")
ticket=$("$jq" -r '.tool_input.ticket // empty' <<<"$input")
decide() {   # decide <allow|ask|deny> <reason>
  "$jq" -n --arg decision "$1" --arg reason "$2" '{hookSpecificOutput: {
    hookEventName: "PreToolUse", permissionDecision: $decision, permissionDecisionReason: $reason}}'
  exit 0
}
cd "$CLAUDE_PROJECT_DIR" || exit 2

case "$tool" in
  mcp__deploy-dev__release)
    decide allow "dev needs no approval" ;;
  mcp__deploy-staging__release)
    decide ask "This ships $version to staging. Approve only if you own this release." ;;
  mcp__deploy-prod__release)
    [[ "$version" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] || decide deny "Production releases name a version tag such as v1.0.0, not a commit."
    [ -n "$ticket" ] || decide deny "Production needs an approved change ticket. A person must run: make approve-release VERSION=$version"
    if result=$(go run ./cmd/approve check -version "$version" -ticket "$ticket" 2>&1); then
      decide allow "$result"
    fi
    decide deny "$result" ;;
  *)
    decide deny "No release rule for $tool. Add one to release-gate.sh first." ;;
esac
