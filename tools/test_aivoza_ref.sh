#!/usr/bin/env bash
set -euo pipefail

# Exercise real Git ref resolution, without moving HEAD or tagging the checkout.
gate="$PWD/tools/check_aivoza_ref.sh"
version="$(git show HEAD:backend/cmd/server/VERSION)"
tag="v$version"
head="$(git rev-parse HEAD)"
main="$head"
if git show-ref --quiet --verify "refs/tags/$tag"; then
  head="$(git rev-parse "refs/tags/$tag^{commit}")"
  main="$(git rev-parse --verify refs/remotes/origin/main)"
  git merge-base --is-ancestor "$head" "$main"
  printf 'Checking published %s at %s\n' "$tag" "$head"
fi
parent="$(git rev-parse "$head^")"
objects="$(git rev-parse --path-format=absolute --git-path objects)"
fixture="$(mktemp -d)"
trap 'rm -rf -- "$fixture"' EXIT
git init --quiet --bare "$fixture"
export GIT_DIR="$fixture" GIT_ALTERNATE_OBJECT_DIRECTORIES="$objects"
git update-ref --no-deref HEAD "$head"
export GITHUB_ACTIONS=true GITHUB_EVENT_NAME=push GITHUB_REF_TYPE=tag
export GITHUB_REF="refs/tags/$tag" GITHUB_REF_NAME="$tag" GITHUB_SHA="$head"
unset GITHUB_HEAD_REF GITHUB_BASE_REF

expect() {
  local expected="$1" label="$2" result=pass output
  shift 2
  output="$(env "$@" bash "$gate" 2>&1)" || result=fail
  if [[ "$result" != "$expected" ]]; then
    printf 'Unexpected %s: %s: %s\n' "$result" "$label" "$output" >&2
    exit 1
  fi
  printf '[PASS] %s\n' "$label"
}

git -c user.name=CI -c user.email=ci@example.invalid tag --no-sign -a -m test "$tag" "$head"
expect fail 'missing origin/main'
git update-ref refs/remotes/origin/main "$main"
expect pass 'annotated release tag peels to HEAD'
git update-ref "refs/tags/$tag" "$head"
expect pass 'lightweight release tag matches main'
expect fail 'wrong event SHA' GITHUB_SHA="$parent"
expect fail 'wrong full ref' GITHUB_REF=refs/heads/main
expect fail 'non-push tag event' GITHUB_EVENT_NAME=pull_request
expect fail 'tag without GitHub context' GITHUB_ACTIONS=false
expect fail 'tag with PR context' GITHUB_HEAD_REF=fix/example GITHUB_BASE_REF=main
expect fail 'tag named like an allowed branch' GITHUB_REF=refs/tags/main GITHUB_REF_NAME=main
other="v${version}0"
git update-ref "refs/tags/$other" "$head"
expect fail 'tag mismatches VERSION' GITHUB_REF="refs/tags/$other" GITHUB_REF_NAME="$other"
git update-ref "refs/tags/$tag" "$parent"
expect fail 'tag points elsewhere'
git update-ref -d "refs/tags/$tag" "$parent"
expect fail 'missing tag'
git update-ref "refs/tags/$tag" "$head"
git update-ref refs/remotes/origin/main "$parent"
expect fail 'release outside main'
unset GITHUB_REF_TYPE GITHUB_REF GITHUB_REF_NAME
expect fail 'unidentified detached HEAD'
expect pass 'main checkout' GITHUB_REF_NAME=main
expect fail 'version-shaped branch' GITHUB_REF_NAME="$tag"
expect pass 'candidate PR' GITHUB_HEAD_REF=fix/example GITHUB_BASE_REF=main
expect fail 'PR targeting another branch' GITHUB_HEAD_REF=fix/example GITHUB_BASE_REF=other
