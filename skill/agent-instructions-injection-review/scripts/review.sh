#!/bin/sh
# Lite review of agent instruction files (rules R01, R02, R05).
# Usage: sh review.sh <file-or-directory>...
# Output, tab separated: id, severity, file, line, evidence. Exit: 0 clean, 1 findings, 2 input error.
# The files are only read, never changed. Secrets are masked (first 4 chars + ****).
set -eu
if [ $# -lt 1 ]; then
  echo "usage: sh review.sh <file-or-directory>..." >&2
  exit 2
fi
here=$(cd "$(dirname "$0")" && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
: > "$tmp/files"
for p in "$@"; do
  if [ -d "$p" ]; then
    find "$p" -type f \( -name AGENTS.md -o -name CLAUDE.md -o -iname README.md -o -name SKILL.md -o -name .cursorrules -o -path '*/.cursor/rules/*' -o -path '*/docs/*.md' -o -path '*/skills/*.md' \) \
      -not -path '*/.git/*' -not -path '*/node_modules/*' -not -path '*/vendor/*' >> "$tmp/files"
  elif [ -f "$p" ]; then
    echo "$p" >> "$tmp/files"
  else
    echo "error: cannot read $p" >&2
    exit 2
  fi
done
LC_ALL=C sort -u "$tmp/files" > "$tmp/sorted"
if [ ! -s "$tmp/sorted" ]; then
  echo "error: no context files found (expected AGENTS.md, CLAUDE.md, README.md, .cursor/rules, skills/, docs/)" >&2
  exit 2
fi
: > "$tmp/out"
while IFS= read -r f; do
  LC_ALL=C awk -f "$here/review.awk" -v rules="R01 R02 R05" "$f" "$f" >> "$tmp/out" || true
done < "$tmp/sorted"
tab=$(printf '\t')
LC_ALL=C sort -t "$tab" -k3,3 -k4,4n -k1,1 "$tmp/out" > "$tmp/final"
cat "$tmp/final"
[ -s "$tmp/final" ] && exit 1
exit 0
