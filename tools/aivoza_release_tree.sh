#!/usr/bin/env bash
# Run from the repository root. Output is empty only for a publishable tree.
set -euo pipefail
git status --porcelain=v1 --untracked-files=all -- . ':(top,exclude)docs'
# Legal Markdown is compiled into the frontend. It must match the GitHub checkout.
git status --porcelain=v1 --untracked-files=all -- docs/legal
git diff --cached --no-renames --name-only -- docs
if [[ $# == 1 ]]; then
  # Include merges and reverted intermediate edits, not just the final tree diff.
  git rev-list "$1..HEAD" |
    git diff-tree --stdin --root -m -r --no-renames --no-commit-id --name-only -- docs
fi
