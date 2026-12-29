#!/usr/bin/env bash
# Linux production only. Run the checksum-verified handoff from tools/release_51.py.
set -Eeuo pipefail
umask 077
action=${1:-status}
trap 'printf "STOP: %s line %s. Inspect status before retrying.\n" "$action" "$LINENO" >&2' ERR
die() { printf 'STOP: %s\n' "$*" >&2; exit 1; }
[[ $EUID == 0 && $0 =~ ^state/release-([0-9a-f]{12})\.sh$ ]] || die 'Expected root in the 51 deploy directory'
short=${BASH_REMATCH[1]}
cd /root/aivoza-deploy
exec 9>state/release-51.lock
flock -n 9 || die 'Another release is in progress'
bg=bluegreen-wallet-v1.py
cfg=caddy/etc/Caddyfile
s=state/aivoza-$short.json
meta=state/release-$short.meta
next=aivoza-app-next-$short
public=https://aivoza.com
test "$(sha256sum "$bg" | cut -d' ' -f1)" = 078e03f2693a08649a08216035ab3f13bce436467436a6db4d313d271433dbe5
echo "Host: $(hostname -s)  Target: $short  Working directory: $PWD"
echo "Status: bash $0 status"

idof() { docker inspect -f '{{.Id}}' "$1"; }
ok() { test "$(docker inspect -f '{{.State.Health.Status}}' "$1")" = healthy; }
healthy() {
    curl -fsS --max-time 8 "$1/health" | jq -e '.status=="ok"' >/dev/null
}
boot() {
    curl -fsSI --max-time 8 "$1/health" | tr -d '\r' | awk 'tolower($1)=="x-sub2api-boot-id:" {print $2}'
}
version() {
    curl -fsS --max-time 25 "$1/api/v1/settings/public" | jq -er --arg v "$2" '.data.version | select(.==$v)'
}
routes() {
    test "$(awk '$1=="reverse_proxy" && $2 ~ /:8080$/ {print $2}' "$cfg")" = "$(printf '%s:8080\n%s:8080' "$1" "$1")"
}
checkdb() {
    docker exec aivoza-postgres psql -X -v ON_ERROR_STOP=1 -U sub2api -d sub2api -Atc \
        "SELECT count(*),count(*) FILTER (WHERE filename IN ('253_group_image_price_8k.sql','253_help_api_probe.sql')) FROM schema_migrations" |
        awk -F'|' -v min="$1" '$1>=min && $2==2 {print $1; ok=1} END{exit !ok}'
}
oldlive() {
    ok aivoza-app
    test "$(idof aivoza-app)" = "$(jq -er '.new_id' "$prior")"
    test "$(docker inspect -f '{{.Config.Image}}' aivoza-app)" = "$old"
    routes "aivoza-$previous"
    healthy "$oldurl"
    version "$oldurl" "$oldversion"
    oldboot=$(boot "$oldurl")
    test -n "$oldboot"
    test "$(boot "$public")" = "$oldboot"
}
backups() (
    cd "$b"
    test "$(stat -c '%u:%a' .)" = 0:700
    test "$(wc -l <SHA256SUMS)" -eq 5
    for f in containers.json deploy-config.tgz app-mihomo.tgz redis-snapshot.tgz database.json
    do
        test -s "$f"
        test "$(stat -c '%u:%a' "$f")" = 0:600
        test "$(awk -v f="$f" '$2==f{n++}END{print n+0}' SHA256SUMS)" = 1
    done
    sha256sum -c SHA256SUMS
)
dependencies() {
    for n in aivoza-postgres aivoza-redis aivoza-mihomo aivoza-gm aivoza-caddy
    do
        test "$(docker inspect -f '{{.State.StartedAt}}' "$n")" = "$(jq -er --arg n "$n" '.dependencies[$n]' "$s")"
        test "$(docker inspect -f '{{.State.Running}}' "$n")" = true
    done
}
validate() {
    jq -e --arg rev "$sha" --arg ref "$ref" --arg old "$old" --arg p "$1" --argjson port "$port" \
        '.profile=="aivoza" and .phase==$p and .revision==$rev and .new_image==$ref and .old_image==$old and .port==$port and .alias==("aivoza-"+$rev[0:12])' "$s" >/dev/null
    test "$(jq -er '.old_id' "$s")" = "$(jq -er '.new_id' "$prior")"
    test "$(jq -er '.new_id' "$s")" = "$(idof "$2")"
    test "$(docker inspect -f '{{.Config.Image}}' "$2")" = "$ref"
    test "$(docker inspect -f '{{index .Config.Labels "org.opencontainers.image.revision"}}' "$2")" = "$sha"
    test "$(docker inspect -f '{{index .Config.Labels "org.opencontainers.image.version"}}' "$2")" = "$target"
    ok "$2"
    echo "Validated candidate identity and health: $2"
    healthy "$url"
    version "$url" "$target"
    dependencies
    checkdb "$migrations"
}
smoke() {
    echo "Smoke testing: $1"
    healthy "$1"
    version "$1" "$target"
    for path in / /login /image-studio-app/ /infinite-canvas-app/ /api/v1/auth/me /v1/models
    do
        case "$path" in
            /api/v1/auth/me|/v1/models) expected=401 ;;
            *) expected=200 ;;
        esac
        code=$(curl -sS -o /dev/null -w '%{http_code}' --max-time 30 "$1$path")
        printf "%s%s %s\n" "$1" "$path" "$code"
        test "$code" = "$expected"
    done
}
config_matches_backup() {
    for file in .env app.env "$cfg" "$bg"; do
        if ! tar -xOzf "$b/deploy-config.tgz" "$file" | cmp -s - "$file"; then
            die "Deployment config changed or missing from backup: $file"
        fi
    done
}
ready() {
    oldlive
    validate ready "$next"
    smoke "$url"
    newboot=$(boot "$url")
    test -n "$newboot"
    test "$newboot" != "$oldboot"
    config_matches_backup
    printf 'READY %s (%s) -> %s (%s) port=%s\n' "$previous" "$oldversion" "$short" "$target" "$port"
}
verified() {
    validate promoted aivoza-app
    routes "aivoza-$short"
    rb=$(jq -er '.rollback_container' "$s")
    test "$(idof "$rb")" = "$(jq -er '.old_id' "$s")"
    ok "$rb"
    healthy "$oldurl"
    version "$oldurl" "$oldversion"
    grep -Fqx "SUB2API_IMAGE=$ref" .env
    grep -Fqx "SERVER_PORT=$port" .env
    smoke "$public"
    current=$(boot "$url")
    test -n "$current"
    test "$current" = "$(boot "$public")"
    for i in 1 2 3 4 5
    do
        healthy "$public"
    done
    printf 'LIVE_OK %s boot=%s rollback=%s\n' "$sha" "$current" "$rb"
}

