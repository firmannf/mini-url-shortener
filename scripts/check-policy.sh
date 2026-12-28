#!/bin/bash
# Rules that must always hold. Used by the redirect-policy skill, the
# after-edit hook and CI. Prints each violation and exits 1 if there are any.
module=modules/shortener/internal
own='github.com/firmannf/mini-url-shortener/modules/shortener/internal'
cd "$(dirname "$0")/.." || exit 1
bad=0
forbid() {   # forbid <rule> <pattern> <path>...
  local rule=$1 pattern=$2
  shift 2
  if found=$(grep -rnE --include='*.go' --exclude='*_test.go' "$pattern" "$@"); then
    echo "policy: $rule"
    sed 's/^/  /' <<<"$found"
    bad=1
  fi
}

forbid "entity and usecase must not import http, repository or SQL packages" \
  "\"(net/http|database/sql|$own/(http|repository))\"" $module/entity $module/usecase
forbid "http must not import repository or SQL packages" \
  "\"(database/sql|$own/repository)\"" $module/http
forbid "redirects must be temporary: a cached 301 or 308 ignores later changes" \
  'StatusMovedPermanently|StatusPermanentRedirect|WriteHeader\((301|308)\)' modules
forbid "only http/redirect.go may send a visitor to a URL" \
  'http\.Redirect\(|"Location"' $module/http/create.go $module/http/stats.go $module/http/response.go
if ! grep -q '"Cache-Control", "no-store"' $module/http/redirect.go; then
  echo "policy: http/redirect.go must send Cache-Control: no-store"
  bad=1
fi

# GitHub reads CODEOWNERS; the hooks and release tools read protected-paths.txt.
if ! lists=$(diff <(grep -vE '^(#|$)' approvals/protected-paths.txt | sed 's|^|/|' | sort) \
  <(awk '!/^(#|$)/ {print (NF > 1 ? $1 : $1 " (no owner)")}' .github/CODEOWNERS | sort)); then
  echo "policy: .github/CODEOWNERS and approvals/protected-paths.txt must list the same paths"
  sed 's/^/  /' <<<"$lists"
  bad=1
fi

[ $bad -eq 0 ] && echo "Policy checks passed"
exit $bad
