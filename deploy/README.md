# Deploying Aivoza

Use this guide for a new Docker Compose installation or for maintenance of an
existing Compose stack. To run the application from source, see the
[developer guide](../README.md#本地开发).

| Scenario | Configuration |
| --- | --- |
| New instance | [Standard Compose](docker-compose.yml) with Docker-managed volumes |
| Restore an existing directory-based installation | [Local Compose](docker-compose.local.yml) with the original data directories |
| Isolated preview | [Preview Compose](docker-compose.preview.yml) with separate, persistent paths |
| Apple silicon | [Apple container](APPLE_CONTAINER.md), only with a verified Linux ARM64 image |

## New installation

Use Docker with Compose V2, Bash and a host supported by the selected image.
The standard stack runs Aivoza, PostgreSQL, Redis and Mihomo. Keep the same
Compose project name and directory between runs: switching projects may
select different volumes. Do not run new installation steps on an existing instance.

Use an immutable commit tag for every release to identify the source revision.
For `SUB2API_IMAGE`, use the **image digest** from the GitHub build that passed
CI and security checks for that revision. The value must be
`ghcr.io/aboutnb/aivoza-sub2api@sha256:<digest>`, with the placeholder replaced
by 64 lowercase hexadecimal characters. A Git commit SHA is not an image digest.
Use the deployment files from the same revision. Upstream Sub2API binaries
and images do not include Aivoza's changes.

### Prepare the configuration

Choose **one** of the following methods.

**From a checkout.** Follow the [configuration table](../README.md#1-准备配置)
in the project README. Work in `deploy/`, copy [.env.example](.env.example)
without overwriting an existing file, set its permissions to `0600` and
replace all required placeholders. Keep the helper script next to the Compose file.

**From an empty directory.** Requires OpenSSL and curl. Set `AIVOZA_REVISION`
to the reviewed source commit and `AIVOZA_IMAGE` to the full verified image
reference above. Download and inspect the script before executing it.

```bash
curl -fsSL "https://raw.githubusercontent.com/aboutnb/sub2api/${AIVOZA_REVISION:?Set the source commit}/deploy/docker-deploy.sh" -o docker-deploy.sh
```

```bash
GITHUB_BRANCH="${AIVOZA_REVISION:?Set the source commit}" \
  SUB2API_IMAGE="${AIVOZA_IMAGE:?Set the verified image reference}" \
  bash docker-deploy.sh
```

The [preparation script](docker-deploy.sh) downloads the two templates, binds
the application to `127.0.0.1` and generates independent database, Redis,
JWT, TOTP and initial administrator credentials. It refuses to replace an
existing `.env`, `.env.example` or `docker-compose.yml`. Review `.env`
privately, including `ADMIN_EMAIL` and `ADMIN_PASSWORD`. These fields are for
initialization, not for resetting an existing account.

### Validate and start

Run this from the directory containing the prepared files. The check only
validates the image reference and resolved Compose configuration. It does
not contact the registry, attest CI results or start services. Resolve any
errors before continuing.

```bash
bash docker-deploy.sh --check
```

For a new installation only, pull the images and start the stack:

```bash
docker compose --env-file .env -f docker-compose.yml pull &&
  docker compose --env-file .env -f docker-compose.yml up -d --wait
docker compose --env-file .env -f docker-compose.yml ps
curl -fsS http://127.0.0.1:8080/health
```

Compose enables automatic setup. Once the service is healthy, open
[the application](http://127.0.0.1:8080) on the deployment host and sign in
with the initial administrator credentials. Adjust the address if you changed
the port. Configure [HTTPS and reverse proxy settings](EDGE_SECURITY.md)
before allowing external access.

## Upgrade and recovery

The Compose workflow uses a prebuilt application image. It does not build on the server or remove PostgreSQL,
Redis or application data. Keep the previous verified image and its matching
configuration until the new deployment is healthy.

1. Record the current image digest, project name, volume mappings and service
   versions. Back up PostgreSQL, Redis persistence, application data, Mihomo
   state, `.env` and encryption keys. Verify restore procedures separately.
2. Review [migration compatibility](../backend/migrations/README.md) and
   compare the new templates against the existing configuration. Do not
   regenerate secrets or replace the existing data directories.
3. Set the new verified application digest in `.env`, run
   `bash docker-deploy.sh --check` with the matching helper, and confirm
   the intended project and volumes. For a standard single-host installation
   with unchanged dependencies, update just the application during a maintenance window:

   ```bash
   docker compose --env-file .env -f docker-compose.yml pull sub2api &&
     docker compose --env-file .env -f docker-compose.yml up -d --no-deps --wait sub2api
   curl -fsS http://127.0.0.1:8080/health
   ```

4. Verify sign-in and existing data. If the previous build is compatible
   with the migrated schema, restore its image reference and configuration
   and repeat the application update. Reverting an image does **not** reverse
   database migrations. Never delete volumes to resolve a startup error.

### Directory-based restore

Only use `docker-compose.local.yml` with a known, consistent backup of the
corresponding installation. Restore its configuration, keys, data directories
and permissions together. Verify the database version and mount paths before
starting. Changing from named volumes to local paths is not a data migration.

### Preview deployments

Use separate absolute paths for `POSTGRES_DATA_DIR`, `APP_DATA_DIR` and
`REDIS_DATA_DIR`. Keep the same paths across deployments. The application and
Mihomo sidecar must share the same Mihomo state directory. Never reuse the
serving instance's data for a preview.

### Startup and Database Recovery

Sub2API applies database migrations during application startup. PostgreSQL can
remain in its recovery/startup phase briefly after a host or Docker daemon
restart. The application retries transient PostgreSQL startup and connection
errors with bounded exponential backoff, then starts automatically when the
database becomes ready. Authentication errors, migration checksum mismatches,
SQL errors, and other permanent configuration or data errors fail immediately.

The Compose example also uses a PostgreSQL health check that verifies both
server readiness and a simple SQL query. `depends_on: condition: service_healthy`
controls dependency ordering for a fresh Compose start, but it is not a
replacement for application-level retries when Docker restores existing
containers after a host restart.

For systemd deployments, keep `Restart=always` and `RestartSec` configured in
`sub2api.service`; the application retry covers transient database startup,
while systemd remains the supervisor for permanent process exits. For
Kubernetes, use a PostgreSQL readiness probe and retain the Sub2API startup
retry behavior; configure the application liveness probe separately so a
database recovery period is not treated as a permanent process failure.

### Database Migration Notes (PostgreSQL)

- Migrations are applied in lexicographic order (e.g. `001_...sql`, `002_...sql`).
- `schema_migrations` tracks applied migrations (filename + checksum).
- Migrations are forward-only; rollback requires a DB backup restore or a manual compensating SQL script.

**Verify `users.allowed_groups` → `user_allowed_groups` backfill**

During the incremental GORM→Ent migration, `users.allowed_groups` (legacy `BIGINT[]`) is being replaced by a normalized join table `user_allowed_groups(user_id, group_id)`.

Run this query to compare the legacy data vs the join table:

```sql
WITH old_pairs AS (
  SELECT DISTINCT u.id AS user_id, x.group_id
  FROM users u
  CROSS JOIN LATERAL unnest(u.allowed_groups) AS x(group_id)
  WHERE u.allowed_groups IS NOT NULL
)
SELECT
  (SELECT COUNT(*) FROM old_pairs)           AS old_pair_count,
  (SELECT COUNT(*) FROM user_allowed_groups) AS new_pair_count;
```

### datamanagementd（数据管理）联动

如需启用管理后台“数据管理”功能，请额外部署宿主机 `datamanagementd`：

- 主进程固定探测 `/tmp/sub2api-datamanagement.sock`
- Docker 场景下需把宿主机 Socket 挂载到容器内同路径
- 详细步骤见：[数据管理部署指南](DATAMANAGEMENTD_CN.md)

## Troubleshooting

For the standard stack, inspect service state and recent application logs locally.
For a directory-based restore, substitute `docker-compose.local.yml`.
Redact credentials and user data before sharing any output.

```bash
docker compose -f docker-compose.yml ps
docker compose -f docker-compose.yml logs --tail=100 sub2api
docker compose -f docker-compose.yml exec postgres pg_isready
docker compose -f docker-compose.yml exec redis redis-cli ping
```

- **Port in use:** check `BIND_HOST` and `SERVER_PORT` against the listening services.
- **Unexpected setup screen:** stop and confirm the project, mounted data and database.
- **Authentication failed:** verify the credentials for the existing database and Redis.
  Replacing `.env` with the example does not change existing accounts.
- **Image error:** confirm the full GHCR digest, registry access and host architecture.

For optional service settings, see the [configuration reference](config.example.yaml)
and [data management guide](DATAMANAGEMENTD_CN.md).

## Gemini OAuth Configuration

Sub2API supports three methods to connect to Gemini:

### Method 1: Code Assist OAuth (Recommended for GCP Users)

**No configuration needed** - always uses the built-in Gemini CLI OAuth client (public).

1. Leave `GEMINI_OAUTH_CLIENT_ID` and `GEMINI_OAUTH_CLIENT_SECRET` empty
2. In the Admin UI, create a Gemini OAuth account and select **"Code Assist"** type
3. Complete the OAuth flow in your browser

> Note: Even if you configure `GEMINI_OAUTH_CLIENT_ID` / `GEMINI_OAUTH_CLIENT_SECRET` for AI Studio OAuth,
> Code Assist OAuth will still use the built-in Gemini CLI client.

**Requirements:**
- Google account with access to Google Cloud Platform
- A GCP project (auto-detected or manually specified)

**How to get Project ID (if auto-detection fails):**
1. Go to [Google Cloud Console](https://console.cloud.google.com/)
2. Click the project dropdown at the top of the page
3. Copy the Project ID (not the project name) from the list
4. Common formats: `my-project-123456` or `cloud-ai-companion-xxxxx`

### Method 2: AI Studio OAuth (For Regular Google Accounts)

Requires your own OAuth client credentials.

**Step 1: Create OAuth Client in Google Cloud Console**

1. Go to [Google Cloud Console - Credentials](https://console.cloud.google.com/apis/credentials)
2. Create a new project or select an existing one
3. **Enable the Generative Language API:**
   - Go to "APIs & Services" → "Library"
   - Search for "Generative Language API"
   - Click "Enable"
4. **Configure OAuth Consent Screen** (if not done):
   - Go to "APIs & Services" → "OAuth consent screen"
   - Choose "External" user type
   - Fill in app name, user support email, developer contact
   - Add scopes: `https://www.googleapis.com/auth/generative-language.retriever` (and optionally `https://www.googleapis.com/auth/cloud-platform`)
   - Add test users (your Google account email)
5. **Create OAuth 2.0 credentials:**
   - Go to "APIs & Services" → "Credentials"
   - Click "Create Credentials" → "OAuth client ID"
   - Application type: **Web application** (or **Desktop app**)
   - Name: e.g., "Sub2API Gemini"
   - Authorized redirect URIs: Add `http://localhost:1455/auth/callback`
6. Copy the **Client ID** and **Client Secret**
7. **⚠️ Publish to Production (IMPORTANT):**
   - Go to "APIs & Services" → "OAuth consent screen"
   - Click "PUBLISH APP" to move from Testing to Production
   - **Testing mode limitations:**
     - Only manually added test users can authenticate (max 100 users)
     - Refresh tokens expire after 7 days
     - Users must be re-added periodically
   - **Production mode:** Any Google user can authenticate, tokens don't expire
   - Note: For sensitive scopes, Google may require verification (demo video, privacy policy)

**Step 2: Configure Environment Variables**

```bash
GEMINI_OAUTH_CLIENT_ID=your-client-id.apps.googleusercontent.com
GEMINI_OAUTH_CLIENT_SECRET=GOCSPX-your-client-secret

# 可选：如需使用 Gemini CLI 内置 OAuth Client（Code Assist / Google One）
# 安全说明：本仓库不会内置该 client_secret，请在运行环境通过环境变量注入。
# GEMINI_CLI_OAUTH_CLIENT_SECRET=GOCSPX-your-built-in-secret
```

**Step 3: Create Account in Admin UI**

1. Create a Gemini OAuth account and select **"AI Studio"** type
2. Complete the OAuth flow
   - After consent, your browser will be redirected to `http://localhost:1455/auth/callback?code=...&state=...`
   - Copy the full callback URL (recommended) or just the `code` and paste it back into the Admin UI

### Method 3: API Key (Simplest)

1. Go to [Google AI Studio](https://aistudio.google.com/app/apikey)
2. Click "Create API key"
3. In Admin UI, create a Gemini **API Key** account
4. Paste your API key (starts with `AIza...`)

### Comparison Table

| Feature | Code Assist OAuth | AI Studio OAuth | API Key |
|---------|-------------------|-----------------|---------|
| Setup Complexity | Easy (no config) | Medium (OAuth client) | Easy |
| GCP Project Required | Yes | No | No |
| Custom OAuth Client | No (built-in) | Yes (required) | N/A |
| Rate Limits | GCP quota | Standard | Standard |
| Best For | GCP developers | Regular users needing OAuth | Quick testing |

---

## TLS Fingerprint Configuration

Sub2API supports TLS fingerprint simulation to make requests appear as if they come from the official Claude CLI (Node.js client).

> **💡 Tip:** Visit **[tls.sub2api.org](https://tls.sub2api.org/)** to get TLS fingerprint information for different devices and browsers.

### Default Behavior

- Built-in `claude_cli_v2` profile simulates Node.js 20.x + OpenSSL 3.x
- JA3 Hash: `1a28e69016765d92e3b381168d68922c`
- JA4: `t13d5911h1_a33745022dd6_1f22a2ca17c4`
- Profile selection: `accountID % profileCount`

### Configuration

```yaml
gateway:
  tls_fingerprint:
    enabled: true  # Global switch
    profiles:
      # Simple profile (uses default cipher suites)
      profile_1:
        name: "Profile 1"

      # Profile with custom cipher suites (use compact array format)
      profile_2:
        name: "Profile 2"
        cipher_suites: [4866, 4867, 4865, 49199, 49195, 49200, 49196]
        curves: [29, 23, 24]
        point_formats: 0

      # Another custom profile
      profile_3:
        name: "Profile 3"
        cipher_suites: [4865, 4866, 4867, 49199, 49200]
        curves: [29, 23, 24, 25]
```

### Profile Fields

| Field | Type | Description |
|-------|------|-------------|
| `name` | string | Display name (required) |
| `cipher_suites` | []uint16 | Cipher suites in decimal. Empty = default |
| `curves` | []uint16 | Elliptic curves in decimal. Empty = default |
| `point_formats` | []uint8 | EC point formats. Empty = default |

### Common Values Reference

**Cipher Suites (TLS 1.3):** `4865` (AES_128_GCM), `4866` (AES_256_GCM), `4867` (CHACHA20)

**Cipher Suites (TLS 1.2):** `49195`, `49196`, `49199`, `49200` (ECDHE variants)

**Curves:** `29` (X25519), `23` (P-256), `24` (P-384), `25` (P-521)