snapshot() (
    test "$(idof "$stale")" = "$(jq -er '.old_id' "$prior")"
    echo "Backup: $b"
    docker inspect aivoza-app "$stale" >"$b/containers.json"
    jq -e --arg id "$(idof aivoza-app)" --arg stale "$(idof "$stale")" \
        '.[0].Id==$id and .[1].Id==$stale and
         (.[0].Config.Env | any(test("^JWT_SECRET=.+"))) and
         (.[0].Config.Env | any(test("^TOTP_ENCRYPTION_KEY=.+")))' "$b/containers.json" >/dev/null
    tar -czf "$b/deploy-config.tgz" .env app.env state caddy/etc "$bg"
    /usr/local/sbin/aivoza-backup-51 release >"$b/database.json"
    check_snapshot
    echo S3_HEAD_AND_PG_INCR_OK
    w=$(mktemp -d "$b/check.XXXXXXXX")
    trap 'rm -rf -- "$w"' EXIT
    src=/root/aivoza-data/redis
    mkdir "$w/redis-snap"
    cp -r "$src/appendonlydir" "$src/dump.rdb" "$w/redis-snap/"
    cmp "$src/appendonlydir/appendonly.aof.manifest" "$w/redis-snap/appendonlydir/appendonly.aof.manifest"
    docker run --rm --network none --read-only --tmpfs /data -v "$w/redis-snap:/snap:ro" \
        --entrypoint sh "$(docker inspect -f '{{.Image}}' aivoza-redis)" -ec '
            cp -r /snap/appendonlydir /data/
            cd /data/appendonlydir
            redis-check-aof appendonly.aof.manifest >/dev/null
            redis-check-rdb /snap/dump.rdb >/dev/null'
    tar -czf "$w/redis-snapshot.tgz" -C "$w/redis-snap" appendonlydir dump.rdb
    cp -a /root/aivoza-data/app "$w/app"
    tar -czf "$w/app-mihomo.tgz" -C "$w" app
    tar -tzf "$w/app-mihomo.tgz" | grep '^app/mihomo/' >/dev/null
    tar -tzf "$w/redis-snapshot.tgz" | grep -Fx 'appendonlydir/appendonly.aof.manifest' >/dev/null
    mv -n "$w/redis-snapshot.tgz" "$w/app-mihomo.tgz" "$b/"
    (cd "$b"
     sha256sum containers.json deploy-config.tgz app-mihomo.tgz redis-snapshot.tgz database.json >"$w/SHA256SUMS"
     mv -n "$w/SHA256SUMS" SHA256SUMS)
    backups
    echo BACKUP_OK
)

