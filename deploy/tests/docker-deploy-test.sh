#!/bin/bash
set -euo pipefail

DEPLOY=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT
IMAGE="ghcr.io/aboutnb/aivoza-sub2api@sha256:$(printf 'a%.0s' {1..64})"
export DEPLOY TMP IMAGE
unset SUB2API_IMAGE

# Supply the actual repository templates, but never contact GitHub or Docker.
curl() {
    local src='' dest=''
    while (( $# )); do
        case "$1" in
            */docker-compose.yml|*/.env.example) src="${1##*/}" ;;
            -o|--output) shift; dest="$1" ;;
        esac
        shift
    done
    [[ -n "$src" && -n "$dest" ]] || return 1
    cp "$DEPLOY/$src" "$dest"
}
docker() {
    case "$*" in
        "compose "*"config --quiet") touch "$TMP/checked" ;;
        "compose "*"config --images sub2api") printf '%s\n' "${RESOLVED_IMAGE:-$IMAGE}" ;;
        *) return 1 ;;
    esac
}
wget() { return 1; }
export -f curl docker wget
bash -c 'declare -F curl docker wget' >/dev/null

run() { bash "$DEPLOY/docker-deploy.sh" "$@" >"$TMP/log" 2>&1 </dev/null; }
reject() {
    if run "$@"; then
        echo "Unexpected deployment success in $PWD" >&2
        exit 1
    fi
}

mkdir "$TMP/new"
cd "$TMP/new"
reject
for bad in "${IMAGE%:*}:<verified-digest>" "${IMAGE%@*}:latest" "${IMAGE%?}" "${IMAGE/aboutnb/other}"; do
    SUB2API_IMAGE="$bad" reject
done
[[ ! -e .env && ! -e docker-compose.yml ]]
for file in .env .env.example docker-compose.yml; do
    printf 'preserve\n' >"$file"
    SUB2API_IMAGE="$IMAGE" reject
    [[ $(<"$file") == preserve ]]
    rm "$file"
done

RESOLVED_IMAGE=wrong SUB2API_IMAGE="$IMAGE" reject
[[ ! -e .env && ! -e .env.example && ! -e docker-compose.yml ]]
SUB2API_IMAGE="$IMAGE" run
[[ -n $(find .env -perm 0600) ]]
grep -Fxq "SUB2API_IMAGE=$IMAGE" .env
grep -Fxq 'BIND_HOST=127.0.0.1' .env
for key in ADMIN_PASSWORD JWT_SECRET TOTP_ENCRYPTION_KEY POSTGRES_PASSWORD REDIS_PASSWORD; do
    value=$(sed -n "s/^$key=//p" .env)
    [[ -n "$value" && "$value" != change_this_secure_password ]]
    if grep -Fq -- "$value" "$TMP/log"; then
        echo "$key leaked into output" >&2
        exit 1
    fi
done

rm -f "$TMP/checked"
before=$(cksum .env docker-compose.yml)
run --check
[[ -f "$TMP/checked" ]]
SUB2API_IMAGE="${IMAGE%?}b" reject --check
[[ $(cksum .env docker-compose.yml) == "$before" ]]
printf 'SUB2API_IMAGE=invalid\n' >.env
reject --check
echo "Docker deployment preparation checks passed"
