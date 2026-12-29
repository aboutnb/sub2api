#!/usr/bin/env bash
set -Eeuo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

git -C "$tmp" init -q
git -C "$tmp" config user.name test
git -C "$tmp" config user.email test@example.invalid
mkdir -p "$tmp/.github"
printf 'base\n' > "$tmp/app.txt"
git -C "$tmp" add app.txt
git -C "$tmp" commit -qm base
base="$(git -C "$tmp" rev-parse HEAD)"

git -C "$tmp" switch -qc source
printf 'reviewed\n' > "$tmp/app.txt"
git -C "$tmp" add app.txt
git -C "$tmp" commit -qm 'reviewed source'
source_head="$(git -C "$tmp" rev-parse HEAD)"

git -C "$tmp" switch -q --detach "$base"
git -C "$tmp" switch -qc upstream
printf 'upstream\n' > "$tmp/upstream.txt"
git -C "$tmp" add upstream.txt
git -C "$tmp" commit -qm upstream
upstream="$(git -C "$tmp" rev-parse HEAD)"
git -C "$tmp" update-ref refs/remotes/upstream/main "$upstream"

git -C "$tmp" switch -q --detach "$base"
printf 'reviewed\n' > "$tmp/app.txt"
cat > "$tmp/.github/aivoza-upstream-ref" <<EOF
$upstream
EOF
cat > "$tmp/.github/aivoza-snapshot" <<EOF
AIVOZA_CODE_ONLY_SNAPSHOT_V1
origin_base=$base
upstream_ref=$upstream
source_head=$source_head
EOF
git -C "$tmp" add app.txt .github/aivoza-upstream-ref .github/aivoza-snapshot
git -C "$tmp" commit -qm 'feat: reviewed code-only snapshot [aivoza-code-only-snapshot]'
printf 'ledger\n' > "$tmp/.github/aivoza-ledger"
git -C "$tmp" add .github/aivoza-ledger
git -C "$tmp" commit -qm 'chore: record snapshot [aivoza-governance]'

AIVOZA_REPO_ROOT="$tmp" bash "$ROOT/tools/check_aivoza_snapshot.sh"

mkdir -p "$tmp/docs"
printf 'not allowed\n' > "$tmp/docs/private.md"
git -C "$tmp" add docs/private.md
git -C "$tmp" commit -qm 'forbidden docs change'
if AIVOZA_REPO_ROOT="$tmp" bash "$ROOT/tools/check_aivoza_snapshot.sh" >/dev/null 2>&1; then
  printf '[FAIL] snapshot validator accepted a root docs change\n' >&2
  exit 1
fi

printf 'Aivoza code-only snapshot checks passed\n'
