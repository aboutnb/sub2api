#!/bin/sh
set -eu

repo_root=$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)
cd "$repo_root"

check_application_security_opt() {
  file=$1
  count=$(
    awk '
      $0 == "  sub2api:" {
        in_application = 1
        next
      }
      in_application && $0 ~ /^  [A-Za-z0-9_-]+:$/ {
        in_application = 0
      }
      in_application && $0 == "    security_opt:" {
        in_security_opt = 1
        next
      }
      in_application && in_security_opt && $0 == "      - no-new-privileges:true" {
        count++
      }
      END { print count + 0 }
    ' "$file"
  )

  if [ "$count" -ne 1 ]; then
    printf '%s must enable no-new-privileges exactly once for the sub2api service\n' "$file" >&2
    exit 1
  fi
}

for compose_file in \
  deploy/docker-compose.yml \
  deploy/docker-compose.local.yml \
  deploy/docker-compose.standalone.yml \
  deploy/docker-compose.dev.yml
do
  check_application_security_opt "$compose_file"
done

for compose_file in deploy/docker-compose*.yml; do
  if grep -Eq 'CRYPTO_ADMIN_(USER_IDS|FILE)' "$compose_file"; then
    printf '%s must not forward wallet administrator environment overrides\n' "$compose_file" >&2
    exit 1
  fi

  # Mount the directory, not the file, so atomic replacements are immediately visible.
  if grep -q '^  sub2api:$' "$compose_file" && ! awk '
    /^  [A-Za-z0-9_-]+:$/ { app = ($0 == "  sub2api:") }
    /^    [A-Za-z0-9_-]+:/ { volumes = app && ($0 == "    volumes:") }
    index($0, "/run/aivoza/security") || index($0, "./security:") {
      if (!app || !volumes || $0 != "      - ./security:/run/aivoza/security:ro") exit 1
      count++
    }
    END { if (count != 1) exit 1 }
  ' "$compose_file"; then
    printf '%s must mount the wallet authorization directory once, read-only, for sub2api only\n' "$compose_file" >&2
    exit 1
  fi
done

printf 'docker compose security test passed\n'
