# Aivoza embedded canvas

Vendored from `aboutnb/infinite-canvas` at
`a848b4694c81409992bff6950a188a8c97ec6e1b` (MIT, v1.0.0).
Web packages synced from `basketikun/infinite-canvas` at
`f14f2fc180f1473443b369fa548705c195a41911` (unreleased changes after v1.1.0).
Retain the embedded channel settings without sponsor presets, the authenticated
bridge, and per-user storage. CLI and desktop releases are not bundled.

Open `/infinite-canvas` after signing in to Aivoza. The host embeds the Web app
at `/infinite-canvas-app/` and supplies authenticated streaming requests through
a same-origin bridge. The application loads the signed-in user's available
groups and model lists automatically. No API key needs to be copied; internal
group keys stay on the server and the normal gateway enforces billing, group
permissions and concurrency. A session placeholder in channel configuration is
not a usable API credential. Model availability depends on the selected group.
The Grok image protocol continues to request `b64_json` and accepts URL
responses as a fallback. Keep this distinction in upstream protocol fixtures.
Node error copying is deliberately limited to a diagnostic summary. Preserve
project isolation and the allowlist for error codes, fixed messages, numeric
HTTP statuses, timings and non-content metadata. Never include raw exception
text, plugin arguments, prompts, model requests, media or signed URLs.

Canvas projects, media, configuration and history are stored in IndexedDB,
namespaced by user ID in this browser. They do not sync to the server or other
devices. Export important projects before clearing browser data. Logging out or
changing accounts cancels the host bridge and replaces the embedded session.

## Build and development

Run these commands from `infinite-canvas/` with Node 24. Use `npx` to run
pnpm 12.6.0 without replacing the parent frontend's package manager:

```sh
npx pnpm@12.6.0 install --frozen-lockfile --filter @infinite-canvas/web...
npx pnpm@12.6.0 build:web
```

Build output goes to `../backend/internal/web/dist/infinite-canvas-app`. Build
the parent frontend first because it clears the shared dist directory. Docker,
backend CI and release artifacts include this build.

For local development, install the dependencies above and start the
[backend and Vue frontend](../README.md#本地开发). Run the embedded Web app from
`infinite-canvas/` in a separate terminal:

```sh
npx pnpm@12.6.0 --filter @infinite-canvas/web exec vite --host 127.0.0.1 --port 5175 --strictPort
```

Open [the host application](http://localhost:3000/infinite-canvas). Its Vite
proxy forwards `/infinite-canvas-app/` to port 5175. The standalone `dev:web`
script would use port 3000, which is already reserved for the host.

The canvas uses a hash router under the static prefix. CSP allows script
evaluation only on the embedded canvas assets because upstream model call
scripts use `new Function`. Other application pages keep their existing CSP.

## Validation boundaries

Protocol tests use mock model responses and do not incur generation charges:

```sh
npx pnpm@12.6.0 --filter @infinite-canvas/web exec tsc --noEmit
npx pnpm@12.6.0 --filter @infinite-canvas/workbench exec node --import tsx --import ./tests/helpers/build-env.ts --test --test-skip-pattern="构建后的插件共享宿主" 'tests/*.test.ts'
```

The inherited 23 Web TypeScript diagnostics have been repaired. Full Web
typecheck, production Vite build and 292 workbench tests passed locally
with Node 24.14.1 and pnpm 12.6.0. The local run explicitly excludes the
temporary plugin packaging test.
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
