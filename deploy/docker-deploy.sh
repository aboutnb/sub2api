#!/usr/bin/env bash
# Prepare a fresh Aivoza Compose directory, or validate one without starting it.
set -euo pipefail
umask 077

fail() {
    printf 'Error: %s\n' "$*" >&2
    exit 1
}

validate_image() {
    [[ "$1" =~ ^ghcr\.io/aboutnb/aivoza-sub2api@sha256:[0-9a-f]{64}$ ]] ||
        fail "Set SUB2API_IMAGE to a verified ghcr.io/aboutnb/aivoza-sub2api@sha256:<64 lowercase hex digits>."
}

check_config() {
    local dir="$1" image images
    local -a compose=(docker compose -p aivoza-preflight --env-file "$dir/.env" -f "$dir/docker-compose.yml")
    [[ -f "$dir/.env" && -f "$dir/docker-compose.yml" ]] ||
        fail "Run the check from the directory containing .env and docker-compose.yml."

    # Do not source .env: it is Compose data, not shell code.
    image=$(awk 'sub(/^SUB2API_IMAGE=/, "") { print; n++ } END { if (n != 1) exit 1 }' "$dir/.env") ||
        fail "Expected one SUB2API_IMAGE= line in .env."
    validate_image "$image"
    [[ "${SUB2API_IMAGE-$image}" == "$image" ]] ||
        fail "The exported SUB2API_IMAGE overrides .env. Unset it or use the same digest."
    if grep -Eq '^POSTGRES_PASSWORD=change_this_secure_password[[:space:]]*$' "$dir/.env"; then
        fail "Replace the example POSTGRES_PASSWORD before starting."
    fi

    "${compose[@]}" config --quiet
    images=$("${compose[@]}" config --images sub2api)
    grep -Fxq "$image" <<<"$images" || fail "Compose does not resolve to the configured Aivoza image."
    echo "Compose configuration and image reference checked. No images pulled or services started."
}

download() {
    if command -v curl >/dev/null 2>&1; then
        curl -fsSL "$1" -o "$2"
    elif command -v wget >/dev/null 2>&1; then
        wget -q "$1" -O "$2"
    else
        fail "Install curl or wget."
    fi
    [[ -s "$2" ]] || fail "Empty deployment template: $1"
}

generate_env() (
    # Pass generated values to the renderer without printing them or putting
    # them on the command line. Reject missing or duplicate template entries.
    local dir="$1" key value
    for key in POSTGRES_PASSWORD REDIS_PASSWORD JWT_SECRET TOTP_ENCRYPTION_KEY ADMIN_PASSWORD; do
        value=$(openssl rand -hex 32)
        [[ "$value" =~ ^[0-9a-f]{64}$ ]] || fail "Failed to generate $key."
        export "$key=$value"
    done
    value=$(openssl rand -hex 6)
    [[ "$value" =~ ^[0-9a-f]{12}$ ]] || fail "Failed to generate admin email."
    export ADMIN_EMAIL="admin-${value}@sub2api.local" BIND_HOST=127.0.0.1 SUB2API_IMAGE
    awk -F= '
        BEGIN {
            split("SUB2API_IMAGE BIND_HOST POSTGRES_PASSWORD REDIS_PASSWORD JWT_SECRET TOTP_ENCRYPTION_KEY ADMIN_EMAIL ADMIN_PASSWORD", keys, " ")
            for (i in keys) count[keys[i]] = 0
        }
        $1 in count { count[$1]++; print $1 "=" ENVIRON[$1]; next }
        { print }
        END { for (key in count) if (count[key] != 1) exit 1 }
    ' "$dir/.env.example" > "$dir/.env" || fail "Incompatible .env.example; check the template version."
    chmod 600 "$dir/.env"
)

if [[ $# == 1 && "$1" == --check ]]; then
    check_config .
    exit 0
fi
[[ $# == 0 ]] || fail "Usage: SUB2API_IMAGE=<verified image digest> bash docker-deploy.sh | bash docker-deploy.sh --check"
validate_image "${SUB2API_IMAGE:-}"
command -v openssl >/dev/null 2>&1 || fail "Install openssl."
for file in .env .env.example docker-compose.yml; do
    [[ ! -e "$file" && ! -L "$file" ]] || fail "$file already exists. Use an empty directory for a new installation."
done

base="https://raw.githubusercontent.com/${GITHUB_REPO:-aboutnb/sub2api}/${GITHUB_BRANCH:-main}/deploy"
stage=$(mktemp -d ./aivoza-prepare.XXXXXXXX)
trap 'rm -f "$stage/.env" "$stage/.env.example" "$stage/docker-compose.yml"; rmdir "$stage"' EXIT
download "$base/docker-compose.yml" "$stage/docker-compose.yml"
download "$base/.env.example" "$stage/.env.example"
generate_env "$stage"
check_config "$stage"

# Hard links publish the validated files without replacing any existing file.
for file in docker-compose.yml .env.example .env; do
    ln "$stage/$file" "$file"
done
echo "Prepared a new deployment. Review .env privately; it contains the initial admin credentials."
echo "After review, run: docker compose --env-file .env -f docker-compose.yml up -d --wait"
