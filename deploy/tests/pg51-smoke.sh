#!/usr/bin/env bash
# Disposable cluster only. No host paths, network, production data or credentials.
set -euo pipefail
image=${1:?Pass the locally built PostgreSQL 51 image ID}
[[ $image =~ ^sha256:[0-9a-f]{64}$ ]]
mode=${2:-block}
[[ $mode =~ ^(legacy|transition|block)$ ]]
docker run --rm -i --network none --pull never --cpus=1 --memory=768m \
    -e MODE="$mode" \
    --tmpfs /var/lib/postgresql:uid=70,gid=70,mode=0700,size=256m \
    --tmpfs /var/lib/aivoza-pgbackrest:uid=70,gid=70,mode=0700,size=128m \
    --entrypoint /bin/sh "$image" -eu <<'PG'
export PGDATA=/var/lib/postgresql/data
test "$(id -u)" = 70
initdb -D "$PGDATA" -U sub2api --auth-local=trust --auth-host=reject >/dev/null
pg_ctl -D "$PGDATA" -l /tmp/pg.log -w start -o "-h '' -c archive_mode=on -c archive_command='pgbackrest --stanza=aivoza51 archive-push %p'"
createdb -U sub2api sub2api
sql() { psql -X -v ON_ERROR_STOP=1 -U sub2api -d sub2api -Atc "$1"; }
pg() { pgbackrest --stanza=aivoza51 "$@"; }
pg stanza-create
sql "CREATE TABLE probe(i int); INSERT INTO probe VALUES (1)"
sql "CREATE TABLE payload AS SELECT i, md5(i::text) AS val FROM generate_series(1,160000) i"
sql "VACUUM FREEZE payload"
take() {
    kind=$1
    set -- --start-fast --type="$kind" --no-expire-auto
    if [ "$MODE" = block ] || { [ "$MODE" = transition ] && [ "$kind" = incr ]; }; then
        set -- "$@" --repo1-bundle --repo1-block
    fi
    pg "$@" backup
}
take full
full=$(pg info | awk '/full backup:/{print $3}')
test -n "$full"
pg --set="$full" verify
sql "INSERT INTO probe VALUES (2)"
sql "UPDATE payload SET val='changed' WHERE i=80000"
take incr
label=$(pg info | awk '/incr backup:/{print $3}')
test -n "$label"
pg --set="$label" verify
size() { du -sk "/var/lib/aivoza-pgbackrest/backup/aivoza51/$1" | awk '{print $1}'; }
echo "mode=$MODE full_KiB=$(size "$full") incr_KiB=$(size "$label")"
sql "INSERT INTO probe VALUES (3)"
pg_ctl -D "$PGDATA" -m fast -w stop
restore=/var/lib/postgresql/restored
mkdir -m 700 "$restore"
pg --set="$label" --pg1-path="$restore" --type=immediate --target-action=promote restore
# pg_ctl may return before recovery has finished.
pg_ctl -D "$restore" -l /tmp/restore.log -w start -o "-h '' -c archive_mode=off"
for i in $(seq 1 30); do
    if [ "$(sql 'SELECT pg_is_in_recovery()' 2>/dev/null)" = f ]; then break; fi
    if [ "$i" = 30 ]; then tail /tmp/restore.log >&2; exit 1; fi
    sleep 1
done
test "$(sql 'SELECT array_agg(i ORDER BY i),pg_is_in_recovery() FROM probe')" = '{1,2}|f'
test "$(sql "SELECT count(*),bool_and(val=CASE WHEN i=80000 THEN 'changed' ELSE md5(i::text) END) FROM payload")" = '160000|t'
pg_ctl -D "$restore" -m fast -w stop
echo PG51_RESTORE_OK
PG
