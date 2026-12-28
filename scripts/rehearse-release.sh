#!/bin/bash
# Releases the previous commit and this one to a throwaway dev environment,
# checks health, rolls back, and confirms production refuses without a ticket.
set -euo pipefail
export DEPLOY_PORT_OFFSET=100   # keeps clear of your own dev, staging and prod
root=$(git rev-parse --show-toplevel)
copy=$(mktemp -d "${TMPDIR:-/tmp}/rehearsal.XXXXXX")
go build -o "$copy/deploy" "$root/cmd/deploymcp"
finish() {
  (cd "$copy/repo" 2>/dev/null && "$copy/deploy" -env dev stop) || true
  rm -rf "$copy"
}
trap finish EXIT

git clone -q --no-hardlinks "$root" "$copy/repo"
cd "$copy/repo"
new=$(git -C "$root" rev-parse HEAD)
old=$(git -C "$root" rev-parse HEAD~1)
dev() { "$copy/deploy" -env dev "$@"; }

dev release "$old" >/dev/null
dev release "$new" >/dev/null
errors=$(dev status | jq .redirect_error_rate_percent)
[ "$errors" = 0 ] || { echo "release is unhealthy: $errors% of redirects failed"; exit 1; }
dev rollback >/dev/null
live=$(curl -fsS "http://localhost:8181/-/health" | jq -r .version)
[ "$live" = "${old:0:7}" ] || { echo "rollback failed: $live is live, expected ${old:0:7}"; exit 1; }
git -c tag.gpgSign=false tag v999.0.0 "$new"   # in the throwaway copy only
for version in v999.0.0 "$new"; do
  if "$copy/deploy" -env prod release "$version" >/dev/null 2>&1; then
    echo "production accepted $version without a ticket"; exit 1
  fi
done
echo "Release rehearsal passed: released ${new:0:7}, rolled back to ${old:0:7}, production refused without a ticket"
