# Aivoza UI system

## Active goal override - 2026-11-29

Source-of-truth clarification: reference 1 is the existing group-management
query toolbar, not a palette to reconstruct from pixels. Reuse
`frontend/src/views/admin/GroupsView.vue` filter markup, common `Select.vue`,
and `workspaces.css` filter-grid/query-controls rules directly. Do not recolor
or restyle these reference controls to match an inferred screenshot color.

The user's latest two screenshots are the visual authority for this task.
This section supersedes earlier exploratory redesign directions and conflicting
rules below. Do not invent another layout, palette, control shape, or animation.

Goal: unify existing user and admin pages, lists, toolbars and dialogs to the
supplied group-management reference and switch reference, preserving behavior.

- Reference 1: `codex-clipboard-8ffc900e-0aaa-47e5-8e49-01f580d2092f.png`.
  Use the pale rose page, plum text, open toolbar and single bottom borders for
  search/filter controls. Dropdowns have a white surface, thin pale border,
  restrained corners, rose selected row and a trailing check. Tables use a pale
  rose header and fine separators, without nested heavy enclosing cards.
- Reference 2: `codex-clipboard-6bb9e575-5b4b-431e-b68a-9696bdc6b0b2.png`.
  Switches use a pale rose track with a muted plum outline and a white rounded
  square thumb with its own thin outline. Match the reference proportions at
  normal UI scale; preserve accessible hit targets, checked and disabled states.
- All equivalent action buttons share the existing group-management standard:
  14px text, consistent icon sizing, spacing and height, flat secondary actions,
  no decorative double borders or shadows. Retain primary/destructive semantics.
- Apply the same controls in user pages, admin pages and teleported dialogs.
  Keep current navigation, data, permissions and business behavior. Change layout
  only when necessary to match the reference or prevent responsive overflow.
- Do not create mockups, add ornamental effects, or redesign already matching
  components. Fix shared components first, then remove conflicting local rules.
- Verify affected controls in the real local app at desktop and mobile sizes,
  with light/dark, selected, disabled, hover and keyboard-focus states as relevant.
  Run appropriate regression checks. Record concrete mismatches and their fixes;
  do not treat repeated checks of already verified controls as implementation.
- Completion means the scoped active pages and dialogs use the reference rules,
  exceptions are resolved, and representative rendered/interaction checks pass.
  Source scans and passing unit tests alone do not prove visual completion.

The persistent goal tool currently cannot edit an active objective. This file
records the user-authorized replacement specification without falsely marking
the previous objective complete.

This file describes the current rose UI direction confirmed by the user. The
application reference is the approved rose layout; the separately maintained
homepage template is not the styling authority for application pages. Follow
the repository AGENTS.md for branch and release workflow.

## Direction

- Pale rose surfaces, muted plum text, restrained rose accents, and flat layouts.
- Use whitespace and typography to group content. Remove nested card borders,
  decorative offset shadows, and unnecessary surrounding boxes. Retain input
  boundaries, status indicators, and visible keyboard focus.
- Do not use oversized poster typography, arcade fonts, noisy tiled backgrounds, or heavy animation.
- Keep dense admin and account workflows readable. Styling must not reduce information capacity or alter behavior.
- Always use the configured site logo through `resolveBrandLogo`; never replace it with a decorative fake logo.

## Core tokens

| Role | Light | Dark | Notes |
| --- | --- | --- | --- |
| Page | `#fff9fb` | `#1e181d` | Pale rose / warm dark |
| Surface | `#fffdfe` | `#261e24` | Cards, menus, dialogs |
| Ink | `#4d3740` | `#f8ebf1` | Main copy |
| Muted ink | `#7a606d` | `#bea4b1` | Supporting text |
| Line | `#eddee5` | `#47343f` | Fine separators |
| Control line | `#977786` | `#a78495` | Visible input boundaries |
| Accent / focus | `#a34f6a` | `#e5a3be` | Primary actions and focus |
| Accent soft | `#f9e8ee` | `#422835` | Selected states |

