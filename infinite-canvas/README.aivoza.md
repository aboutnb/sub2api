# Aivoza embedded canvas

Vendored from `aboutnb/infinite-canvas` at
`a848b4694c81409992bff6950a188a8c97ec6e1b` (MIT, v1.0.0).
Web packages synced from `basketikun/infinite-canvas` at
`1eff1c64671eeb46873b4ae859f7dcc17b028899` (v1.1.0).
Retain the embedded channel settings without sponsor presets, the authenticated
bridge, and per-user storage. CLI and desktop releases are not bundled.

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
pnpm --filter @infinite-canvas/web exec tsc --noEmit
pnpm --filter @infinite-canvas/workbench test
```

The inherited 23 Web TypeScript diagnostics have been repaired. Full Web
typecheck, production Vite build and all 224 workbench tests pass locally.
Backend CI runs the typecheck and full workbench suite, including the plugin
build/runtime test. Agent/model icons resolve under the embedded asset prefix;
channel setup does not display sponsor cards or referral links. Local browser
acceptance uses simulated model responses. Real paid model generation and
production deployment require separate acceptance.

Dependency patches are pinned in `pnpm-workspace.yaml`. The remaining Zod 3
collection validation advisory is tracked with an expiring exception in
`../.github/canvas-audit-exceptions.yml`: a crafted oversized canvas import can
exhaust the browser tab's memory. Only static Web assets are deployed; the
vendored CLI, docs and Node server are not part of the running application.
