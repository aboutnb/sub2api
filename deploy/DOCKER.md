# Aivoza for Docker

Aivoza is a self-hosted AI API gateway based on Sub2API. For Aivoza, use the
application image from GitHub Container Registry (GHCR) and the
[Compose configuration](https://github.com/aboutnb/sub2api/blob/main/deploy/docker-compose.yml)
from the same revision. The stack includes PostgreSQL, Redis and Mihomo.

## New installation

Use Docker Compose V2. From a fresh checkout of the
[Aivoza repository](https://github.com/aboutnb/sub2api), prepare the configuration:

```bash
cd deploy
cp -n .env.example .env
chmod 600 .env
```

Edit `.env` before starting any services:

- Set `SUB2API_IMAGE` to `ghcr.io/aboutnb/aivoza-sub2api@sha256:<verified-digest>`.
  Replace the entire placeholder, including the brackets, with the 64 lowercase
  hexadecimal characters of the image digest for a build that passed CI and
  security checks. A Git commit ID is not an image digest.
- Set `BIND_HOST=127.0.0.1` and `SERVER_PORT=8080` for local access or a reverse
  proxy on the same host.
- Choose separate passwords for `POSTGRES_PASSWORD` and `REDIS_PASSWORD`.
  Set `ADMIN_EMAIL` and `ADMIN_PASSWORD` for the initial administrator.
- Run `openssl rand -hex 32` twice. Use one result for `JWT_SECRET` and the
  other for `TOTP_ENCRYPTION_KEY`. Back up both values securely.

Check the image reference and Compose configuration before proceeding. This
local check does not verify the remote build or its CI results.

```bash
bash docker-deploy.sh --check
```

Then start the stack and check readiness:

```bash
docker compose --env-file .env -f docker-compose.yml pull &&
  docker compose --env-file .env -f docker-compose.yml up -d --wait
docker compose --env-file .env -f docker-compose.yml ps
curl -fsS http://127.0.0.1:8080/health
```

## Existing installations

Keep the existing configuration, encryption keys and named volumes. Back up
persistent data before upgrading. Aivoza runs database migrations on startup;
rolling back the application image does not undo those migrations. If startup
fails, check the service logs rather than deleting volumes or reinitializing
the database.

See the [deployment guide](https://github.com/aboutnb/sub2api/blob/main/deploy/README.md)
for setup and maintenance instructions.