The matching CSS variables live in `frontend/src/style.css`. They are split into
primitive values, mode-aware semantic roles, and component contracts. Product UI
consumes Tailwind's `canvas`, `surface`, `ink`, `line`, `brand`, and `action`
roles. `primary` and `accent` remain compatibility names for existing Aivoza
controls while they are migrated.

Tailwind's stock `gray`, `blue`, `teal`, and other palettes are not globally
overridden. They are available only when a page intentionally needs a neutral,
data-series, provider-brand, or semantic status color. Likewise, ordinary
`shadow-sm` through `shadow-2xl` retain Tailwind's soft elevation; the named
`shadow-pixel*` utilities are reserved for brand marks, primary actions, and
selected states.

## Typography

- Sans stack: `Avenir Next`, `Trebuchet MS`, system UI, PingFang SC, Microsoft YaHei.
- Body: 14–16px. Supporting labels: 12–14px.
- Page title: 20px mobile, 24px desktop.
- Marketing hero: maximum 36px mobile / 40px desktop unless a page-specific review approves otherwise.
- Prefer weight and spacing over size. Avoid all-caps paragraphs and decorative monospace body text.

## Components

### Buttons

- Standard action buttons use 36px minimum height on fine pointers and 44px on touch screens, including toolbar and dialog actions.
- Shared typography is 14px / 20px, weight 500, with 18px icons and 8px icon spacing. Legacy size classes must not override this contract.
- Use shared button tokens, restrained 8px corners, and no decorative shadows.
- Primary actions use the semantic action color and its contrasting foreground.
- Navigation uses rose text and an underline or a soft selected surface.
- Hover changes color or surface without moving the control.

### Cards and dialogs

- Cards have no outer border by default; prefer an open section when practical.
- Use a soft surface and 12px corners for distinct information groups.
- Do not make static cards interactive or apply hover lift.
- Dialogs and dropdowns use stronger soft elevation and visible focus containment.

### Inputs

- Minimum 44px height, 1px neutral control border, 10–14px radius.
- Control boundaries and the solid focus outline retain at least 3:1 contrast against their surface.
- Keyboard focus uses one 2px semantic focus outline without stacked rings. Never depend on color alone for errors.
- Labels remain visible. Placeholders do not replace labels.

### Tables

- Preserve density and sticky-column behavior.
- Header uses a muted rose surface, medium 12px labels, and a fine bottom rule.
- Sort controls must be keyboard reachable and retain `aria-sort` semantics.
- Mobile card rendering must not remove horizontal access to desktop tables where still used.

## Layout

- Filter fields use an adaptive equal-width grid with 12px gaps and a separate wrapping action row. Never give each condition unrelated fixed widths.
- Date-range popovers render in the body, track scrolling, flip vertically and clamp to the visible viewport.
- Module navigation uses underlines and a clear pressed/selected state.
- Contact support remains visible in the header's primary actions at every breakpoint.
- Support contacts use the same dialog from the homepage footer, header, profile and redeem pages.
  The footer hides the trigger for empty lists and never prints the stored configuration.
  Settings provide ordered contact cards with a required name, a built-in icon,
  custom optional tag, optional account/details and optional URL. A missing URL
  removes the link action; unsafe schemes are rejected. Preview shares the live
  contact-list component and uses the standard warm/teal/coral semantic tokens.
  `contact_info` stores a version-1 JSON envelope; existing plain text remains
  readable until edited. Empty lists serialize to an empty string.
- Supported checks: 375px, 768px, 1024px, 1440px.
- App header remains 64px; desktop sidebar remains 256px / 72px collapsed.
- Shared rose content width is capped at 1440px and remains fluid below it.
- User and admin mobile navigation uses the same off-canvas drawer. It must not
  render an expanded menu below page content. Opening it isolates background
  focus; closing it restores the trigger.
- Background decoration must be pointer-free and never reduce text contrast.

## Motion and accessibility

