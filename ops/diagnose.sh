#!/bin/bash
# Gives the current alert to Claude with only the tools that ops/bands.yaml
# allows for its tier, and saves the diagnosis as a new intent.md.
set -euo pipefail
cd "$(dirname "$0")/.."
alert=var/envs/prod/alert.json
[ -f $alert ] || { echo "no alert to diagnose: run make watch first"; exit 1; }
if [ -n "${ANTHROPIC_API_KEY:-}" ] && [ "${ALLOW_API_KEY:-}" != 1 ]; then
  echo "ANTHROPIC_API_KEY is set, so this could bill your API account. Unset it, or set ALLOW_API_KEY=1."
  exit 1
fi
tools=$(jq -r .response.tools $alert)
folder="intent/incident-$(date -u +%Y%m%d-%H%M)"

prompt="You are the monitoring agent for this URL shortener. Diagnose this production alert:

$(cat $alert)

Evidence: var/envs/prod/readings.jsonl, var/envs/prod/app.log (large, so use Grep), var/envs/prod/state.json, and the code.
If you have the rollback tool, use it only when a release explains the breach.
Do not edit files. Your final answer is saved as intent.md, so reply with only that document,
in the format of intent/TEMPLATE.md. Add an '## Evidence' section that quotes log lines or metrics,
and an '## Action already taken' section."

answer=$(claude -p "$prompt" --model "${MODEL:-claude-haiku-5-5}" --max-turns 30 \
  --setting-sources project --strict-mcp-config --mcp-config .mcp.json \
  --permission-mode dontAsk --allowedTools "$tools")
mkdir -p "$folder"
printf '%s\n' "$answer" > "$folder/intent.md"
echo "saved $folder/intent.md. Read it critically before you act on it."
