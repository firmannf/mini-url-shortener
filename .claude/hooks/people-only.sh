#!/bin/bash
# Before Claude runs a command: block the steps that belong to a person.
jq=$(command -v jq) || { echo "People-only hook: jq is missing, so commands are blocked." >&2; exit 2; }
command=$("$jq" -er '.tool_input.command') || {
  echo "People-only hook: could not read the command, so it is blocked." >&2
  exit 2
}
block() { echo "$1" >&2; exit 2; }
has() { grep -qE "$1" <<<"$command"; }

has 'make +(-[^ ]+ +)*approve|(cmd|bin)/approve +(code|release)' &&
  block "Approvals belong to a person. Show them the change and ask them to run this in their own terminal."
has 'gh +pr +(merge|review)|pending_deployments|gh +api.*(/merge|/reviews|/environments|/protection|/rulesets|/collaborators)' &&
  block "Approvals, merges and repository protection belong to a person. Give them the link."
has 'make +([^;&|]* +)?release( |$)|deploymcp.* release( |$)' &&
  block "Release with the deploy tools (deploy-dev, deploy-staging, deploy-prod), so the release gate can check it."
has 'gh +release +(create|edit|delete)' &&
  block "GitHub releases are published by the release workflow, after a person approves it. Push a version tag instead."
has 'approvals/(code|releases)' && has '>|\b(tee|cp|mv|rm|ln|touch|sed|perl|python3?|dd|install)\b' &&
  block "Only a person may create or change approvals. Ask them to run make approve."
has '\bgit\b.*\breference\b' && ! has '\bgit +commit\b' &&
  block "The reference branch holds the exercise answers. Help the learner without reading it."
exit 0
