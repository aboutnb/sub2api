# Embedded Image Studio

Source: https://github.com/CookSleep/gpt_image_playground
Pinned Web commit: 002daf8e07520608abc886f3b23423f01989bbce (v0.10.9).
The previous baseline was aboutnb/gpt_image_playground at
a37198e5be7680913707e2120f8fc943dda68b98 (CookSleep v0.9.8). The Web
source now tracks the original project directly, not the fork's main branch.
Desktop packaging, standalone deployment and upstream workflows are not used
in this embedded distribution. Site authentication, billing bridge, user-scoped
storage and prompt optimization remain local integration patches.
License: MIT, retained in LICENSE.

The provider, task runtime and localization refactors include the earlier
Seedream 4K and Grok async backports. All embedded Images requests, edits
and polling use the site bridge. The host supplies the locale and authorized
catalog. Standalone settings, cloud sync, service worker registration, external
client announcements and desktop packaging are not enabled by StudioApp.

This sub-application is built independently with npm. StudioApp replaces the
standalone entry, and studioBridge sends only allowlisted image requests to the
authenticated parent. No credentials are configured or persisted here.

Build after the Vue frontend: npm ci && npm run build. The build output goes to
../backend/internal/web/dist/image-studio-app/. The root Docker build includes it.
The app must be opened through /image-studio, not as a standalone application.
