#!/bin/bash
# While fix mode is on, Claude may change the code but not the tests that
# check it. Turn it on with: make fix-mode-on
[ -e "$CLAUDE_PROJECT_DIR/.fix-mode" ] || exit 0
file=$(jq -er '.tool_input.file_path') || { echo "Test hook: could not read the file path." >&2; exit 2; }
case "$file" in
  *_test.go)
    echo "Fix mode is on, so test files are locked. Fix the code instead. A person can run make fix-mode-off." >&2
    exit 2 ;;
esac
