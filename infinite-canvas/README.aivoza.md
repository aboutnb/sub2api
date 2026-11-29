# Aivoza embedded canvas

Vendored from `aboutnb/infinite-canvas` at
`a848b4694c81409992bff6950a188a8c97ec6e1b` (MIT, v1.0.0).

Open `/infinite-canvas` after signing in to Aivoza. The host embeds the Web app
at `/infinite-canvas-app/` and supplies authenticated streaming requests through
a same-origin bridge. The application loads the signed-in user's available
groups and model lists automatically. No API key needs to be copied; internal
group keys stay on the server and the normal gateway enforces billing, group
permissions and concurrency. A session placeholder in channel configuration is
not a usable API credential. Model availability depends on the selected group.

Canvas projects, media, configuration and history are stored in IndexedDB,
namespaced by user ID in this browser. They do not sync to the server or other
devices. Export important projects before clearing browser data. Logging out or
changing accounts cancels the host bridge and replaces the embedded session.

## Build and development

Use Node 24 and pnpm 12.6.0 for this workspace (the parent frontend retains its
own package manager). Install pnpm with npm so its native binary setup runs:

```sh
npm install --global pnpm@12.6.0
pnpm install --frozen-lockfile --filter @infinite-canvas/web...
pnpm build:web
```

Build output goes to `../backend/internal/web/dist/infinite-canvas-app`. Build
the parent frontend first because it clears the shared dist directory. Docker,
backend CI and release artifacts include this build. For local development run
`pnpm --filter @infinite-canvas/web exec vite --host 127.0.0.1 --port 5175` and
the parent frontend; its Vite proxy forwards `/infinite-canvas-app` to port 5175.

The canvas uses a hash router under the static prefix. CSP allows script
evaluation only on the embedded canvas assets because upstream model call
scripts use `new Function`. Other application pages keep their existing CSP.

## Validation boundaries

Protocol tests use mock model responses and do not incur generation charges:

```sh
pnpm --filter @infinite-canvas/workbench exec node --import tsx --test --test-skip-pattern='构建后的插件共享宿主' tests/call-scripts.test.ts
```

The pinned upstream Web source has 23 TypeScript diagnostics (readonly snapshot
types, plugin script state and related existing contracts). They also reproduce
against the original source; this integration adds no new diagnostic. Production
Vite build and protocol tests pass. Typecheck is not represented as a passing
release gate. Real paid model generation and production deployment require
separate acceptance.

Dependency patches are pinned in `pnpm-workspace.yaml`. The remaining Zod 3
collection validation advisory is tracked with an expiring exception in
`../.github/canvas-audit-exceptions.yml`: a crafted oversized canvas import can
exhaust the browser tab's memory. Only static Web assets are deployed; the
vendored CLI, docs and Node server are not part of the running application.