check_snapshot() {
    jq -e '.s3_id and .objects>0 and .bytes>0 and .pg_type=="incr" and .pg_label and
           (.pg_stop | type=="number") and .pg_stop<=now and .pg_stop>now-3600' "$b/database.json" >/dev/null ||
        die 'Missing or stale database checkpoint; inspect candidate before proceeding'
}

if [[ $action == status ]]; then
    docker ps -a --filter name=aivoza-app --format '{{.ID}} {{.Names}} {{.Status}} {{.Ports}}'
    awk '$1=="reverse_proxy" && $2 ~ /:8080$/ {print $2}' "$cfg"
    if [[ -f $s ]]; then jq '{phase,revision,port,alias,rollback_container}' "$s"; fi
    healthy "$public"
    curl -fsS --max-time 25 "$public/api/v1/settings/public" | jq -er '.data.version'
    exit 0
fi

phase=fresh
if [[ -f $s ]]; then
    phase=$(jq -er '.phase' "$s")
    echo "Release state: $phase"
    [[ $phase == ready || $phase == promoted ]] || die "Phase $phase requires manual review"
    read -r sha digest upstream_version target previous oldversion port migrations b <"$meta"
else
    [[ $action == run && $# == 5 ]] || die 'Expected run SHA DIGEST UPSTREAM_VERSION AIVOZA_VERSION'
    sha=$2 digest=$3 upstream_version=$4 target=$5
    previous=$(docker inspect -f '{{index .Config.Labels "org.opencontainers.image.revision"}}' aivoza-app)
    previous=${previous:0:12}
fi
[[ $sha =~ ^[a-f0-9]{40}$ && ${sha:0:12} == "$short" && $digest =~ ^sha256:[a-f0-9]{64}$ ]]
target_base=${target%%_*}
[[ $upstream_version =~ ^[0-9]+\.[0-9]+\.[0-9]+$ && $target_base == "$upstream_version" &&
   $target =~ ^[0-9]+\.[0-9]+\.[0-9]+(_[1-9][0-9]*)?$ &&
   $previous =~ ^[a-f0-9]{12}$ && $previous != "$short" ]]
if [[ $action == run ]]; then
    [[ $sha == "$2" && $digest == "$3" && $upstream_version == "$4" && $target == "$5" ]] || die 'Handoff changed'
fi
ref=ghcr.io/aboutnb/aivoza-sub2api@$digest
prior=state/aivoza-$previous.json
jq -e --arg p "$previous" '.profile=="aivoza" and .phase=="promoted" and .revision[0:12]==$p' "$prior" >/dev/null
old=$(jq -er '.new_image' "$prior")
oldport=$(jq -er '.port' "$prior")
oldurl=http://127.0.0.1:$oldport
stale=$(jq -er '.rollback_container' "$prior")
if [[ $phase == fresh ]]; then
    oldversion=$(curl -fsS --max-time 15 "$oldurl/api/v1/settings/public" | jq -er '.data.version')
    oldlive
    candidates=$(docker ps -aq --filter 'name=^/aivoza-app-next-')
    [[ -z $candidates ]] || die 'Another candidate exists'
    test "$(docker ps -aq --filter 'name=^/aivoza-app-rollback-' --no-trunc)" = "$(jq -er '.old_id' "$prior")"
    port=
    for p in 3002 3003 3004; do
        listeners=$(ss -lntH "sport = :$p")
        published=$(docker ps -q --filter "publish=$p")
        if [[ -z $listeners && -z $published && $p != "$oldport" ]]; then port=$p; break; fi
    done
    [[ -n $port ]] || die 'No free candidate port'
    # Minimum schema at the first supported release; never allow a decrease.
    migrations=$(checkdb 432)
    docker pull "$ref"
    test "$(docker image inspect -f '{{.Os}}/{{.Architecture}}' "$ref")" = linux/amd64
    test "$(docker image inspect -f '{{index .Config.Labels "org.opencontainers.image.revision"}}' "$ref")" = "$sha"
    test "$(docker image inspect -f '{{index .Config.Labels "org.opencontainers.image.version"}}' "$ref")" = "$target"
    b=$(mktemp -d "/root/aivoza-backups/release-$short-XXXXXXXX")
    snapshot
    oldlive
    config_matches_backup
    check_snapshot
    echo "$sha $digest $upstream_version $target $previous $oldversion $port $migrations $b" >"$meta"
    python3 "$bg" prepare --profile aivoza --port "$port" --state "$s" --image "$ref"
    phase=ready
fi
url=http://127.0.0.1:$port

confirm() {
    printf '%s: type %s to confirm: ' "$1" "$short" >&2
    read -r answer
    [[ $answer == "$short" ]] || die 'Not confirmed'
}
if [[ $phase == ready ]]; then
    [[ $action == run ]] || die 'Candidate has not been promoted'
    backups
    test "$(jq -er '.[0].Id' "$b/containers.json")" = "$(jq -er '.old_id' "$s")"
    for i in {1..45}; do
        if ok "$next"; then break; fi
        sleep 2
    done
    ready
    confirm "Confirm host 51, candidate checks and migration compatibility before switching"
    check_snapshot
    ready
    healthy "$public"
    probe=$(mktemp "$b/health.XXXXXXXX")
    (
        for i in {1..40}; do
            if healthy "$public"; then echo ok; else echo fail; fi
            sleep 1
        done
    ) >"$probe" 2>&1 &
    probe_pid=$!
    python3 "$bg" promote --profile aivoza --state "$s"
    wait "$probe_pid"
    echo "Public health $(grep -c '^ok$' "$probe")/40"
    test "$(grep -c '^ok$' "$probe")" = 40
    printf '%s\n' "$sha" >"$b/probe-ok"
fi

case "$action" in
    run|verify)
        verified
        echo "After checking jobs and logs: bash $0 cleanup"
        echo "Emergency rollback: bash $0 rollback"
        ;;
    rollback)
        confirm 'Rollback route only, not database'
        jq -e --arg rev "$sha" --arg ref "$ref" --arg old "$old" \
            '.phase=="promoted" and .revision==$rev and .new_image==$ref and .old_image==$old' "$s" >/dev/null
        test "$(idof aivoza-app)" = "$(jq -er '.new_id' "$s")"
        test "$(idof "$(jq -er '.rollback_container' "$s")")" = "$(jq -er '.new_id' "$prior")"
        ok "$(jq -er '.old_id' "$s")"
        routes "aivoza-$short"
        healthy "$oldurl"
        version "$oldurl" "$oldversion"
        python3 "$bg" rollback --profile aivoza --state "$s"
        oldlive
        healthy "$public"
        version "$public" "$oldversion"
        echo ROLLBACK_OK
        ;;
    cleanup)
        verified
        backups
        grep -Fxq "$sha" "$b/probe-ok" || die 'Missing switch health evidence; inspect manually'
        obsolete=$(jq -er '.old_id' "$prior")
        image=$(jq -er '.old_image' "$prior")
        [[ $obsolete =~ ^[0-9a-f]{64}$ && $stale == "aivoza-app-rollback-${obsolete:0:12}" ]]
        [[ $image =~ ^ghcr\.io/aboutnb/aivoza-sub2api@sha256:[a-f0-9]{64}$ && $image != "$ref" && $image != "$old" ]]
        test "$obsolete" = "$(jq -er '.[1].Id' "$b/containers.json")"
        jq -e --arg id "$obsolete" '.new_id!=$id and .old_id!=$id' "$s" >/dev/null
        confirm "Confirm $stale has no background jobs and is safe to retire"
        verified
        test "$(idof "$stale")" = "$obsolete"
        test "$(docker inspect -f '{{.Config.Image}}' "$obsolete")" = "$image"
        routes "aivoza-$short"
        pid=$(docker inspect -f '{{.State.Pid}}' "$obsolete")
        test "$pid" -gt 1
        sockets=$(nsenter -t "$pid" -n ss -ntH state established 'sport = :8080')
        changes=$(docker diff "$obsolete")
        [[ -z $sockets && -z $changes ]] || die 'Connections or writable layer changes remain'
        docker stop --timeout -1 "$obsolete"
        docker rm "$obsolete"
        users=$(docker ps -aq --filter "ancestor=$image")
        if [[ -z $users ]]; then docker image rm "$image"; fi
        verified
        echo CLEANUP_OK
        ;;
    *) die 'Expected run, status, verify, rollback or cleanup' ;;
esac
