#!/bin/sh
set -eu
umask 077
cd "$(dirname "$0")"
if [ -e .env ]; then
    printf '%s\n' 'Existing .env preserved; no credentials changed.'
    exit 0
fi
case "${1:-}" in
    sha256:*) image="$1" ;;
    *) printf '%s\n' 'Pass the verified Docker image ID (sha256:...).' >&2; exit 1 ;;
esac
docker image inspect "$image" >/dev/null
{
    printf 'AIVOZA_TEST_IMAGE=%s\n' "$image"
    printf 'POSTGRES_PASSWORD=%s\n' "$(openssl rand -hex 24)"
    printf 'ADMIN_PASSWORD=%s\n' "$(openssl rand -hex 24)"
    printf 'JWT_SECRET=%s\n' "$(openssl rand -hex 32)"
    printf 'TOTP_ENCRYPTION_KEY=%s\n' "$(openssl rand -hex 32)"
} > .env
printf '%s\n' 'Created private test-only .env; credentials are not printed.'
