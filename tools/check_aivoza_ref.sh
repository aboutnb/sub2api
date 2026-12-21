#!/usr/bin/env bash
set -euo pipefail

reject() {
  printf '[FAIL] %s\n' "$1" >&2
  exit 1
}

branch="$(git symbolic-ref --quiet --short HEAD || true)"
if [[ -n "${GITHUB_BASE_REF:-}" && "$GITHUB_BASE_REF" != main ]]; then
  reject 'Aivoza pull requests must target main'
fi

# A detached tag push must prove its identity before any branch-name fallback.
if [[ "${GITHUB_REF_TYPE:-}" == tag || "${GITHUB_REF:-}" == refs/tags/* ]]; then
  [[ "${GITHUB_ACTIONS:-}" == true && "${GITHUB_EVENT_NAME:-}" == push &&
     "${GITHUB_REF_TYPE:-}" == tag && -z "$branch" &&
     -z "${GITHUB_HEAD_REF:-}" && -z "${GITHUB_BASE_REF:-}" ]] ||
    reject 'expected a detached GitHub release tag push'
  version="$(git show HEAD:backend/cmd/server/VERSION)"
  [[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ &&
     "${GITHUB_REF_NAME:-}" == "v$version" && "${GITHUB_REF:-}" == "refs/tags/v$version" ]] ||
    reject 'release tag must match backend/cmd/server/VERSION'
  head="$(git rev-parse --verify HEAD)"
  [[ "${GITHUB_SHA:-}" == "$head" &&
     "$(git rev-parse --verify "refs/tags/v$version^{commit}")" == "$head" ]] ||
    reject 'release tag and event SHA must both resolve to HEAD'
  git merge-base --is-ancestor "$head" refs/remotes/origin/main ||
    reject 'release commit must be reachable from origin/main'
  printf '[PASS] Aivoza release tag v%s on main: %s\n' "$version" "$head"
  exit 0
fi

branch="${branch:-${GITHUB_HEAD_REF:-${GITHUB_REF_NAME:-}}}"
case "$branch" in
  main|feature/*|fix/*|sync/*|migrate/*)
    printf '[PASS] Aivoza mainline or reviewed candidate branch: %s\n' "$branch" ;;
  *) reject "expected main or feature/fix/sync/migrate candidate, got ${branch:-detached HEAD}" ;;
esac
