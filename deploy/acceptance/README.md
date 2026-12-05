# Isolated server 68 acceptance environment

This recipe is for the explicitly authorized, workspace-built test image only.
It is not a production release. Production continues to require a successful
GitHub CI/security run and the approved GHCR digest.

The Compose project is `aivoza-acceptance-68`. The application binds only to
`127.0.0.1:18088`; PostgreSQL and Redis have no published ports. Its data and
credentials are independent of existing services and server 23.

## Load and start

Build the acceptance binary with `sh deploy/acceptance/build-binary.sh
/absolute/output/sub2api` before building the overlay image. This builds the host,
image studio, and canvas in order and tests the actual embedded directories.
Building only the host frontend clears the two embedded apps and produces 404s.

On 2026-12-01 the user requested public testing. The server's
`compose.verified.yml` now publishes `0.0.0.0:18088`; the original loopback
configuration is preserved as `compose.loopback-backup-20261201.yml`. This is
HTTP, not HTTPS. PostgreSQL and Redis remain unpublished.

Use `/opt/aivoza-acceptance-20261130` on server 68. First verify the uploaded
archive against the locally recorded SHA256, then extract it. Do not extract
or load a partially uploaded archive.

```sh
sha256sum -c SHA256SUMS
docker load -i image.tar.gz
docker image inspect aivoza-acceptance:workspace-20261130 --format '{{.Id}} {{.Architecture}}'
```

Pass the image ID reported by the server to `sh prepare-env.sh IMAGE_ID`.
The script preserves an existing `.env`; new secrets are generated locally
with mode 600 and are not printed. Do not paste `.env` or login tokens into
logs or chat.

```sh
docker compose config --quiet
docker compose up -d
docker compose ps
curl --fail --silent --show-error http://127.0.0.1:18088/health
docker compose exec -T app /app/sub2api -version
```

## Acceptance binaries

Run sequentially on this 2 GB host. The repository binary creates independent
temporary PostgreSQL/Redis containers, publishes their ports on loopback,
and terminates them on normal test exit. On a crash, inspect and remove only
containers belonging to that test invocation; do not prune other services.

```sh
CI=1 TESTCONTAINERS_RYUK_DISABLED=true GOMEMLIMIT=400MiB ./repository.test -test.run '^(TestRegionalTwoNodesLostAcknowledgementAndIsolation|TestRegionalLocalLedgerConcurrentRestart|TestRegionalAuthPublisherSupportsHashedKeys|TestExcelGrantImportEncryptedRuntimeRoundTrip|TestExcelGrantIndependentStorageCAS|TestAPIKeyMultiGroupHTTPRoundTrip)$' -test.v -test.timeout=5m > db-acceptance.log 2>&1
GOMEMLIMIT=400MiB ./service.test -test.run 'TestWSRecovery|TestNativeWS|TestNativeHTTP|TestRegionalMeter|TestOptionalTransportPrism' -test.v -test.timeout=3m > gateway-acceptance.log 2>&1
```

Check both exit codes and the actual executed test names. These tests use
controlled upstreams. Running them on server 68 does not establish real
upstream billing correctness, physical multi-node failover, or complete WS
shadow/unsent recovery. Those require separate evidence and dedicated test
credentials. Prism paid requests must remain rejected until trustworthy usage
is available.

To stop this environment while retaining all data, run `docker compose stop`
from its directory. Do not use volume pruning or remove other applications.
