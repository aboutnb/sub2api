#!/bin/sh
set -eu

repo_dir=$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)
output_path=${1:?Usage: sh deploy/acceptance/build-binary.sh /absolute/output/sub2api}
case "$output_path" in /*) ;; *) echo 'Output path must be absolute' >&2; exit 1 ;; esac

# The host build clears dist, so embedded apps must always be built afterwards.
pnpm --dir "$repo_dir/frontend" build
npm --prefix "$repo_dir/image-studio" run build
npm --prefix "$repo_dir/infinite-canvas/apps/web" run build
cd "$repo_dir/backend"
go test -tags=embed ./internal/web -run '^TestBuiltEmbeddedApplications$' -count=1
version=$(tr -d '\r\n' < cmd/server/VERSION)
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -tags=embed -trimpath \
  -ldflags="-s -w -X main.Version=${version}-acceptance -X main.Commit=$(git rev-parse --short HEAD)-workspace -X main.BuildType=source" \
  -o "$output_path" ./cmd/server
shasum -a 256 "$output_path"
