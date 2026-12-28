#!/bin/bash
# Before Claude edits a file: ask a person if the file is protected, and never
# let Claude write an approval record.
jq=$(command -v jq) || { echo "Protected code hook: jq is missing, so edits are blocked." >&2; exit 2; }
file=$("$jq" -er '.tool_input.file_path // .tool_input.notebook_path') || {
  echo "Protected code hook: could not read the file path, so this edit is blocked." >&2
  exit 2
}
decide() {   # decide <ask|deny> <reason>
  "$jq" -n --arg decision "$1" --arg reason "$2" '{hookSpecificOutput: {
    hookEventName: "PreToolUse", permissionDecision: $decision, permissionDecisionReason: $reason}}'
  exit 0
}

case "$file" in
  */approvals/code/* | */approvals/releases/*)
    decide deny "Only a person may create approvals. Ask them to run make approve or make approve-release." ;;
esac

list="$CLAUDE_PROJECT_DIR/approvals/protected-paths.txt"
[ -r "$list" ] || { echo "Protected code hook: $list is missing, so edits are blocked." >&2; exit 2; }
while read -r path; do
  case "$path" in '' | '#'*) continue ;; esac
  case "/$file" in
    */"$path" | */"${path%/}"/*)
      decide ask "$path is protected code. Approve this edit only after reading it. It also needs make approve before it can ship." ;;
  esac
done < "$list"
exit 0
