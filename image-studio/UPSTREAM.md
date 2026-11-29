# Embedded Image Studio

Source: https://github.com/aboutnb/gpt_image_playground
Pinned commit: a37198e5be7680913707e2120f8fc943dda68b98
Original upstream: https://github.com/CookSleep/gpt_image_playground
Original upstream commit: d1ecdaea88c9597687ca9a347e26987cc74e6720 (v0.9.8)
Reviewed on: 2026-11-30. The fork main branch contains a merge of the original
upstream main, retaining its commit history and the fork's sponsor information.
The browser application, tests, fonts and licenses are updated from v0.7.12.
Desktop packaging, standalone deployment and upstream workflows are not used
in this embedded distribution. Site authentication, billing bridge, user-scoped
storage and prompt optimization remain local integration patches.
License: MIT, retained in LICENSE.

This sub-application is built independently with npm. StudioApp replaces the
standalone entry, and studioBridge sends only allowlisted image requests to the
authenticated parent. No credentials are configured or persisted here.

Build after the Vue frontend: npm ci && npm run build. The build output goes to
../backend/internal/web/dist/image-studio-app/. The root Docker build includes it.
The app must be opened through /image-studio, not as a standalone application.