- Transitions: 150–220ms for hover/focus; up to 300ms for overlays and sidebar changes.
- Respect `prefers-reduced-motion`; non-essential transitions and animations collapse to 1ms.
- Normal text contrast target is at least 4.5:1. Do not pair light teal with white text.
- Control boundaries and keyboard focus indicators target at least 3:1 against adjacent surfaces.
- Every interactive element needs a visible keyboard focus state and semantic HTML.
- Use the existing SVG icon system. Do not use emojis as structural icons.

## Fixed homepage integration

- Float the rounded navigation above the city with clear space on both sides and above the bar, including the safe area. Keep the central links aligned with the hero. Slide away on downward scroll and return as a narrower, more opaque frosted bar on upward scroll. Reserve the full footprint in the hero and clear the compact bar at anchor targets. Keep the open menu and keyboard focus visible; respect reduced motion.
- Use `resolveBrandLogo` for all site marks, including the mark beside the console version, authentication, homepage, plaza, usage and legal pages. The default and legacy bundled paths resolve to `frontend/public/home-art/aivoza.svg`; its orbit and letter follow the page theme. Preserve custom logos, dashboard destinations and version visibility.
- Keep the site-wide tab icon square. Use `/aivoza-favicon.svg` for empty and legacy built-in marks in the HTML shell, dev server, embedded server and Vue. Its colors follow the browser rather than the page. Only replace it for a validated custom site logo.
- The city scene, both client rows and compatibility caption share one dynamic viewport. Reserve the strip’s natural height at the bottom of the hero, with the city fading into it. Keep the header link to the strip, not a separate scroll arrow. Both city bitmaps end at the antenna tip (1185, 228); only the centered SVG draws the lamp and three signal arcs. Move the folded plane separately from the trail.
- `HomeView.vue` composes the reviewed landing page. Import `aivoza-home-pixel.html` with Vite `?raw` only for the brand mark and illustrated city. Serve the local day/night layers from `frontend/public/home-art/`, separate from the `/home` route.
- Its logo source must remain the sole quoted `{{SITE_LOGO}}` token. `HomeView` replaces that token with the escaped, validated `site_logo` value from public settings before rendering the static asset.
- The artwork must remain dependency-free and contain no `script`, inline event attributes, `iframe`, or `javascript:` URLs. Vue owns navigation, settings, localized copy, the client selector, pricing preview, studio links and policy links.
- Use the shared theme toggle with `.dark .aivoza-home` overrides. The paper plane, beacon, sky and two counter-scrolling rows must respect reduced motion. Keep both rows, all 14 local client marks, the compatibility caption and keyboard access to setup. Use manual horizontal scrolling on touch devices.
- The keycap-style setup panel uses placeholders only. The optional model preview reuses published Model Plaza data; never hardcode model prices or fetch login-only data for guests.
- `home_content` and `compact_home_enabled` remain deprecated compatibility fields. Admin reads and ordinary saves preserve their historical database values; public settings return `""` and `false`, and neither value participates in rendering or CSP generation.
- Both repository Dockerfiles must copy `aivoza-home-pixel.html` to `/app/aivoza-home-pixel.html` before `pnpm run build`, matching `HomeView`'s relative raw-import path.

## Deliberate exceptions

- Provider-owned payment controls may retain official Stripe, Airwallex, Alipay, and WeChat Pay colors.
- Semantic success, warning, and danger colors remain distinct from brand accents.
- A gradient is allowed only when it encodes data, such as the two-part latency bar in `UsageTable`; decorative surface and headline gradients are not part of this system.

## Review checklist

- [ ] No headline reads like an oversized poster.
- [ ] Configured official logo is visible in public, auth, and app shells.
- [ ] Light and dark modes retain contrast and hierarchy.
- [ ] Keyboard focus, table sorting, dialogs, and dropdowns remain usable.
- [ ] No mobile horizontal page overflow at 375px.
- [ ] Reduced motion is honored.
- [ ] Existing business logic, routes, permissions, and settings behavior are unchanged.
