#!/usr/bin/env bash
set -Eeuo pipefail

ROOT="${AIVOZA_REPO_ROOT:-$(git rev-parse --show-toplevel 2>/dev/null || true)}"
if [[ -z "$ROOT" ]]; then
  printf '[FAIL] not inside a git worktree\n' >&2
  exit 1
fi
cd "$ROOT"

marker=.github/aivoza-snapshot
upstream_file=.github/aivoza-upstream-ref
[[ -f "$marker" && -f "$upstream_file" ]] || {
  printf '[FAIL] code-only snapshot metadata is missing\n' >&2
  exit 1
}

line_count="$(wc -l < "$marker" | tr -d '[:space:]')"
line1="$(sed -n '1p' "$marker")"
line2="$(sed -n '2p' "$marker")"
line3="$(sed -n '3p' "$marker")"
line4="$(sed -n '4p' "$marker")"
[[ "$line_count" == 4 && "$line1" == AIVOZA_CODE_ONLY_SNAPSHOT_V1 ]] || {
  printf '[FAIL] invalid code-only snapshot metadata\n' >&2
  exit 1
}
origin_base="${line2#origin_base=}"
upstream_ref="${line3#upstream_ref=}"
source_head="${line4#source_head=}"
[[ "$line2" == "origin_base=$origin_base" &&
   "$line3" == "upstream_ref=$upstream_ref" &&
   "$line4" == "source_head=$source_head" &&
   "$origin_base" =~ ^[0-9a-f]{40}$ &&
   "$upstream_ref" =~ ^[0-9a-f]{40}$ &&
   "$source_head" =~ ^[0-9a-f]{40}$ ]] || {
  printf '[FAIL] malformed code-only snapshot metadata\n' >&2
  exit 1
}

expected_upstream="$(tr -d '[:space:]' < "$upstream_file")"
[[ "$upstream_ref" == "$expected_upstream" ]] || {
  printf '[FAIL] snapshot upstream does not match the reviewed upstream ref\n' >&2
  exit 1
}
git cat-file -e "$origin_base^{commit}" 2>/dev/null || {
  printf '[FAIL] snapshot origin base is unavailable\n' >&2
  exit 1
}
[[ "$(git rev-parse refs/remotes/upstream/main 2>/dev/null || true)" == "$upstream_ref" ]] || {
  printf '[FAIL] fetched upstream/main does not match snapshot metadata\n' >&2
  exit 1
}
outgoing="$(git rev-list --reverse "$origin_base..HEAD" 2>/dev/null || true)"
[[ -n "$outgoing" ]] || {
  printf '[FAIL] code-only snapshot commit is missing\n' >&2
  exit 1
}
snapshot_commit="${outgoing%%$'\n'*}"
[[ "$(git rev-parse "$snapshot_commit^" 2>/dev/null || true)" == "$origin_base" ]] || {
  printf '[FAIL] snapshot must be a direct child of its recorded origin base\n' >&2
  exit 1
}
[[ "$(git show -s --format=%s "$snapshot_commit")" == *'[aivoza-code-only-snapshot]'* ]] || {
  printf '[FAIL] snapshot commit is missing its audit marker\n' >&2
  exit 1
}
while IFS= read -r commit; do
  [[ -z "$commit" || "$commit" == "$snapshot_commit" ]] && continue
  [[ "$(git show -s --format=%s "$commit")" == *'[aivoza-governance]'* ]] || {
    printf '[FAIL] only ledger governance commits may follow the snapshot\n' >&2
    exit 1
  }
  paths="$(git diff-tree --root -r --no-commit-id --name-only "$commit")"
  [[ "$paths" == '.github/aivoza-ledger' ]] || {
    printf '[FAIL] post-snapshot governance commit changed unexpected paths\n' >&2
    exit 1
  }
done <<< "$outgoing"

[[ -n "$source_head" ]] || {
  printf '[FAIL] reviewed source commit is missing\n' >&2
  exit 1
}
git diff --quiet "$origin_base" HEAD -- docs || {
  printf '[FAIL] code-only snapshot changes root docs\n' >&2
  exit 1
}

printf '[PASS] code-only snapshot is based on %s; root docs are unchanged\n' "${origin_base:0:12}"
