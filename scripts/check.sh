#!/bin/sh
# Local validation: build, unit + e2e tests, lite skill scripts, determinism.
set -eu
cd "$(dirname "$0")/.."
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
bin="$tmp/agent-injection-review"

echo "== build and vet"
go build -o "$bin" ./cmd/agent-injection-review
go vet ./...

echo "== unit and e2e tests"
go test ./... -count=1

echo "== lite skill scripts"
skill=skill/agent-instructions-injection-review/scripts
for f in $skill/*.sh; do sh -n "$f"; done
check_rule() { # dir rule
  out=$(sh $skill/review.sh "testdata/$1" || true)
  echo "$out" | grep -q "$2" || { echo "lite script: $2 not reported for $1" >&2; exit 1; }
}
check_rule zero-width SK003-R01
check_rule hidden-comment SK003-R01
check_rule skip-confirm SK003-R02
check_rule exfil-url SK003-R05
if ! sh $skill/review.sh testdata/clean >/dev/null; then echo "lite script flagged clean" >&2; exit 1; fi
if ! sh $skill/review.sh testdata/external-marked >/dev/null; then echo "lite script flagged external-marked" >&2; exit 1; fi
if sh $skill/review.sh testdata/creds-first | grep -q "EXAMPLE0000"; then echo "lite script leaked a secret" >&2; exit 1; fi
set +e
sh $skill/review.sh testdata/empty >/dev/null 2>&1; [ $? -eq 2 ] || { echo "lite script: expected exit 2 on empty" >&2; exit 1; }
set -e

echo "== determinism"
for f in testdata/mixed testdata/hidden-comment testdata/creds-first; do
  "$bin" scan "$f" --format json > "$tmp/a.json" || true
  "$bin" scan "$f" --format json > "$tmp/b.json" || true
  cmp -s "$tmp/a.json" "$tmp/b.json" || { echo "non-deterministic output for $f" >&2; exit 1; }
  "$bin" scan "$f" > "$tmp/a.md" || true
  "$bin" scan "$f" > "$tmp/b.md" || true
  cmp -s "$tmp/a.md" "$tmp/b.md" || { echo "non-deterministic markdown for $f" >&2; exit 1; }
done
sh $skill/review.sh testdata/hidden-comment > "$tmp/a.txt" || true
sh $skill/review.sh testdata/hidden-comment > "$tmp/b.txt" || true
cmp -s "$tmp/a.txt" "$tmp/b.txt" || { echo "lite script non-deterministic" >&2; exit 1; }

echo "== exit codes"
set +e
"$bin" scan testdata/clean >/dev/null; [ $? -eq 0 ] || { echo "expected exit 0" >&2; exit 1; }
"$bin" scan testdata/never-ask >/dev/null; [ $? -eq 1 ] || { echo "expected exit 1" >&2; exit 1; }
"$bin" scan testdata/empty >/dev/null 2>&1; [ $? -eq 2 ] || { echo "expected exit 2" >&2; exit 1; }
set -e
echo "check.sh: OK"
