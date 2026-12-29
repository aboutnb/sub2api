# Aivoza visual coverage ledger

- Payment settings: checked the six sections in local Chromium with simulated
  settings and provider responses at 360, 390, 768, 1024 and 1440 px. Verified
  single-panel visibility, retained drafts, keyboard activation, invoice error
  navigation and the empty provider list. No merchant or wallet changes.

- Current inventory: 127 views after retiring the separate recharge activity center.
  QQ administration now shares QQWorkspace, a responsive four-section directory,
  task search, scoped tabs and an actionable overview across nine route entries.

- 2026-12-24: added the independent `frontend/src/views/user/UsdtDepositView.vue`
  route to the commerce inventory. Its loading/unavailable/available states stay
  inside AppLayout, respect backend capability and balance-disabled flags, and
  do not change the legacy checkout route. With QQ coupons and the activity
  center, the combined view inventory is 128; the
  view's source-level route coverage is not a browser visual acceptance claim.

- 2026-12-06: retired the BEpusdt CryptoPaymentView and EmbeddedUSDTView.
  Historical inventory at that point was 125; shared overlay inventory remains 90.
  Recharge amount range stays inside the input and preset amounts use compact
  cards. Earlier BEpusdt entries below document retired surfaces.

- 2026-12-04: restored upstream channel/model-plaza functionality while retaining
  the shared public shell, heading scale, theme colors and explicit Toggle names.
  Removed the retired GlobalPricingDialog; shared overlay inventory is now 90.
  Source/interaction regression is recorded separately from live visual acceptance.

- 2026-12-02: retired Channel Operations, Priority Scheduling and Profit
  Operations, including the unused UpstreamChannelOperations wrapper. Current
  view inventory is 127; historical entries below describe earlier versions.
- Existing announcement integration includes
  `frontend/src/components/admin/announcements/AnnouncementQQDialog.vue`.
  It uses the shared dialog and form controls; live visual acceptance remains
  separate from source coverage. Current shared overlay inventory is 90.

- Profile edit/password/passkey forms, TOTP setup/disable dialogs, user-attribute
  editor and MCP consent form now reuse query-controls. Native consent booleans,
  permission choices and security validation are unchanged. Thirteen related
  suites / 104 tests, i18n/type checks and Vite build pass. Chrome profile
  desktop and 390px layout checked;
  no credentials entered or settings saved. Local 2FA/Passkey are disabled,
  so enabled dialogs and populated MCP consent remain visually unverified.

- Account create/edit forms now reuse query-controls underline styling. Bedrock
  region uses searchable common Select with all 23 original values preserved;
  selected region submission is covered by a new test. Account suites: 133 tests
  pass; i18n/type/Vite build passes. Chrome create dialog checked at desktop and
  390px; searchable Sydney region verified. Draft dismissed without submission.
  Edit populated-state visual verification remains pending.

- QQ site/image AI, group admins, moderation and reward-item forms now reuse
  query-controls. Removed reward-item decorative left border. Native required
  controls and their validation behavior remain intact. Site/image suites pass
  15 tests; parent QQBotView suite passes 43 tests. Local backend 404s still
  prevent populated QQ visual verification.

- Image Studio screenshot correction: model/channel controls and gallery search
  now use 14px underline styling; optimization switch matches the square-thumb
  shared switch proportions. Removed desktop center divider and tightened
  section spacing. Mobile fields stack with 44px targets. Chrome desktop and
  390px disabled/empty state visually verified; final search styling rechecked
  on desktop. Five model-panel tests and TypeScript/Vite build pass. Generation
  is disabled in local bootstrap, so enabled/populated generation remains
  unverified. No model requests made. Broader ledger gaps remain open.

- Growth task type/period/preset controls and shared growth reward editor now
  use common Select and query-controls; removed the reward editor's decorative
  left border. All five reward-editor parents pass save locks explicitly.
  Unchanged reward/task/milestone type selections preserve entered amounts,
  targets and repeat settings instead of resetting them. Amount boundaries,
  period exclusions, persisted locks and independent task saves remain tested.
  Full frontend run: 541 files / 4274 tests pass. Subsequent same-value guards
  verified with 72 related tests; final i18n check, vue-tsc, Vite build and
  touched-file diff checks pass. Populated QQ visual checks still pending due
  to local backend 404s. Native controls remain in coupon/member pickers,
  reward items, group/moderation and image/site AI configuration.

- QQ ranking places, check-in milestone kinds and autonomous reply modes now
  use common Select inside query-controls sections. Numeric ranks, milestone
  repeat reset/persisted locks and save-time locks retained; autonomous selector
  receives the parent saving state explicitly. Three suites / 110 tests pass,
  including pending-save/failure unlock coverage. i18n check, vue-tsc, Vite build
  and touched-file diff checks pass. Chrome confirms configuration, check-in and
  ranking APIs still return 404 locally: populated visual checks remain pending.
  No settings saved or rewards issued. Growth reward selectors remain native.

- Account create/edit Gemini tiers, Vertex locations and Grok media eligibility
  now use common Select. Vertex locations remain searchable with regional labels;
  existing submitted values and Grok loading lock are retained. Three related
  suites / 135 tests pass; production build (including i18n and type checks)
  passes. Populated dropdown visual checks remain pending. Bedrock region and
  remaining QQ subforms still need migration; this is not project completion.

- System settings now apply shared query-controls to the settings form and use
  common Select for stream-timeout action, OIDC token auth, fingerprint signal
  type, Grok upstream region, TTFT measurement and custom-menu visibility.
  Existing values retained; selectors locked during their corresponding saves.
  Chrome desktop TTFT dropdown and 390px Grok region dropdown visually verified;
  no settings saved. Full frontend regression: 541 files / 4273 tests pass,
  vue-tsc and Vite production build pass. Other tabs/dark states still require
  broader visual coverage; native selectors remain in account and QQ subforms.

- Group create/edit copy-account sources now use common Select, preserving
  numeric IDs, multi-add, deduplication and disabled selected options. Chrome
  create dialog opens/cancels correctly; local groups have no source accounts,
  so populated source-menu verification remains pending. Shared selection-row
  styling now serves lottery pools and experiment history. Controlled experiment
  configuration and reports use flat sections and common selectors; current
  router does not register this view, so it is source-only work, not live-page
  completion. Six related suites / 39 checks pass (including eight source
  contracts); vue-tsc and Vite build pass. No experiments started.

- QQ configuration image size/format, overview diagnostic group, chat preview
  group and reward record status now use common Select and query-controls.
  Capability checks, changes and history use flat divided sections. Saving
  locks and group/member invalidation retained. Failed initial configuration
  loading no longer shows a simultaneous perpetual loading message.
  Four suites / 72 tests, vue-tsc and Vite build pass. Chrome configuration
  route returns HTTP 404 from the local backend, so populated visual validation
  is pending. No QQ settings saved, messages sent or paid probes triggered.

- Lottery admin pool/prize forms now reuse common Select and Toggle controls,
  explicit saving locks and query-controls. Pool selection is a content row,
  not an oversized action button. Chrome verified existing pool editing and
  dropdowns at desktop and 390px; drafts cancelled without saving. Account
  create/edit cache TTL selectors also use Select. Request capture target/type
  and segment controls use Select; target type reset and numeric submission
  verified. Four related suites / 147 tests, vue-tsc and Vite build pass.
  Request capture and account TTL live visual checks remain pending.

- Ticket conversation redesign: bounded message column, local-date separators,
  metadata outside bubbles, role-relative outgoing alignment, and a unified
  reply composer with recipient and accessible character count. Existing
  reply/close/status APIs and draft behavior retained. Ticket suites: 20 tests
  pass; vue-tsc, Vite production build and touched-file diff checks pass.
  Chrome verified all three queues render, but all are empty locally; populated
  conversation visual validation remains pending. No live replies submitted.

- Ticket management and user conversations share a revised flat inbox layout:
  underlined queue navigation, separated list/conversation surfaces, compact
  filters, wrapped subject previews, lighter reply composer and role-relative
  outgoing bubbles. Current operator messages align right in both admin/user
  views. Ticket suites: 19 tests pass; vue-tsc and diff checks pass. Chrome
  desktop and freshly loaded 375px empty queue verified. Live populated chat
  and dark-mode visual checks remain pending; no ticket or reply was created.

- Channel pricing and legacy monitor query toolbars now reuse GroupsView's
  filter-toolbar/group-filter-toolbar/filter-grid/filter-actions classes.
  Chrome verified both empty list views; seven suites / 33 tests passed.
  Global pricing billing mode now uses common Select with explicit saving
  lock. Monitor V2 settings use flat sections and a compact summary grid;
  three panel suites / nine tests and vue-tsc pass. Panel visual audit pending.

- Quota reset mode/day/hour/timezone and notification unit controls now reuse
  common Select. Reset fields use the existing query-controls baseline in a
  responsive two/four-column grid with labels kept beside their controls.
  Missing fixed-schedule defaults, preservation of existing schedules, numeric
  hour values and percentage bounds are covered. Quota/create/edit suites:
  135 tests pass; vue-tsc and touched-file diff checks pass. Live responsive
  quota layout and dropdown verification remain pending.

- Account upstream-channel, quality-judge group and model-protocol rule selectors
  now reuse common Select. Channel loading remains lazy with an in-flight guard;
  selected channels outside the loaded page remain visible. Numeric IDs and
  preferred/extra protocol swapping are covered. Four suites / 11 tests,
  vue-tsc and touched-file diff checks pass. Chrome verified the populated
  protocol menu in the Command Code create-account dialog and cancel focus
  restoration. No account created or configuration saved. Live upstream/group
  menus and narrow-screen protocol rules remain pending.

- Latest frontend full regression after the batch-image dialog update:
  539 test files / 4264 tests pass (47.56s), recorded in
  /tmp/aivoza-ui-full-regression.log. This verifies behavior regressions;
  it does not replace the remaining rendered page/dialog audit.

- Batch image creation key/model/format/output-count controls now reuse common
  Select; numeric bindings and loading/empty-model locks retained. Query bar
  uses the existing query-controls baseline. Removed redundant prompt-editor
  outer border and obsolete native-select sizing override. Two action/draft
  regression tests, vue-tsc and touched-file diff checks pass. Live dialog
  layout and menu checks remain pending.

- Priority scheduling strategy, latency handling, finance window and mobile
  candidate page-size selectors now reuse common Select. Configuration controls
  explicitly follow saving state so portaled menus cannot bypass fieldset locks.
  Numeric window/page-size bindings retained. Priority view/filter/reading/
  quantile plus Select keyboard suites: 41 tests pass; vue-tsc and diff checks
  pass. Live strategy/mobile candidate menu validation remains pending.

- Help center client/group/model/shell/auth-mode selectors now reuse common
  Select. Group/model/shell controls use the existing query baseline; removed
  native-select-specific typography and border overrides. Tests distinguish
  desktop client buttons from the mobile dropdown and preserve configuration
  updates. Chrome at 390px verified populated model menu, search and viewport
  bounds; viewport restored. No API probe or configuration write performed.

- Email broadcast preset/audience/role/test-language, email template event/locale,
  and support-contact icon selectors now use common Select. Labels retain IDs
  and accessible names. Preset/audience estimate and contact-icon regressions
  added; confirmation and restore-pending behavior remain covered. 19 tests,
  vue-tsc and touched-file diff checks pass. Chrome desktop verified broadcast
  menu above the dialog and focus returning to New Task after closing; no task
  or test email was sent. Template/support live menus and narrow dialog pending.

- Supplier import provider/key selectors and remote-key dialog group selector
  now use common Select with credential/key availability retained. User recharge
  coupon selector retains null/no-coupon and numeric IDs; redemption history
  page size uses the shared query baseline. Relevant regression: 49 tests pass,
  including coupon quote/order payload, key confirmation/pending dismissal,
  redemption size rollback and stale responses. vue-tsc and diff checks pass.
  Chrome at 390px verified redemption menu remains within viewport and selecting
  50 updates the control; viewport restored and audit tab closed. Import/payment
  populated menus remain unverified in the live app.

- Channel key onboarding platform/group, QQ community group, and coupon
  kind/currency/template selectors now reuse common Select. Numeric group and
  template IDs are retained. Coupon submit explicitly rejects an unset template
  after replacing native required selection; draft changes do not issue coupons.
  Tests cover explicit account creation, group reads without saves, coupon
  recipient deduplication and ambiguous-failure idempotency: 19 tests pass.
  vue-tsc and touched-file diff checks pass. Chrome desktop verified community
  group selector baseline, spacing and switches without changing configuration.
  Onboarding/coupon rendered menus and mobile layouts remain to verify.

- Profit analytics model scope, dimension, sort and direction now use common
  Select. Field labels retain their existing spacing through profit-query-field.
  Mature supplier status, site type and authentication mode use common Select,
  including the editor dialog. Added draft-only credential-field regression.
  Targeted suites: 37 tests pass; vue-tsc and touched-file diff checks pass.
  Chrome desktop verified profit filter baseline and open selected menu.
  Local profit data request displayed its failure state, so populated results
  are not visually verified. Supplier dialog visual verification remains open.
  Full frontend regression after these changes: 538 files / 4260 tests pass
  (2026-11-29; /tmp/aivoza-ui-full-regression.log). This is not full visual signoff.

- QQ task and moderation record filters now reuse common Select and the group
  management query-controls baseline. Existing tokens are unchanged. Filters
  still apply on Search; member identity/required validation remains unchanged.
  Job records, member entry points and Select keyboard suites: 27 tests pass.
  vue-tsc and touched-file diff checks pass. Live browser verification pending.

- Mobile sorting focus follow-up fixed: sorting controls now remain mounted
  while only rows switch to the loading skeleton. Chrome at 390px confirmed
  Enter on the direction button and End/Enter in Select retain focus after
  server refresh. Added mounted identity/focus regression; 28 tests pass.
  Test initialization now awaits the existing deferred initial-sort setup.
  This resolves the previously observed refresh focus issue for nonempty results.

- Mobile DataTable sort selector now uses common Select and the same query
  baseline as group management. Client/server sort regression plus Select
  keyboard suites pass: 27 tests. Chrome at 390px verified the open menu fits,
  Home/Enter changes the field and direction button toggles ascending/descending.
  Viewport restored. Server-loading refresh currently returns focus to the page;
  follow-up required for focus restoration after controls remount.
- Registration protection record/status selectors now use common Select.
  Ten tests and typecheck pass; Chrome verified source-kind changes reveal the
  status selector. Channel operations channel/assignment selectors also use
  Select with numeric IDs; 19 tests and typecheck pass, with assignment remaining
  draft-only until its action is pressed. Populated channel visual check pending.
- Shared query styling now applies to explicit query-controls outside app-main,
  including teleported balance-history and cleanup dialogs. Nineteen tests
  pass; Chrome verified balance-history baseline/open menu without mutations.

- Reference-source rollout: announcement, redeem and shared ticket query areas
  now opt into the same query-controls CSS used alongside group-management
  filter-grid, preserving existing layout and handlers. Three suites / 18 tests
  pass; Chrome confirmed announcement search baseline and open status menu.
- Model-plaza search, user/admin usage granularity, ops alert filters and OpenAI
  token statistics filters now use that same query-controls contract. Five
  suites / 44 tests pass. Chrome confirmed usage granularity at desktop and
  390px; viewport restored and audit tab closed. Added its missing granularity
  accessible name. Ops/plaza rendered follow-up remains pending.

- Chrome live verification of user management: desktop toolbar and populated
  one-user list use compact shared actions. Create-user modal has measured
  14px / 36px / 8px-radius submit button, transparent border and no shadow.
  At 390x844 its fields and footer fit in both light and dark themes. The
  populated mobile More menu stays within the viewport with readable semantic
  action colors. Escape closes the menu. Drafts closed without submission;
  light theme and original viewport restored, audit tab closed. This covers
  these controls only, not all other dialogs or populated account menus.

- Account action menu now uses the shared workspace-option styling without a
  scoped duplicate that changed hover/focus colors and overrode quota-reset
  warning text. Shared button and account-menu suites pass: 3 suites / 39 tests.
  This is a CSS-only consolidation; populated live visual checks remain pending.

- Vue template-structure audit identified the active prompt-audit endpoint
  toggle as a remaining handwritten switch. It now reuses common Toggle with
  the existing endpoint-name label and draft update handler. Added regression
  checks that only the target enabled flag changes, credentials remain intact,
  parent props are not mutated and no probe event fires. Five prompt-audit
  suites / 31 tests and typecheck pass. Populated endpoint visual coverage is
  still pending; no live node or security settings were changed.

- Sidebar breakpoint follow-up: Chrome confirmed desktop-to-768px transition
  settles with the drawer hidden and content using the available width. Opening
  and closing the drawer restores focus to the header trigger. The previous
  frame showed a transition in progress, not a persistent sidebar offset.
  Static class audit found three missing base btn classes (two header menu
  variants and drawer close); all now inherit shared icon sizing/focus styles.
  Ten layout suites / 82 tests and typecheck pass. Browser viewport restored;
  drawer left closed. Post-change visual sizing remains to be rechecked.

- Pagination now owns wrapping/gaps in its component instead of combining
  space-x margins with external gap overrides. Statistics, page-size and jump
  groups wrap independently; page buttons are width-contained. Five suites /
  25 tests and typecheck pass. Chrome verified the existing one-row group list
  at 1024x768 and 768x900; viewport restored, no records changed. Multi-page
  populated visual coverage remains pending. Sidebar behavior after crossing
  the desktop breakpoint requires a separate follow-up.

- Dark-mode live follow-up: settings navigation, save control and coupon forms
  verified at desktop and 390x844, including readable empty state and wrapping
  labels. Original light theme and viewport restored; no settings submitted.
  Full frontend regression ran 538 suites / 4256 tests: 537 suites / 4255 tests
  passed, with one stale CSS-contract regex rejecting the combined button/tab
  selector. Updated that regex to accept selector lists while retaining its
  min-height assertion. Targeted contract/button rerun: 2 suites / 23 tests pass.
  This resolves the observed test failure, not remaining populated UI coverage.

- Clearable Select reserves space on its text span rather than the entire
  trigger, keeping the dropdown arrow at the right edge beside the clear icon.
  Chrome verified a group-create draft with a selected reasoning limit at
  desktop and 390x844: both icons remain aligned, clear restores the unlimited
  placeholder, dependent over-limit control disables and focus returns to the
  trigger. Draft closed without submission; viewport reset. Select and keyboard
  suites pass. Dark visual coverage remains pending.

- Shared Select clear controls now use standard ghost icon buttons, centered
  with inset/margins so global button transform resets cannot displace them.
  Select menus and generic dropdowns use light single borders without shadows;
  options share 14px type, compact desktop spacing and 44px coarse-pointer
  targets. Filter/chart overrides no longer shrink controls to 12/13px. Seven
  suites / 47 tests (including clear and keyboard cases) and full frontend build
  pass. Chrome verified the user usage page dropdown, selected state and Escape
  focus restoration. Clear-control mobile/dark visual checks remain pending.

- Coupon management now places the full-width template list above two parallel
  forms on desktop, stacking the forms on mobile. Row edit uses the shared
  inline button with icon and template-specific accessible name. Empty lists
  render outside the minimum-width table so the message remains centered at
  390px. Chrome verified desktop form columns, mobile fields/actions and the
  corrected empty state. Existing component test and typecheck pass; populated
  list and dark-mode visual checks remain pending. No templates or coupons were
  created. The inactive HarvestFlow route was reconfirmed absent; experimental
  edits from this batch to that orphan view were undone.

- Studio reference-image removal is now a visible shared icon button below each
  thumbnail instead of a 20px hover-only clickable span. It has a translated
  accessible name and avoids starting thumbnail drag from the action. Preview
  controls reveal their overlay and focus indicator for keyboard users. Studio
  build and 43 suites / 607 tests pass; these do not prove populated composer
  visual/drag interaction coverage, which remains pending. No input images or
  account/channel configuration were changed during this source-only batch.

- Payment provider cards and configuration dialogs now reuse common Toggle
  through their existing adapter, replacing the separate 36x20 round switch.
  Labels use 14px text and can wrap. All 15 payment suites / 133 tests and
  typecheck pass, including controlled field events and disabled-fieldset
  protection. Chrome verified an unsaved provider dialog at desktop and 390x844:
  refund-dependent control appears correctly, switches wrap, footer stays
  reachable. Closed the draft and reset viewport without saving settings or
  creating providers. Populated provider-card and dark visual checks pending.

- Proxy subscription-source selection now uses shared ghost-button geometry,
  focus and pressed state; removed its independent left border and card state
  styles. Source labels inherit selection color and action icons align at the
  top. Four suites / 43 tests, typecheck and production build pass. Chrome
  verified the existing desktop proxy configuration dialog and cancelled without
  saving. No sources are configured locally, so populated source selection and
  its mobile/dark visual coverage remain pending.

- Settings navigation now uses shared ghost buttons and 18px icons. Removed
  scoped 13px/min-width styling, underline/pseudo-element decoration and obsolete
  dark shadow overrides; retained sticky save dock and responsive wrap/scroll.
  Two suites / 71 tests and typecheck pass. Chrome verified desktop and 390x844
  layout, reachable save button, and ArrowRight selection/focus on the next tab.
  No settings saved; viewport reset and temporary tabs closed. Dark navigation
  visual check remains pending.

- Studio profile menu uses shared quiet/menu/icon actions and menu surface,
  removing its separate blue row style, heavy shadow and 20px action targets.
  Profile names are native focusable buttons with selected state; drag handlers
  remain on rows and copy/delete actions stay separate. Expanded state added to
  menu trigger; aria-disabled tooltip actions share disabled opacity. Studio
  build and 43 suites / 607 tests pass; these suites do not provide live profile
  menu visual coverage, which remains pending. No profiles/credentials changed.

- Shared tab geometry now lives alongside action-button geometry in flat-theme,
  overriding legacy text-xs/padding utilities still present in 13 chart/ops
  controls. Tabs share 14px type, icon size, focus and touch sizing; selected
  state follows hover without adding borders/shadows. Six suites / 43 tests
  including chart and ops controls pass; whitespace check passes. Live chart
  responsive/dark verification remains pending.

- Live Chrome check: account-create API-key draft quota section renders cleanly
  at desktop and 390x844, with readable wrapping, aligned switches, contained
  inputs and reachable fixed footer. Mouse collapse and Enter-key expansion both
  update the disclosure correctly. Cancelled the draft without credentials or
  submission, reset viewport and closed temporary tab. This clears create/quota
  responsive coverage only; populated edit/bulk dialogs and notification-enabled
  rows still require separate visual coverage.

- Quota limit/notification controls reuse common Toggle; notification switches
  receive dimension-specific translated labels. Removed quota card outer frame;
  collapse is now a keyboard-operable shared button with expanded/controls state.
  Added regression coverage that collapse preserves limits and disabling alone
  clears original reset/limit fields, while notification toggling preserves its
  threshold. Three suites / 134 tests and typecheck pass. Populated responsive
  quota UI remains pending visual validation; no account configuration saved.

- Create/edit/bulk-edit account dialogs now use the shared Toggle for 55 former
  handwritten switches. Preserved original update handlers, disabled conditions,
  IDs and test IDs, including the dedicated long-context billing handler; added
  translated accessible labels. All 39 account suites / 718 tests pass after the
  replacement, plus full production build, typecheck and diff whitespace checks. Live populated-account
  visual verification remains pending. No account credentials/config were changed.

- Shared tab controls now use quiet spacing, no outer frame, no selected border
  or shadow, stable weight and explicit keyboard focus. Removed usage-panel
  underline overrides; key expiration choices use shared ghost buttons. Six
  suites / 85 tests and full frontend production build pass. Chrome verified
  unsaved key expiration selection and compact modal footer; draft cancelled
  and temporary tab closed. No keys created/changed. Broader tab mobile/dark
  visual coverage remains pending.

- Admin usage token/cost detail triggers use shared compact icon actions, removing
  separate blue circular hover styling. Error passthrough list uses the common
  Toggle component with a rule-specific accessible label. Tests locate semantic
  controls instead of obsolete CSS classes; pending-click server state, failed
  toggle recovery, tooltip focus/escape and billing details remain covered.
  Three suites / 57 tests and frontend typecheck pass. Populated live row-height
  and modal visual checks remain pending; no usage or rule data changed.

- Settings API/general/Agent tabs now reuse the existing themed switch track and
  thumb for 13 toggles, with 44px hit height and non-shrinking width. Key visibility
  uses a shared icon action with a keyboard-accessible pressed state and label;
  the input reserves room for it. ZIP route manager trigger uses a shared quiet
  action. Studio build and 43 suites / 607 tests pass. Settings persistence and
  locked-state conditions unchanged; no actual keys or preferences were edited.
  Live visual verification of these settings remains pending.

- Agent workspace conversation, message and mobile-header controls now use shared
  action variants. Conversation actions are visible without hover and no longer
  clipped by fixed 24/72px containers; message actions wrap instead of forcing
  min-content width. Selected conversations expose pressed state; favorite icons,
  disabled conditions and destructive confirmations are preserved. Hidden scroll
  action uses visibility so it cannot retain an invisible keyboard focus target.
  Studio build and 43 suites / 607 tests pass. Populated Agent desktop/mobile
  visual verification remains pending; no conversations were created or deleted.

- Composer clear-images, clear-text, expand and image-reference choices now use
  shared actions. Removed the dashed clear tile, 8px caption and independent blue
  option palette; input text reserves 64px for the larger icon hit areas. Studio
  production build and all 43 suites / 607 tests pass. Actual composer remains
  unavailable in the current no-channel environment, so its visual check is
  pending. Dark user toolbar, filter menu and unsaved create-user modal were
  inspected in Chrome; theme restored to light and temporary tab closed. No user
  record or configuration was saved.

- Endpoint copy/speed-test actions, version trigger and CAPTCHA trigger now use
  shared button variants. Endpoint rows use separators instead of individual
  boxes; version trigger exposes expanded state and retains its update dot.
  CAPTCHA behavior and verified status are unchanged. Full frontend regression
  passed 537 suites / 4252 tests before this batch; the five affected/shared suites
  pass 29 tests afterward, along with typecheck and the full production build.
  Current key-page settings do not expose endpoint controls, so their live
  visual validation remains pending. No key changes, clipboard copies, version
  updates or CAPTCHA challenges were triggered; temporary tab closed.

- User/admin ticket status choices and lottery pool choices now use shared
  ghost buttons; removed custom underline/border styles. Ticket choices wrap.
  Channel-status error disclosure uses shared option focus/hover, explicit
  expanded state and a flatter separated list. Three suites / 25 tests plus
  typecheck pass. Browser verified ticket filtering and admin desktop layout;
  390px DOM geometry confirms 14px/36px controls, wrapping and no horizontal
  overflow. Narrow screenshot capture was incorrectly scaled, so visual signoff
  remains pending alongside populated lottery/error lists. No tickets or lottery
  actions submitted; viewport reset and temporary tab closed.

- Account-edit Codex image-tool choices now use shared option styling with
  accessible pressed states and check marks, removing the nested sky frame and
  four independent selection palettes. Descriptions and status badges remain.
  Check-in shortcut uses shared ghost styling in checked, available and pending
  states; its existing icon/text state remains. Account-edit 78 tests, header /
  check-in 38 tests and typecheck pass. Live populated-account and check-in
  visual validation still pending; no account settings or rewards changed.

- Added a shared inline action size (28px desktop, 44px coarse pointer) with the
  same 14px typography, focus, radius and semantic colors as standard buttons.
  Account priority, model-tag removal and key-IP blocking use this size; priority
  steps remain visible instead of requiring hover. Supplier selector pagination
  uses standard buttons and its redundant outer frame was removed. Six suites /
  43 tests and typecheck pass, including priority bounds/save, tag keyboard input,
  blocking and shared-style coverage. Live account list is empty, so populated
  row height and coarse-pointer visual validation remain pending. No accounts
  or blocking rules changed; temporary browser tab closed.

- Channel-dialog platform choices, payment-page tabs and recharge-bonus modes
  now use shared ghost buttons and semantic selected states. Channel choices
  wrap; removed redundant per-page underline/border styling and platform-colored
  text while retaining brand icons. Browser review verified channel switching
  and dialog layout on desktop and 390px width using an unsaved draft; nothing
  was submitted. Updated model-sync tests to locate semantic choices instead
  of the removed styling class. Six suites / 60 tests and frontend typecheck
  pass. Payment/bonus live and dark-mode visual review remain pending. Viewport
  restored and review tab closed.

- Mask-editor close/help/save/remove and brush/history/view actions now share
  button geometry, semantic colors and pressed states. Header and toolbar wrap
  at narrow widths, with extra canvas clearance for a two-row mobile toolbar.
  Composer desktop/mobile attach, submit/stop and upload-menu actions share
  variants; removed the conflicting desktop 40px override. Upload limits now
  expose native disabled state as well as the existing click guard. Build and
  all 43 suites / 607 tests pass. Live browser confirms no available image
  channel, which hides the composer; editor/composer visual validation remains
  pending. No channel configuration or image data changed; review tab closed.

- Task-card actions and detail-dialog copy, retry, download and close controls
  now share button geometry and semantic colors. Image navigation/download
  overlays share a dark surface with a white keyboard focus indicator; previous
  and next controls have localized accessible names. Error actions wrap on
  narrow screens. Lightbox navigation shares the same overlay buttons, and its
  replace/edit toolbar uses a compact wrapping shared surface and button variants.
  Studio build and 43 suites / 607 tests pass after translation and Lightbox edits.
  Populated-task desktop/mobile/dark visual review remains
  pending; no tasks were generated, retried, deleted or downloaded.

- Studio header actions and desktop/mobile mode choices now use shared buttons
  and pressed states, with redundant segmented frames removed. Help close and
  image-menu actions use shared icon/menu alignment. Task/collection batch bars
  use a flat surface and wrapping shared actions instead of multicolor icons
  and heavy shadows; delete retains its semantic color. Build and all 43 suites /
  607 tests pass. Live populated-task and standalone-header visual checks remain
  pending; no downloads, installations or task mutations were performed.

- Studio Select uses the shared menu surface and semantic selected options;
  inline edit/delete actions share button geometry. Search/filter controls use
  36px desktop / 44px coarse-pointer sizes instead of the search-only override.
  Browser review confirms the compact filter menu, selected state and Escape
  dismissal. Added regression coverage that option actions do not select the
  option. Build and 43 suites / 607 tests pass; broader responsive/dark coverage
  remains incomplete. Temporary review tab closed; no task data changed.

- Custom-provider modal actions, favorite picker and collection-card actions
  now use shared buttons. Picker action groups no longer clip to fixed widths;
  default favorites retain filled-star indicators. Removed the card-specific
  44px override so desktop/coarse-pointer sizes share the common rule. Primary
  actions now use action foreground tokens instead of white text, correcting
  contrast on dark-mode pale-rose fills. Build and 43 suites / 606 tests pass;
  live favorite-picker/provider states and dark contrast screenshots pending.

- Studio settings navigation and data actions, import-link choices, ZIP route
  completion, support close and confirmation-dialog actions now share button
  variants. Warning and destructive actions retain semantic colors, and confirm
  delays/submission guards are unchanged. Studio build and all 43 suites / 606
  tests pass, including confirmation focus and repeated-submission coverage.
  Live browser review of these dialog states remains pending; no credentials
  were copied and no data import/export/deletion was performed.

- Studio task-detail footer, conversation-history actions and collection manager
  now share quiet/primary/icon/danger buttons. Removed fixed-width clipping from
  collection action groups and hover-only history actions; native disabled and
  existing confirmation handlers remain intact. Desktop and 390px live collection
  dialog review confirms all three actions and footer are visible. No collection
  data was modified; viewport reset and temporary tab closed. Production build
  and all 43 suites / 606 tests pass. Detail/history live states are still pending.

- Image studio shared quiet actions now match 14px / 36px / 8px button tokens,
  with selected and primary variants. Size-picker modes, ratios, resolution
  tiers and footer actions use them instead of blue borders/shadows. Studio
  production build and all 43 suites / 606 tests pass. Live account currently
  has image generation disabled, so the size dialog was not visually exercised.
- QQ module navigation and records/member subnavigation now use shared ghost
  links with aria-current selection. Desktop and 390px browser review confirms
  selected colors, 36px height and wrapping; viewport restored and temporary
  tabs closed. Local QQ config returns 404, so data flows were not verified.
  QQ bindings delegates dark styling to shared components; its coverage contract
  now records that explicitly. Focused frontend suites: 38 tests pass; typecheck
  passes. Remaining full-project visual coverage is still incomplete.

- Fresh full regression after the QQ activities correction: all 537 suites /
  4251 tests pass. Shared table sorting controls, dismissible new-feature
  notices and temporary account-status detail buttons now use shared button
  geometry and focus/hover styling. Status badge colors remain semantic; table
  sorting has flush inline padding to preserve column alignment. Focused table,
  status and visual-contract suites: 40 tests pass. Live visual review of these
  controls and remaining whole-project coverage are still pending.

- Full frontend regression: 536 suites passed; one visual-coverage assertion
  failed because QQ activities no longer carries local dark utilities. Replaced
  its remaining fixed-gray help text with a semantic token and documented its
  AppLayout/shared-theme delegation in the coverage test. Focused rerun: 98 tests
  pass. Removed unused platform-color import after typecheck reported it; final
  typecheck passes. A fresh full-suite pass after this correction is pending.
- Live key-create modal review at desktop and 390px exposed heavy provider
  tiles. Replaced their borders/rings and large icon blocks with compact shared
  options while preserving native radio selection/disabled semantics. Narrow
  screenshot after edits confirms compact options and visible footer controls.
  No key was created or changed; viewport restored and temporary tabs closed.
  Smart-route strategy panel was disabled by current settings and not visually
  exercised. Global visual coverage remains incomplete.

- Proxy picker trigger/options and backup archive date trigger now share button
  and workspace-option styling. Removed proxy-specific geometry, open ring and
  selected colors while keeping search/test actions and Escape focus behavior.
  Registration protection section choices use wrapping shared pressed buttons.
  Proxy/backup suites: 19 tests pass; registration suite: 5 tests pass; typecheck
  and scoped diff checks pass. Live browser/mobile checks for this batch pending;
  no proxy connection probes, backup runs or protection changes were performed.

- Smart-route mode and strategy choices now use shared ghost buttons and rose
  icons. Candidate rows and the rate-guard section have lighter framing; the
  guard uses the common labeled Toggle. Key group menus no longer override
  workspace selected colors. New component tests cover guard limit preservation,
  disabled mode and strategy state. Initial test mock omitted createI18n; fixed
  the mock and reran: 2 suites / 35 tests pass. Typecheck and scoped diff checks
  pass. No live key changes; browser/mobile review for this batch is pending.

- Create-account advanced Gemini OAuth and direct/Mihomo choices now use shared
  ghost buttons with aria-pressed, removing heavy borders and separate color
  rules. Payment provider dialog and list type/mode buttons no longer override
  shared selected colors. Four suites / 80 tests pass; added proxy draft-selection
  regression and reran create-account suite / 54 tests pass. Typecheck and scoped
  diff checks pass. No account creation or live provider mutation performed;
  browser/mobile visual verification for this batch remains pending.

- Recharge quick amounts, admin redemption expiry choices and domestic-provider
  URL presets use shared ghost buttons. Provider presets now expose aria-pressed.
  Key usage modal client/shell choices and authentication radios use the same
  contract; removed its redundant local selected-state CSS. Recharge bonus badge
  retains secondary typography. Three suites / 49 tests pass, final amount/key
  rerun / 48 tests pass; typecheck and scoped diff checks pass. Provider presets
  have no existing dedicated component suite; live and mobile visual review of
  this batch remains pending. Dynamic button audit found more legacy controls.

- Payment method categories and method choices now share ghost buttons, including
  disabled and aria-pressed states; the selected checkmark participates in layout
  instead of overlaying method text. Model plaza copy actions use shared icon
  buttons. User dashboard shortcuts use shared geometry, smaller consistent rose
  icons, tighter spacing and a quieter section header. Three focused suites:
  51 tests pass; final shortcut rerun: 5 tests pass; typecheck and diff checks pass.
  Live visual/mobile checks for these components remain pending. Static-only
  button audits miss dynamic classes; dynamic bindings require further review.

- Browser review of admin dashboard at desktop and 390px width confirms shared
  quick-action typography (14px), transparent borders and no shadow. Stable
  narrow layout has no document horizontal overflow; initial resize transition
  was allowed to settle before measurement. Restored viewport and closed only
  the temporary review tab. Other pages still require responsive review.
- Account operations and QQ activities, records and settings tabs now use shared
  ghost-button geometry and aria-selected styling, preserving keyboard handlers
  and panel associations. QQ settings, activities, records and member-entry
  suites: 129 tests pass; typecheck and scoped diff checks pass. These tab changes
  have not yet received live visual verification.

- User order tax-payment choices, batch-image job titles, desktop alert detail
  actions, and admin payment dashboard date selectors now share ghost-button
  geometry, focus and selected states. Removed payment choice rings/borders and
  bespoke date-selector underlines; image preview targets retain their image
  sizing. Invoice, batch-action and alert suites: 18 tests pass; pressed-state
  suite: 8 tests pass; typecheck and scoped diff checks pass. Payment navigation
  was exercised with mocked checkout links only. Browser/mobile review remains
  pending for these changes, and project-wide visual coverage is incomplete.

- Admin dashboard quick actions and metric selectors now use shared ghost
  buttons, with independent blue/green blocks and selected-color overrides
  removed. Check-in tier removal uses shared icon geometry with an auto-width
  grid column; settings affiliate user choices use shared workspace options.
  Four focused suites / 68 tests and typecheck pass. Added dashboard pressed
  state coverage and check-in icon-class assertion. Live visual and mobile
  verification for this batch remain pending; global cleanup is not complete.

- Usage filter clear actions now use shared icon buttons (local CSS retains only
  positioning). Payment-provider limit disclosure uses a shared ghost button;
  user-key group options use shared selected-state styling rather than local
  color classes. Added clear-button and payment-disclosure assertions; 36 focused
  tests pass. Full frontend regression after these and preceding button changes:
  536 files / 4245 tests pass; typecheck passes. This round has no live visual
  verification, and global visual/mobile audit remains incomplete.

- Lottery pool selection and record filters now use shared ghost buttons and
  pressed states instead of bespoke edge borders. Group distribution metrics
  and breakdown actions use the same button geometry and neutral colors.
  Three focused suites / 18 tests and typecheck pass. Chrome review verified
  the populated lottery page and record switching (14px, 36px, transparent
  border, pressed state updates). No lottery settings were saved and no draws
  were performed; temporary tab closed. Group chart and mobile review pending.

- Monitor multi-select filters now share ghost triggers and workspace option
  styling with group-form language menus. Removed local heavy shadows, borders,
  tiny compact typography, and independent selected colors. Shared options now
  style aria-selected/aria-pressed states. New monitor tests exercise selection,
  deselection, clear, Escape, outside click, and both compact modes. Nine focused
  suites / 51 tests pass; typecheck passes. Browser/mobile visual review remains
  pending; no live monitoring requests or group changes were performed.

- Continued shared button cleanup in cache-test retry/detail/history controls,
  scheduling retry, ticket email copy, email verification resend/back controls,
  and both key-usage date-range selectors. Removed independent colors, sizing,
  and underlines while retaining disabled, expanded, and pressed states.
  Seven focused suites pass (62 tests), including pressed-style contract checks;
  typecheck passes. No live requests, email sends, or probes were triggered.
  These changes still need live browser/mobile visual review; this is not a
  claim that the full-project visual audit is complete.

- Scheduled test plan/result disclosures and pricing entry toggles now use
  shared ghost buttons. Fast-policy and offline-withdraw user results use the
  shared workspace-option surface. AI operations and controlled-experiment
  histories drop individual borders; harvest event filters use shared pressed
  styling. Interaction selectors for scheduled results now use aria-controls
  rather than presentation classes; added option and selection-style assertions.
  Focused suites: 44 tests pass. Full frontend regression: 535 files / 4238 tests
  pass; typecheck passes. Chrome pricing-draft review confirmed working collapse
  and a 36px button, but found a nested 12px title. Updated that title and empty
  model label to 14px, then reran both pricing suites (19 tests pass). The full
  regression predates only this final typography adjustment. Draft cancelled
  without saving, temporary tab closed; final title change and other modified
  panels still need live/mobile review. Global visual coverage remains incomplete.

- Monitor check/protocol/provider choices, key picker actions, OAuth advanced
  disclosure, chart zoom resets, account statistics/test dialog footer actions,
  test output copy, and Grok diagnostic disclosures now reuse shared buttons.
  Removed independent selection-color helpers and test-result-dependent action
  colors; results retain their separate status presentation. Added shared-class
  assertions to template selection interaction coverage. Seven focused suites /
  133 tests pass; scoped diff check passes. Live Chrome review of the monitor
  form confirmed selected choices and 14px / 36px / 8px provider buttons. Form
  cancelled without saving or probing; temporary browser tab closed. Other
  changed dialogs and mobile layouts remain live-unverified in this pass.
  Actual checkout is feature/community-payments-channel-guard, not main; only
  one worktree exists. Preserved all pre-existing changes without switching.

- Key group triggers and CC Switch client choices now use shared ghost buttons;
  group triggers expose expanded state. Live review found the nested group badge
  inflated the trigger to 46px; removed its outer chrome and vertical label padding
  in this context only. Rechecked live: 14px font, 36px height, 8px radius, working
  expand/collapse. QQ activity-template choices drop thick left borders and use
  shared pressed styling; growth presets use shared ghost actions and 18px line
  icons instead of emoji. Existing selection, disabled states and draft behavior
  retained; added assertions to the component interaction tests.
  Four suites / 108 tests and typecheck pass; KeysView tests rerun after the badge
  height fix. At 390px, six growth presets measure 350px wide, 14px text, 8px radius
  and 18px icons. Local QQ configuration APIs return 404, so only disabled growth
  presets were visually checked, not loaded forms or template choices. No key,
  group or reward configuration submitted; viewport restored, temp tabs closed.
  CC Switch selection dialog remains live-unverified. Full-suite result below
  predates this pass; global visual coverage is still incomplete.

- Account tools menu and subscription choices now use shared workspace options;
  subscription clear controls use positioned shared icon buttons. Removed their
  separate sizing, hover and focus rules. Model/endpoint chart disclosure actions
  now use shared ghost buttons. Quality rule selection, enable actions, operation
  details and result navigation use shared ghost/pressed styling while static
  result badges remain presentational. Added three AST-based quality button
  contracts, covering page and dialog actions. Initial test import failed because
  standalone Vue compiler packages are not direct dependencies; switched to the
  installed vue/compiler-sfc entry point without adding dependencies.
  Focused existing suites: 14 files / 82 tests pass; quality/shared-style checks:
  2 files / 19 tests pass. Latest full frontend regression: 534 files / 4235 tests
  pass, typecheck and Vite build pass (existing large-chunk warning), scoped diff
  check passes. No live visual verification in this pass. AccountQualityView is
  currently not registered in the router; its populated and narrow layouts are
  not browser-verified. No account rules or other operational data changed.
  Global visual coverage remains incomplete despite passing automated checks.

- Risk-control summaries, settings modes and scope/model/keyword choices now
  use shared ghost/pressed actions instead of independent borders and colors.
  Plaza filters and search-clear actions use the shared button contract;
  removed redundant chip sizing/color rules. Proxy copy/visibility actions,
  expiry presets and create modes now share sizing; password actions sit in
  positioning wrappers with adequate input padding. Email broadcast language
  and delivery choices drop independent underline/44px styles. Seven suites /
  60 tests, typecheck and scoped diff check pass. Live proxy create at 390px:
  visibility toggles correctly, presets and both creation modes measure
  14px/36px, and switching to batch mode renders a fitting empty form.
  No credentials entered or proxies created; viewport restored, tabs closed.
  Risk-control and plaza routes redirect under current local configuration,
  so their rendered states remain unverified; populated proxy rows and email
  broadcast choices also still need live coverage. Earlier full-suite result
  below predates these changes.

- Unified remaining user edit copy, API-key group selection, exclusive-group
  trigger, quota reset and cleanup cancellation actions; account action menus
  use shared workspace options without independent provider colors. Ranking
  sort/user buttons and group menus/routing-rule controls now share action
  styles; group remove controls have translated accessible names. Live group
  menu buttons measure 14px/36px/8px radius, with semantic red deletion. The
  quota dialog fits a 390px viewport with vertically arranged platform rows
  and 36px icon actions. Canceled without submitting, viewport restored and
  temporary tab closed. Password-copy populated state and populated account
  menus were not visually verified in this pass.
  Full frontend regression: 533 files / 4232 tests pass, typecheck and Vite
  build pass (existing large-chunk warning). Initial full run found a stale
  exact-selector assertion after radio/pressed CSS consolidation; updated it
  to verify both states and ordering after hover rules, then reran the full
  suite successfully. Scoped diff check passes. Static audit still identifies
  independent actions in risk control, proxies and model-plaza filters among
  other controls; global coverage is not complete.

- Admin channel-monitor mode and aggregation-interval controls now use shared
  ghost/pressed buttons and compact spacing, removing their independent
  underline styles. Six monitor suites / 23 tests, typecheck and scoped diff
  check pass; structure contracts updated for shared styling. Live admin route
  switches from V1 list to V2 configuration successfully; mode and interval
  buttons measure 14px/36px with correct pressed states. No settings saved or
  monitor probes run; temporary tab closed. Narrow configuration layout remains
  unverified in this pass.

- Account edit OpenCode modes, provider modes, protocols and temporary
  unschedulable scope now share ghost choice styling with creation; removed
  amber icon tiles. Scope choices keep radio/aria-checked semantics without
  redundant aria-pressed in creation. Shared ghost styling recognizes checked
  radio choices. Three account suites / 193 tests, typecheck and scoped diff
  check pass. Populated edit-dialog visual review remains pending; no account
  settings were submitted.

- Account creation type/mode/protocol/scope choice cards now use shared
  ghost/pressed styling instead of per-provider colored borders; removed
  colored icon tiles and unused accent computations. Gemini type grid uses
  two columns on narrow screens, three at sm. Live 390px Gemini API-key
  selection updates pressed state and renders the API-key form without
  overflow; canceled without saving, viewport restored. Initial typecheck
  caught obsolete accent computation and blocked HMR; removed it, typecheck
  and 57 create-account tests now pass. Scoped diff check passes. Other
  platform-specific choice states still require visual coverage.

- Live account-create review found platform selectors still 42px with
  per-provider colors and bottom borders. Replaced all 12 template controls
  (including the dynamic provider loop) with shared ghost/pressed buttons,
  removed platform-specific chrome overrides, and retained responsive grid.
  At 390px, Gemini selection measures 36px/14px, rose background and transparent
  border, with working platform switch. Draft canceled; no account created;
  viewport restored and temporary tabs closed. Two create-account suites /
  57 tests, typecheck and scoped diff check pass. Account-type cards below
  still retain independent borders/colors and need follow-up.

- CN provider balance, upstream billing rate, OpenCode and Ollama query
  controls now use shared ghost/icon buttons instead of independent blue
  10px controls. CN balance/action share a wrapping row; upstream billing
  removes its fixed 24px wrapper so shared controls are not clipped. Four
  suites / 20 tests pass after updating the old Ollama blue-class assertion;
  typecheck and scoped diff check pass. Multi-window populated account rows
  still require live height verification; no upstream query was executed.

- Active account create/edit dialogs now use shared buttons for Gemini help,
  upstream-model sync and temporary-unschedulable rule move/remove controls;
  icon actions have translated accessible names. Grok URL preset buttons in
  create/edit/bulk-edit use shared ghost styling. Rule cards in create/edit
  are open rows separated by a fine line. Six account suites / 269 tests and
  typecheck pass; final rule-border-only edit passes scoped diff check.
  AccountsView uses newer admin test/stats dialogs, so similarly named legacy
  components found during inspection were not changed or counted as coverage.
  Populated live account dialogs still need visual verification.

- OAuth login, Stripe close, WeChat payment return, key-usage query, mobile
  table sort, email placeholder and Mihomo create/upload actions now inherit
  shared sizing. Key-usage visibility uses a shared icon button inside a
  positioning wrapper so hover cannot alter its vertical placement. Live
  390px view fits; visibility toggles password/text/password and measures
  36px square, 14px font. Empty input only, no key query; viewport restored
  and temporary tab closed. Eight focused suites / 64 tests, additional public
  theme/Stripe contracts, typecheck and scoped diff check pass. Callback success
  states and authenticated populated forms were not visually verified here.

- Check-in actions now inherit shared geometry and icon color without their
  separate cyan hover/arrow motion. Batch-image add/upload and key model-catalog
  actions drop local sizing. Header override and OpenCode protocol remove
  controls use shared icons; extra-protocol choices use ghost/pressed styling.
  Four focused suites / 50 tests and typecheck pass. Full frontend regression:
  532 files passed, one structure contract failed because it still required
  btn-secondary on the V2 monitor refresh. Updated that contract to shared
  ghost/icon and pressed filters while retaining content-tab checks; its nine
  tests pass. Full suite was not repeated after this test-only correction.
  Vite production build passes to /tmp/aivoza-all-buttons-build, with existing
  large-chunk and outdated Browserslist warnings. Populated live visual states
  and the remaining button overrides still need coverage.

- Channel status V2 time/trend/health filters and V3 time filters now use
  shared ghost buttons with aria-pressed instead of separately padded tabs;
  refresh icons use shared geometry. Real content tabs remain tabs. Ops request
  detail copy/error controls and token-stat pagination drop local size rules.
  Four suites / 17 tests pass; V3 test additionally verifies 24h selection
  changes request parameters and pressed state, then refresh retains platform
  card identity. Typecheck and scoped diff check pass. Live /monitor currently
  uses V1: its five buttons measure 14px/36px, but this does not verify V2/V3
  visual layouts. No mode setting was changed; temporary browser tab closed.

- SettingsView icon actions (system-prompt blocks, search providers, custom
  endpoints/menu, agreement documents and quota emails) and Fast Policy user
  removal now inherit shared icon sizing instead of fixed 44px overrides.
  Removed default-subscription delete's scoped 42px rule; destructive settings
  actions use semantic danger text. Affiliate user clear uses the shared x
  icon. BEpusdt wallet/node/rate actions and pricing tier additions no longer
  impose independent 44px minimums. Shared coarse-pointer sizing remains.
  Settings/selector suites pass 56 tests; payment/pricing suites pass 23 tests;
  typecheck and scoped diff check pass. These are component checks, not live
  populated-state visual proof. No settings or payment data was changed.

- Live user management toolbar and create dialog reviewed, plus group create
  dialog at 390px width. User dialog close/generate/cancel/create and group
  action buttons measure 14px, 36px height and 8px radius; select and switch
  controls retain their own accessible geometry. Dialogs canceled, viewport
  restored and temporary tab closed; no account or group mutation. Subscription
  bulk revoke now uses semantic danger styling, action buttons no longer use
  local small variants, and selected-user removal uses shared icon geometry.
  Two subscription suites / 11 tests, typecheck and scoped diff check pass.
  Populated subscription controls still require live visual review.

- Removed important padding/fixed-size overrides from lottery refresh,
  settings Fast Policy remove-rule, pricing interval removal and V2 channel
  filter reset. Icon actions now use shared btn-icon geometry. Account bulk
  controls inherit the shared coarse-pointer 44px rule instead of a separate
  viewport-based size. Dashboard day/hour selection no longer overrides the
  shared rose pressed surface. Six suites / 82 tests, typecheck and scoped
  diff check pass. V2 routing is exercised but its filter control lacks a
  dedicated interaction test; final multi-viewport visual review is pending.

- Admin/account static ghost and secondary danger controls normalized in 58
  files to semantic danger text, removing independent red hover palettes.
  Live UsersView bulk-delete measures 14px / 36px / radius 8px / no shadow;
  selection was cleared without invoking deletion. Full regression passed
  4230 tests with one visual-contract failure: ChannelOperations no longer
  contained a dark utility after button normalization. Its existing error
  and success notices lacked dark text colors, now added. The six-test
  visual-contract suite and typecheck then pass. This does not claim another
  full-suite run after the correction.
  ProxiesView Mihomo source-test/delete, editor-delete, listener-add/delete
  and single-node-test controls now use shared icon buttons; removed their
  separate 28/36/44px rules. Proxy suites pass 25 tests; typecheck and diff
  check pass. No proxy probe, deletion, save or production change occurred.
  Populated Mihomo editor visual checks remain pending.

- Normalized destructive button text in profile avatar/passkey/balance-email
  cards, user-attribute dialogs, MCP grants, orders and batch image actions.
  They use the semantic danger token and shared hover rules instead of
  independent red palettes. Confirmation, password and disabled behavior was
  not changed. Seven focused suites / 36 tests, typecheck and scoped diff
  check pass. Passkey rendering is not directly covered by these suites;
  populated live destructive controls still need visual review. No real
  credential, grant, email, avatar, order or image job was deleted.

- VersionBadge rollback-version choices and manual deployment method choices
  use shared ghost/pressed buttons, replacing independent bordered/shadowed
  selections. Command toolbar wraps on narrow widths. ImageUpload removal
  uses shared danger text. New interaction test selects/deselects a version,
  changes Docker instructions and waits for exit transition, confirming no
  update/restart/rollback API call. Three suites / 8 tests, typecheck and
  scoped diff check pass. No live rollback/update was executed; populated
  rollback-list visual verification is still pending.

- Follow-up regression after help, keys, QQ and announcement/profit button
  updates: 533 test files / 4230 tests pass (2026-11-29 06:12 local run,
  /tmp/aivoza-button-regression-final.log). This is behavioral regression
  evidence, not proof of all-page visual acceptance.

- Announcement drawer back/close/mark-all-read now use shared ghost controls;
  removed independent circular 48px close styling and local focus overrides.
  Timeline cards keep their existing layout. Live close control measures
  36x36px, radius 8px, font 14px; closing restores the trigger's collapsed
  state. Live data is empty, so populated timeline/back/read flows are covered
  by component tests rather than a populated browser run. ProfitAnalytics
  comparison drill and quality-plan actions now use shared ghost buttons.
  Three related suites pass 34 tests; typecheck and scoped diff check pass.

- Routed QQ settings category and growth-period filters now use shared
  ghost/pressed controls. Discovered-group add/delete, custom commands,
  growth task removal, knowledge removal, group-admin removal and reward-item
  removal use shared button sizing and semantic danger color. Removed local
  tiny text and redundant small-button classes. Four related suites pass
  66 tests; typecheck and scoped diff check pass. Live QQ configuration fetch
  returns 404, so populated-page visual acceptance is still pending; no
  configuration was saved or probe sent. Help follow-up live measurement
  confirms all 13 client choices are 14px text / 36px tall / 18px icons.

- HelpCenter channel, client, OS and configuration choices now use shared
  ghost/pressed controls. Removed scoped sizing and mobile padding overrides;
  choice logos are 18px so they do not inflate the shared 36px height. Model
  reload also uses a shared ghost control. HelpCenter's 17 tests and typecheck
  pass. Prior live inspection found copy text legible in Cherry Studio light
  and dark scenes; other client scenes still need visual review. Final logo
  dimensions have not yet been rechecked in the browser.
  AccountQualityView legacy action/retry/delete controls were also normalized,
  but reference inspection found no live route/import. These edits do not
  count as active admin coverage. QualityProbeFields' 3 tests pass but do not
  exercise that legacy view. Whole-project completion remains outstanding.

- HelpSettingField copy actions and HelpApiProbe protocol choices now use
  shared ghost buttons; removed local tiny copy typography and protocol
  border/weight/hover rules. Existing protocol selection test now reads
  aria-pressed instead of the removed selected class, preserving protocol
  change assertions. Forty help tests and typecheck pass, scoped diff check
  clean. No API probe was sent. Client-scene backgrounds remain unchanged;
  copy contrast across all simulated client themes still needs visual review.

- Follow-up mobile KeysView verification at 375x812: existing records render
  as cards, all five shared actions stay on one row, and document scroll width
  is 367px within the 375px viewport. Opened the first record's edit dialog;
  dialog client/scroll widths both 375px, footer actions are 14px/36px and
  remain visible while the form scrolls. Screenshot confirms no horizontal
  overflow or overlap. Cancelled without saving, restored viewport and closed
  temporary tab. This is viewport verification, not coarse-pointer emulation.

- KeysView row rotate/help/status/edit/delete actions use one horizontal row
  of shared ghost icon buttons with title tooltips and screen-reader labels.
  Removed stacked captions and independent green/cyan hover treatments;
  status and delete retain semantic warning/success/danger text. Rotation
  uses the refresh icon. Live existing records show five 36x36 controls
  with no visible captions; screenshot confirms compact alignment. No key
  was rotated, enabled, disabled or deleted. Narrow-screen verification
  remains pending for this pass.

- UserOrdersView invoice fee-payer and buyer-type choices use shared ghost
  pressed buttons and wrapping groups, removing nested filled/shadowed
  segmented containers. Invoice selection toolbar no longer has an accent
  border and drop shadow. Crypto checkout amount/address copy and return
  controls, plus subscription checkout back, use shared ghost buttons.
  Invoice/filter/crypto suites pass 19 tests; typecheck and scoped diff check
  pass. Payment behavior is unchanged; no real payment, invoice submission
  or payment-configuration mutation was performed. Populated checkout and
  invoice dialog browser visual checks remain pending.

- OpsErrorLogTable user/detail actions now use shared ghost/icon controls,
  and an interaction test confirms user clicks do not also open row details.
  Email blacklist retry and upstream channel member pagination use shared
  buttons. Member pagination matches the main list alignment and wraps.
  Twenty focused tests passed. Full regression initially exposed two stale
  style-class assertions; updated them to shared controls, retaining minimum
  height and pressed-state checks. Final full run: 533 files / 4230 tests
  pass. Typecheck, scoped diff check and production build pass; existing
  large-chunk warning remains. No populated-row browser verification in this
  pass. SupportTicketDetailView is not referenced by current routes/components
  and was left untouched rather than counted as active UI coverage.

- AccountStatsModal footer close uses the shared secondary button. Monitor
  creation/template provider choices and advanced request body mode choices
  use shared ghost/pressed controls; removed independent provider underlines
  and body-mode class helper, and allow mode choices to wrap. Related suite
  passed 46 tests, followed by 4 advanced-config tests including the new
  controlled off-mode clearing check (47 distinct tests total). Typecheck
  and scoped diff check pass. Live creation dialog provider choices measure
  14px/36px/8px and OpenAI selection updates; merge mode measures 14px/36px
  and becomes pressed. Cancelled draft without creating a monitor or probing
  upstream. Template editor and stats footer visual checks remain pending.

- SettingsView captcha providers/regions, login agreement display modes,
  channel monitor modes and payment-method choices now share ghost/pressed
  buttons. Email whitelist and forwarded-header tag removal use shared icon
  buttons. Removed scoped captcha rules that still forced 44px height and
  bottom borders despite shared classes. Live provider controls measure
  36px high, 14px type, 8px radius with transparent borders; draft toggle was
  restored without saving. 53 SettingsView tests and typecheck pass, with
  existing test-harness router/injection/XHR warnings. No security or payment
  configuration was saved. Other mode groups and narrow layout not yet
  visually verified in this pass.

- IpGeoCell lookup, detail, retry and refresh use shared ghost buttons;
  refresh now has an accessible name and loading exposes a status region.
  Three consumers align IP and geo controls horizontally on wide screens,
  wrap on narrow screens and permit long IPv6 address wrapping. Long region
  labels truncate. Fifty related component tests pass, including intact IPv6
  fetch/force-refresh behavior. Live admin usage has no records even over
  30 days, so populated row height/width and mobile rendering remain unverified.
  Restored the original 24-hour range and closed the temporary browser tab.

- Payment confirmation and Alipay launch/reopen actions now use the shared
  primary button. Removed conflicting large Stripe padding/type utilities
  and all four unused provider-specific button color/shadow definitions.
  Provider labels/icons and payment handlers remain unchanged. All 20 tests
  across StripePaymentView, PaymentStatusPanel and PaymentQRDialog pass;
  typecheck and scoped diff check pass. No provider-specific button class
  references remain in frontend/src. No real payment or live provider form
  visual verification was performed; global visual coverage remains partial.

- MonitorHero time-range choices use shared ghost/pressed buttons and a
  wrapping gap-2 group instead of independent underlined 44px controls.
  Three related tests and typecheck pass; tests retain controlled selection
  and disabled refresh behavior. Live range selection changes correctly with
  14px/36px controls; at 375x812 document width equals viewport width and the
  toolbar wraps without overlap. Restored 7-day selection and viewport and
  closed the temporary tab. Local channel data is empty, so this verifies
  toolbar/empty-state layout only, not populated monitor cards.

- ProxySelector batch and individual connection-test actions now share ghost
  icon buttons; removed their separate green hover backgrounds and divergent
  local minimum sizes. Dropdown choices retain their selection semantics.
  136 related tests pass, including pending individual/batch deduplication,
  failure recovery and accessible shared actions. Typecheck and scoped diff
  check pass. No real proxy probes were issued; populated dropdown visual
  states still need live verification. IpGeoCell is a remaining exception
  that needs a cell-layout check before increasing targets, to avoid making
  request-history rows taller.

- BatchImageGuideView row view/download/more actions now use shared labeled
  icon buttons; removed the scoped forced-column styling and stacked captions.
  More exposes expanded/pressed state. Child expansion, refresh, draft prompt
  removal and reference removal share icon geometry and accessible names.
  A fixture-based component test covers disabled download and menu open/close
  without job mutations. Full regression: 532 files / 4225 tests pass;
  typecheck, scoped diff check and production build pass (large-chunk warning
  remains). Live create draft add/remove works with a 36x36 removal target.
  At 375x812, modal body client/scroll widths both 351px. Cancelled without
  submission, restored viewport and closed temporary tab. Current local user
  has no eligible Gemini key or batch records, so populated row appearance,
  child expansion and reference-image removal are not live visually verified.

- OpsDashboardHeader's seven metric detail actions now use shared ghost
  buttons instead of 10px underlined text; toolbar actions no longer request
  conflicting local sizes. OpsSettingsDialog recipient removals use the
  shared x icon rather than a text multiplication sign. Added coverage for
  request/error destinations, jobs dialog close and fullscreen visibility.
  17 related tests, typecheck and scoped diff check pass. Live desktop resource
  metrics remain six columns in one 95px row; detail action is 14px/36px/8px.
  At 375x812 the resource grid is two columns with client/scroll widths both
  335px, and the document has no horizontal overflow. Jobs dialog opens and
  closes in light and dark views; narrow dark screenshot is readable. Theme
  and viewport were restored, temporary tab closed; no settings submitted.
  Populated notification-recipient removal remains unit/typecheck-only.

- Checkin reward-mode actions, request-capture task/record links and the backup
  R2 guide action now use shared ghost buttons. Remaining single-line model
  mapping removals in create/edit account use labeled shared icon buttons.
  Added tests for draft reward selection and read-only capture task selection.
  154 related tests and typecheck pass. Live checkin desktop and 375x812 checks
  confirm 14px/36px/8px buttons and no page horizontal overflow. Restored the
  original draft selection without saving, reset viewport and closed the tab.
  Capture populated records and backup guide were not live rechecked.
  AccountOpsView and AutoConfigView residual actions were also standardized,
  but these files have no main-router references and are not counted as live
  page coverage. No routes or notification/configuration behaviors were added.

- Create/edit account error-code choices now use shared ghost/pressed buttons;
  manual add/remove use shared icon targets and accessible labels. Selected
  code summaries use neutral surfaces rather than red pills; warning text and
  429/529 confirmations remain unchanged. A new draft-only test exercises
  rejected/accepted confirmation, removal and manual addition. Model restriction
  modes in both modals, including Grok, now share ghost/pressed styles rather
  than separate cyan/purple/raised controls. Updated legacy non-Grok assertions
  to check the shared selected state. Full frontend regression: 531 files and
  4221 tests pass; typecheck, scoped diff check and build pass (existing
  large-chunk warning). These conditional modal states were not visually
  rechecked in this pass; no live account configuration was saved.

- Create/edit account RPM strategies and message queue options now use shared
  ghost buttons with aria-pressed, matching batch edit while retaining the
  strategy hints and original selection behavior. Queue options wrap. Compact
  mapping removal now has a shared icon target and accessible label; its add
  control uses the shared plus icon/action. 199 related tests and typecheck
  pass. Draft queue selection is tested without creation; these conditional
  sections have not been live visually rechecked in this pass.

- Live Antigravity create-account inspection at 375x812 found hidden absolute
  tooltips expanding modal-body scrollWidth to 496px despite an apparently
  non-overflowing outer dialog. Replaced mixed-scheduling and AI-credit
  tooltips in both create/edit modals with shared click HelpTooltip. Live
  create retest: modal-body clientWidth/scrollWidth both 351px; opened credit
  tooltip stays between x=79 and x=367. Cancelled drafts, reset viewport and
  closed temporary tabs without creating accounts. 134 related tests,
  typecheck and diff check pass. Edit-modal live state remains unverified.

- CreateAccountModal/EditAccountModal mapping add/remove/preset and temporary
  unschedulable rule add/preset actions now share ghost button styles. Drop
  zones and validation colors are preserved. Grok mapping action columns and
  their headers follow --av-button-height instead of fixed 32px tracks.
  191 related tests pass, with the Grok suite rerun after track adjustments;
  typecheck, diff check and build pass (existing large-chunk warning).
  Populated create/edit states have not been live visually verified in this
  pass, and no actual account settings were submitted.

- Bulk-edit error-code choices, RPM strategy and message-queue mode buttons
  use shared ghost/pressed styling. Error-code add/remove controls have
  accessible labels and shared icon geometry; selected-code summaries no
  longer use red pill frames. Queue options wrap on narrow widths.
  84 related tests pass, including rejecting/accepting the existing 429
  confirmation and selecting/switching/deselecting a queue mode without saving.
  Typecheck and diff check pass. Live modal appearance remains unverified
  for these conditional sections; no real configuration was changed.

- BulkEditAccountModal model restriction modes, mapping add/delete/presets
  and Compact mapping actions use shared buttons. Modes expose aria-pressed;
  mapping hints no longer have a purple panel and add controls lose heavy
  dashed borders. Both mapping input pairs can shrink with min-w-0.
  82 related tests pass, including draft mapping add/remove without a bulk
  update request. Populated batch-edit modal responsive fit still needs live
  visual verification; no real account edits were submitted.

- CNProviderQuotaCell and GrokQuotaProbeCell probe actions now use shared ghost
  buttons instead of 10px provider-colored chips. Loading disables and spinner
  states remain tested; Grok rejects repeat clicks while pending. The shared
  AutoRefreshButton menu items also use ghost geometry while preserving
  checkbox/radio semantics, Escape focus restoration and interval selection.
  114 related tests pass. These tests do not establish populated-account row
  visual fit; no real provider probes were executed during this pass.

- UsersView balance-history, platform-quota and usage-sort triggers now use
  shared ghost actions. Usage sorting exposes its accessible name and expanded
  state. 18 UsersView tests pass. Live Chrome confirms balance action 14px /
  36px / 8px radius with row height still 69px; its history dialog opens and
  closes, with close/deposit/refund controls all 14px / 36px. No financial
  action performed. Quota and usage columns were covered by tests, not live
  populated-state visual inspection in this pass.

- Media close/delete controls now share btn-icon geometry through btn-overlay:
  active admin AccountTestModal, legacy account modal, and risk audit image
  removal. The overlay variant retains black/white contrast and a white focus
  outline after the generic focus rule. 35 targeted tests pass, including
  opening/closing the mocked generated-image preview without another request.
  No real account test or risk operation was executed. Live image-overlay
  appearance is not verified by these component/style tests.

- AccountPerformanceCell configuration uses the shared ghost action. Cache
  and upstream help now use the shared SVG trigger rather than a nested
  character-icon button, preserving keyboard and click expansion. 21 targeted
  tests pass. Current full frontend regression: 531 files / 4214 tests pass;
  vue-tsc and git diff --check pass. This does not prove full visual coverage;
  populated performance rows were not live visually checked in this pass.

- Shared IpGeoBatchToolbar now uses a wrapping toolbar and shared ghost
  action for both admin and user error tables. VersionBadge update/restart,
  retry, rollback disclosure/submit, command-copy and release links now use
  shared action variants. Rollback disclosure exposes aria-expanded.
  11 related tests pass, including unique IPv4/IPv6 lookup and mocked
  release-list failure with no update/restart/rollback calls. Typecheck
  passes. Version operation states were not live visually checked; no real
  update, restart or rollback was performed. Version-selection cards retain
  their specialized selectable layout.

- UsersView deposit, AccountsView fallback restore, ProxiesView account-count
  action and RiskControlView unban now use shared ghost buttons. Unban retains
  semantic success color and its original visibility/loading restrictions.
  54 related tests and typecheck pass. Live user row confirms deposit/edit
  both 14px / 36px, deposit border transparent; observed row height is 69px.
  No financial, proxy or unban actions were executed. Populated proxy/risk
  states remain unverified visually in this pass.

- SettingsView beta-policy presets, whitelist add/common-pattern actions,
  Fast-policy add actions and both whitelist delete controls now use shared
  ghost/icon buttons. Removed fixed 44px sizing with forced padding on delete.
  OpsRuntimeSettingsCard refresh uses the shared ghost action and retains its
  loading disablement. 53 settings tests plus the new refresh test pass;
  typecheck passes. Policy rule appearances are not live visually verified
  in this pass, and no system settings were saved.

- UserOrdersView row invoice/refund/cancel actions and desktop invoice record
  actions now use shared ghost buttons, semantic warning/danger colors and
  explicit button types. KeysView smart-routing and quota-reset actions use
  the same button contract; the routing count uses the shared badge class.
  44 order/key tests pass, including invoice cancellation and key-reset
  confirmation gates. Typecheck passes. Populated row layouts were not
  visually verified in this pass; no payment/refund/key mutations were made.

- ChannelsView mapping/pricing add and catalog-sync actions now use shared
  ghost buttons; mapping delete is a labelled danger icon button. Removed
  dashed empty-state boxes and allowed toolbar wrapping / input shrinking.
  Live unsaved OpenAI draft at 375px: visible buttons all 14px / 36px, dialog
  scroll width equals client width, mapping inputs remain within bounds.
  Canceled draft without saving or syncing. 23 channel tests and typecheck
  pass; updated an old literal-plus test selector to a stable pricing action
  test id after replacing the plus character with the shared icon.

- Group RPM/rate override dialog footer actions now use shared ghost,
  secondary and primary buttons. PricingEntryCard reasoning-reset action
  uses a shared danger ghost button. Tests verify local-only reverts and
  clearing only reasoning multipliers without mutating other pricing fields.
  Full frontend regression: 527 files / 4204 tests passed; typecheck and
  Vite production build passed (existing large-chunk warning remains).
  These populated footer/reset states are component-tested, not live visually
  verified in this pass. Remaining audit includes ChannelsView mapping and
  pricing-header actions, which still have independent text-button styles.

- MonitorActionsCell now uses shared horizontal ghost actions with explicit
  non-submit types and a semantic danger delete action. TimePricingSection
  uses shared add/remove controls and an auto-sized action column. UsageTable
  IP batch lookup and user-detail actions use shared ghost controls.
  70 related tests pass, including monitor event payloads, disabled duplicate
  actions and immutable period editing. Live unsaved channel dialog confirms
  time-period delete 36px square / 14px / danger color; 375px dialog has no
  horizontal overflow. Added and removed only an unsaved draft period, then
  canceled the dialog; no channels, pricing, monitoring or usage were changed.
  Populated monitor/use-log actions remain component-tested in this pass.

- Shared HelpTooltip click-popup close action now uses the shared ghost icon
  button and Icon component. Content reserves token-based close-button space
  and minimum height; hover triggers and existing activation stay unchanged.
  31 tooltip/priority-scheduling/button tests pass. Live admin usage cache
  detail popup: 36px square / 14px / 8px radius; click and Escape dismiss it.
  At 375px, popup bounds 97..353 stay in viewport with no document overflow.
  No usage records or account settings were changed.

- TOTP setup secret-copy action now uses the shared labelled icon button;
  long secrets can wrap beside the fixed-size control. 34 profile/button
  tests pass; synthetic secret copying does not advance or enable setup.
  Full frontend regression after this change: 527 files / 4198 tests pass;
  typecheck passes. No live authentication settings were changed.
- TicketsPage search and mobile-back actions now use shared ghost controls
  for both user and admin; removed the mobile-only 12px tab override.
  13 ticket tests pass, including both roles and non-mutating back actions.
  Live admin empty-list search control: 36px square, 14px text, 8px radius;
  375px viewport has no document overflow. Populated conversation back
  action remains component-tested, not visually verified in this pass.

- PaymentProviderDialog help/reveal controls now use shared icon buttons,
  with credential input padding reserving space for coarse-pointer targets.
  Shared pressed ghost buttons regain visible rose selection instead of
  transparent background overriding utility colors. 33 payment/button tests
  pass, including unchanged reveal values and no implicit save. Live Chrome
  blank EasyPay dialog: 14px/36px controls, selected modes visibly highlighted,
  375px dialog body width equals scroll width (351px). Used only unsaved form
  options to expose the dialog; canceled and closed the temporary tab without
  saving settings, credentials or a provider. Help icon for other providers
  is component-tested, not visually inspected in this pass.

- AccountUsageCell, ClaudeResetCreditsCell, OpenAIQuotaResetCell and
  OpenAIReferralCell actions now share button sizing instead of 10px labels
  and tiny icons. Preserve inline wrapping, warning/success semantics, disabled
  states, cache behavior and reset confirmations. Referral summary uses the
  common surface and wraps its refresh action. 158 component tests pass.
  Live local /admin/accounts has no rows: populated row heights, wrapping and
  updated credit dialogs are NOT visually verified. No upstream queries,
  reset-credit consumption or invitation was triggered in the browser.

- UseKeyModal authentication choices and config-copy actions now use shared
  buttons/icons. Removed the nested authentication border/shadow; choices
  stack on narrow screens. Code headers use theme surfaces, wrapping file
  paths and copy actions; code contents remain unchanged. 66 modal/key tests
  pass, including config generation/copy and one-time-secret clearing.
  No real key was created/rotated to reach the one-time modal; this updated
  modal has NOT been visually verified in the live browser.

- Shared Pagination desktop arrows/page numbers now use common action buttons
  rather than independent geometry and weight; current page retains rose
  emphasis. Mobile previous/next preserve explicit 44px hit targets.
  20 pagination/button tests pass. Chrome admin users: desktop 36px controls,
  18px icons, 14px/500 type, 8px corners; at 375px mobile controls are 44px,
  with no document overflow. Local data is single-page; multi-page navigation
  and clamped jumps are tested in components, not via real data mutation.
  Full frontend regression after shared-control updates: 527 suites / 4195
  tests pass, typecheck and Vite build pass. Build retains the chunk-size
  warning; output is isolated in /tmp/aivoza-shared-controls-build. This is
  regression evidence, not proof that every page has been visually reviewed.

- Shared DateRangePicker trigger/presets now use the common button contract;
  removed the 13px filter-toolbar override and duplicate dashboard styling.
  Nested trigger icons follow the 18px token; selected presets retain rose
  emphasis, popup motion honors reduced-motion. No date logic changed.
  28 date-picker/dashboard/button tests pass, including midnight handling,
  dismissal and range emissions. Live Chrome: 14px/36px controls, selected
  color intact, light desktop and dark 375px popup within viewport (8..359px).
  Escape works from popup buttons; restored light mode and viewport afterwards.

- User dashboard chart refresh and granularity actions now use shared buttons,
  with the date trigger matching 14px/20px, weight 500, 8px corners and the
  shared height token. Removed independent 12px/30px controls. Short labels
  remain intact and groups wrap instead of compressing text. Live Chrome
  confirmed all four controls are 36px high with 14px type at desktop and
  375px, with no document overflow; initial narrow wrapping was found and fixed.
  16 dashboard/button tests pass, preserving filtering and refresh emissions.

- User filter/column settings now close with Escape from the trigger or menu
  and restore trigger focus without changing selection. Two regression cases
  added; 29 user/button tests pass. Live Chrome confirmed both menus collapse
  with focus restored. This resolves the Escape gap recorded below.

- Shared workspace/menu actions now match the button contract: 14px/20px,
  weight 500, 36px minimum height, 8px corners, 18px icons and wrapping labels.
  Removed the proxy-copy menu's conflicting text-xs. Selected and semantic
  colors remain unchanged. 23 related tests, typecheck and diff check pass.
  Live Chrome user column menu confirmed 14px type, 36px rows and 8px corners.
  Escape did not close this menu; this interaction is NOT signed off.
  Local frontend restored on 13001 with its existing 8081 backend proxy;
  no backend restart, account mutation or database change.

- ChannelOperationsView now uses the shared responsive DataTable for model
  metrics and upstream classification lists, with shared icon actions. Account
  assignment, destructive confirmations and revision checks are preserved.
  No-active-channel state replaces unusable filters with guidance and the real
  channel-management link. Browser: live empty state, working destination link,
  375px layout without document overflow. The local catalog has no channels,
  so populated tables are component-tested, not visually signed off. 33 tests
  (channel operations, DataTable and locale completeness), typecheck, Vite
  build and diff check pass.
  Audit caveat: PelicanTestsView is not routed and references missing Pelican
  components. Its layout edits (plans first, lighter settings, shared history
  table/actions) are source-only and must NOT count as a shipped/verified page.
  No route or missing feature was introduced to make a visual claim.

- Shared action-button contract now applies globally to `.btn`, legacy sizes,
  icon actions and teleported dialogs: 14px/20px type, weight 500, 36px desktop
  minimum height, 44px coarse-pointer targets, 8px corners and 18px icons.
  Removed conflicting toolbar, ticket, help and operation overrides; normalized
  legacy row-action labels and action menus without hiding more operations.
  Live Chrome checks: user and group toolbars, key toolbar, create-user and
  create-key dialogs; dark user toolbar and 375px user/dialog layout. No writes
  submitted; original theme restored. Touch sizing is covered by CSS-contract
  tests, not a physical touch-device run. This does not mean every route was
  visually inspected. Frontend 527 suites / 4187 tests, typecheck, Vite build
  and diff check pass. Build retains the existing chunk-size warning.

- User management toolbar now uses the same filter-actions sizing and grid
  icon as group management; settings menus use workspace-options. The earlier
  row-action change was not the toolbar request. Live desktop toolbar checked.
  Attribute configuration dialogs now use ghost secondary actions, shared
  loading icons and labeled responsive option rows. Browser inspection caught
  and corrected grid auto-placement: desktop inputs are equal-width with delete
  on the right; at 375px labels stack and document width remains 375px. Unsaved
  form only; no attribute mutations. 22 related tests, typecheck and diff check
  pass. Dark-mode and populated attribute-list visuals remain unverified.

- Concurrency/queue panel now shares rose icons, wrapping header, ghost actions
  and the common empty-state component. Initial pending/error no longer reads
  as empty data; inline alert offers refresh and previous loaded rows survive
  refresh failure. Two tests cover these states and user-view switching;
  typecheck/diff check pass. Revised populated/error browser states remain
  unverified. No operational settings or account data changed.

- Follow-up to compact resource strip: live desktop height reduced from 115px
  to 95px with unchanged tooltip hit targets. Request health metrics use four
  columns at xl and three in the narrower 2xl split-panel layout, reducing the
  seven-metric grid to two rows on the checked desktop. Screenshot and five
  header tests confirmed; smaller/split layouts still need visual review.

- User-requested resource strip: CPU, memory, database, Redis, goroutines and
  jobs use six columns from xl instead of 2xl, with reduced vertical padding
  and no per-item bottom borders on desktop. Smaller screens retain 2/3
  columns. Chrome verified six equal 184px columns, identical top positions
  and 115px height in the live desktop view; screenshot confirms the compact
  row and preserved descriptions/details action. Five header tests and diff
  check pass. No metric calculation or settings changed.

- Throughput, switch-rate and error trends now share 12px legend/axis text,
  non-rotating time ticks, no refresh animation, and lighter wrapping titles.
  Throughput toolbar legend colors now derive from the same theme palette as
  the actual plotted series instead of fixed blue/green utilities. Eight chart
  tests pass, including preserved values/scopes and details action; typecheck
  and diff check pass. These three updated populated charts have not yet been
  visually verified in the browser; prior empty-state check is not that proof.

- Ops latency histogram now uses the shared rose clock icon, wrapping header
  and request total, 12px axis labels and integer count ticks. Refresh animation
  is disabled; a screen-reader table exposes actual bucket values alongside the
  decorative canvas. Two tests cover chart options, bucket values, initial
  loading/empty and refreshing loaded states. Typecheck/diff check pass.
  Chrome desktop verified the live empty-state chart row; current request
  window is empty, so populated chart and narrow viewport remain unverified.

- Shared top-bar subscription progress now matches page quota styling: rose
  normal fills, preserved orange/red alerts, bounded named progress indicators,
  width-only reduced-motion-aware transitions. Auxiliary text increased from
  10px to text-xs and amounts can wrap. Mini-panel and page state suites pass
  8 tests; typecheck and diff check pass. Existing close-panel unit test now
  explicitly stubs transitions to avoid animation timer dependence. Current
  account is empty; populated browser appearance remains unverified.

- Subscription quota bars use thinner rose normal-state fills while preserving
  orange/red thresholds. Added group/period progress names and bounded 0-100
  values; width-only motion respects reduced-motion. Two state tests cover
  labels, negative/over-limit widths, thresholds and failed-load recovery.
  Typecheck/diff check pass. Current browser account has no subscriptions,
  so populated quota visuals are not yet verified; no subscription changed.

- Available channels toolbar now keeps labeled search and ghost icon refresh
  on one row, verified live at 390px with the real empty state. Initial fetch
  failure shows persistent retry instead of a false empty list; refresh failure
  preserves loaded rows. Two new view tests and six channel table tests pass,
  with typecheck/diff check. Initial test mock omitted createI18n; changed to
  partial i18n mock. Live error/populated states remain unverified.

- Full regression checkpoint after help/email/log follow-ups: frontend 521
  files / 4161 tests and image-studio 43 files / 606 tests passed. Both Vite
  production builds succeeded in temporary directories; image-studio build
  includes TypeScript checking. Large-chunk warnings remain. Logs are in
  /tmp/aivoza-ui-latest-regression.log, /tmp/aivoza-ui-latest-build.log,
  /tmp/aivoza-image-ui-latest-build.log and
  /tmp/aivoza-image-ui-latest-tests.log. No deployment or service replacement.
  At 390px, log range/level measured 167px each on the same row, keyword
  350px on the following row, with no document overflow. Screenshot scaling
  remains inconclusive; this is layout geometry evidence, not visual sign-off.

- System log filters prioritize range/level/keyword before identity fields,
  with optional exact dates last and all fields still visible. Mobile range
  now shares a row with level. Query is a real form with an associated submit
  button; Chrome verified Enter updates to an empty-result query and restored
  the blank keyword. Ten log tests cover submitted host/keyword payload, with
  typecheck and diff check passing. Revised mobile appearance not yet verified.

- Coverage follow-up: inspected actual system-log cleanup and runtime-reset
  confirmations without submitting either. Desktop dark reset dialog is
  visually verified after transition. Mobile 390px cleanup dialog bounds fit
  the viewport, but screenshot scaling is inconclusive and is not accepted as
  mobile visual proof. Restored normal viewport and light theme. Combined
  regression for logs, help center/editor, broadcast and template editor:
  five files / 37 tests passed. Remaining populated-state gaps stay open.

- Email template manual preview now reveals and focuses the preview section,
  with scroll margin for fixed app/settings navigation. Automatic template
  loading, saving and restoring retain their existing scroll position. Chrome
  at 390px confirmed preview heading below navigation and focused region.
  Four editor tests cover manual reveal versus automatic loading plus restore
  behavior; typecheck and diff check passed. No template saved or restored.

- Email broadcast editor now keeps live recipient count in the fixed action
  footer, visible while composing long content. Existing delivery explanation
  remains in the form without duplicate count. Chrome 390px verified count
  beside create/cancel; choosing an empty selected-email audience updated to
  zero and disabled creation. Canceled draft, restored viewport; no email sent
  and no task created. Broadcast tests, typecheck and scoped diff check passed.

- Admin help-document mobile review found generated preview below the editor
  with no visible response to the preview button. Preview now scrolls to the
  rendered section and transfers keyboard focus after rendering. Chrome at
  390px confirmed readable preview and persistent footer actions, then canceled
  without saving or publishing and restored viewport. Two editor tests include
  focus/scroll and stale-preview invalidation; typecheck and diff check passed.

- Help client articles now use a compact native client selector below 640px;
  desktop choices and the quick-start directory remain visible. The key link
  no longer wraps its label. Chrome verified switching Claude Code to Codex,
  390px light and 320px dark layouts, a 44px selector and no document overflow.
  Restored light theme and normal viewport. Seventeen help tests, typecheck
  and scoped diff check passed; no API probe or account mutation performed.

- Added dedicated composite-route deletion interaction coverage through the
  group action and route delete buttons. Confirms cancellation avoids the API,
  failure keeps the route/review, retry uses captured group/rule IDs, duplicate
  confirmation is ignored while pending, and success closes review. Eleven
  group-operation tests, typecheck and scoped diff check passed. This closes
  the prior behavioral test gap, not the live populated-dialog visual gap.

- Composite group route deletion now uses shared ConfirmDialog with the model
  rule identity, existing warning, pending protection and inline failure text.
  Captures group ID before submission; closing the route editor clears review
  and is guarded during deletion. Existing 27 group-view regression tests,
  typecheck and scoped diff check passed. Those tests do not directly cover
  this new deletion flow; dedicated interaction and live populated confirmation
  verification remain outstanding. No route was deleted.

- Group list live mobile review: existing default group exposes metadata and
  actions in record layout; more-action menu measured 208px wide inside the
  390px viewport, with 44px action rows, and Escape closed it. Restored viewport.
  Create/edit platform and billing selectors now expose their actual localized
  field names rather than generic placeholder names. Chrome confirmed one
  named platform and billing combobox in the create dialog; canceled without
  saving. Twenty-seven group view tests and scoped diff check passed.

- Chrome inspected the create-group dialog and an unsaved model-price entry at
  390px: two-column price/multiplier controls and persistent footer remained
  readable. Canceled the draft and restored viewport. The checked native tier
  pricing checkbox still used browser blue, so native checkbox/radio accent
  now consumes the existing theme focus color. Browser computed accent was
  rgb(163,79,106) with the original checked state preserved. Ten theme contract
  tests and scoped diff check passed. No group or pricing changes saved.

- Shared Select trigger now matches the 44px input/option target height on
  coarse pointers or viewports up to 767px. Desktop fine-pointer height remains
  40px. Chrome measured the account platform control at 175x44 on 390px and
  144x40 after restoring desktop, opened its searchable option list and closed
  it with Escape without changing selection. Twelve Select tests and scoped
  diff check passed. This validates the shared control in the account toolbar;
  individual dense form layouts still require their own visual acceptance.

- PrioritySchedulingView sticky cleanup uses shared ConfirmDialog with the
  existing per-account/partial/group scope warning. Review captures account IDs
  and group; changing sticky group, analysis scope or identity clears pending
  review. Confirmation consumes the target once and preserves existing request
  generation checks. Original 36 priority tests passed; the updated view suite
  passed 13 tests including a new group-change invalidation case. Typecheck and
  scoped diff check passed. No live binding was cleared. Populated browser
  confirmation visuals remain unverified.

- Cross-page regression after recent table/confirmation changes: the first full
  run found one obsolete source contract requiring audit records to scroll on
  mobile. Updated that contract for the browser-verified card layout while
  retaining dense-table scroll checks for the other consumers. Rerun passed
  521 files / 4158 tests. Typecheck and scoped ESLint checks passed. Vite
  production build passed into /tmp/aivoza-ui-confirmation-build; no deployment.
  Build retains large-chunk, outdated Browserslist and Node deprecation warnings.
  Logs: /tmp/aivoza-ui-confirmation-regression.log and
  /tmp/aivoza-ui-confirmation-build.log. These checks establish regression/build
  status, not completion of outstanding per-page browser visual acceptance.

- UserOrdersView invoice cancellation now uses the shared confirmation dialog
  with its existing localized warning plus the application identifier. Pending
  requests prevent duplicate submission; failures remain inline for retry.
  Updated invoice tests cover cancellation without API calls, failure/retry,
  captured application ID and pending protection. Ten invoice tests, typecheck
  and scoped diff check passed. No actual invoice application was canceled;
  populated browser visual acceptance remains outstanding.

- AccountTableFilters secondary controls now use two mobile columns with group
  selection spanning the row; the disclosure uses the shared ghost style.
  Account auto-refresh and tools triggers now have a 44px minimum width.
  Chrome DOM geometry at 390px confirmed type/privacy share a row, group spans
  358px, actions move up 48px and both icon controls measure 44x44px; document
  width is 390px. Screenshot output was anomalously scaled, so this is geometry
  evidence rather than visual screenshot acceptance. Disclosure and viewport
  restored. Five filter tests, typecheck and scoped diff check passed.

- RiskControlView hash maintenance now uses an open divided section and ghost
  cleanup action instead of a nested tinted box. Cleanup uses ConfirmDialog
  with the existing historical-blocking warning, pending protection and an
  inline retryable error. Cancellation never calls the cleanup API; duplicate
  confirmation while pending is ignored. Twelve risk-control view tests,
  typecheck and scoped diff check passed. No real hashes were cleared. Live
  stacked settings/cleanup dialog visual acceptance remains outstanding.

- Chrome verified a populated audit detail at 390px in light and dark themes:
  long action/path, actor/auth/IP metadata and redacted request-body scrolling
  stayed inside the dialog. Closed it without mutations and restored theme and
  viewport. Populated IPv6 remains unverified.
- Live account empty-list inspection found a prominent bulk-update action
  opening a zero-account editor. The bulk bar now hides when both results and
  selection are empty, and filtered editing is absent when no results exist.
  The page additionally refuses an empty preview before opening the editor.
  Selected-account actions remain available when selection persists. Chrome
  confirmed the empty list no longer renders the bar. Twelve component/view
  tests, typecheck and scoped diff check passed. No account was changed.

- AccountsView bulk delete, reset-error-status and token refresh now use the
  shared confirmation dialog. Chinese/English messages identify the operation
  and selected count. Dialog captures IDs at opening, blocks duplicate submit
  while pending, and participates in the existing refresh-pause condition.
  Existing partial-failure selection handling is retained. Added cancellation,
  captured-selection and duplicate-submit tests; updated refresh flow tests.
  Eight AccountsView test files / 51 tests, typecheck and scoped diff check
  passed. Existing mock-provider warnings remain. No real account mutation
  executed; populated browser confirmation visuals still need acceptance.

- AdminAccessKeysSettings rotation, revocation and revoked-record deletion now
  use the shared ConfirmDialog instead of native browser confirms. Existing
  localized warnings and step-up authentication are retained; review closes
  before the authentication dialog opens. Cancellation calls no mutation API.
  Updated behavioral tests exercise cancellation, server failures, one-time
  rotated secret display and deletion only after server acknowledgement.
  All 16 settings tests, typecheck and scoped diff check passed. Test fixtures
  still emit missing common.close translation warnings. No real credential
  was changed; populated browser confirmation visuals remain unverified.

- Audit records now use the shared mobile record layout below the desktop
  breakpoint; desktop retains its table. Actor, action, request path and IP
  content wrap on mobile rather than hiding behind fixed columns. Shared mobile
  field labels no longer shrink when adjacent content is long (bounded to 40%).
  Chrome inspected populated records at 390px; 320px DOM geometry confirmed
  the action label retained 24px and document width did not exceed the viewport.
  Viewport restored. DataTable 23 tests, typecheck and scoped diff check passed.
  Audit detail interaction and populated IPv6 visual acceptance remain untested.

- DataTable now uses one viewport-width empty state for both card and scroll
  modes instead of placing feedback in the wide table body. Resize tracking
  follows the actual wrapper reference when empty/loading/results replace it.
  Added empty/loading/result transition coverage preserving sort direction.
  Frontend regression: 521 files / 4153 tests passed; typecheck passed. Chrome
  checked populated audit records, a temporary no-match search at 390px, and
  reset back to populated results. Search and viewport restored; no records
  deleted. Other consumers still require their own visual acceptance.

- Usage history empty feedback now lives outside the horizontally scrolling
  table, fixing clipped text observed at 390px. The table remains mounted to
  preserve sort state across empty/loading/populated results; the irrelevant
  IP-geolocation toolbar is hidden without rows. Column settings use the
  shared ghost action and chart granularity has an accessible label. Chrome
  verified the empty layout before/after and restored viewport. Two suites /
  46 tests, typecheck and scoped diff checks pass, including a new state
  transition test. Populated history and dark mode were not visually verified
  in this pass. No usage records, IP bans or account values were changed.

- Monitoring analysis now uses two columns before the desktop three-column
  layout, and concurrency/switch/throughput waits until 2xl for four columns.
  Health/realtime and system metrics also avoid premature dense desktop grids.
  Error distribution uses the shared ghost details action, a bounded doughnut
  with a center count, and aligned category/count definitions. Three monitoring
  suites / 10 tests pass. Chrome checked the 1024px layout and 390px header,
  restoring the viewport. The current window has no errors: the populated
  doughnut remains a live visual gap. No monitoring setting was changed.

- Shared selectable mobile rows now place their checkbox beside the first
  field, removing the separate selection row and duplicate spacing. Desktop
  fixed-column shadows are narrower and lighter. User identity text can wrap;
  mobile tools, batch actions and creation no longer squeeze labels vertically.
  Chrome checked one populated user row at desktop, 390px and 320px, including
  selected/unselected UI and a dark-mode check. Viewport, theme and selection
  were restored. Three suites / 43 tests and typecheck pass. No user or balance
  was modified; other shared-table consumers still need visual verification.

- Redeem code filters/actions now share a wrapping desktop toolbar with a
  two-column mobile action area and full-width search; long code values wrap
  beside copy controls. Announcement search/status/actions use the same compact
  desktop and two-row mobile arrangement as promo codes. Both tables have
  accessible page names. Subscription mobile search/platform now span the
  full filter width. Chrome checked desktop redeem/announcement and 390px
  redeem/announcement/subscription empty states, including layout refinements.
  Three existing suites / 12 tests, typecheck and diff checks pass. Populated
  lists and dark variants remain live verification gaps. No records changed.

- Promo code toolbar now keeps search, status and actions on one desktop row,
  with full-width search at 390px and a stacked fallback at 320px. Long code
  values can wrap next to their copy action; the table has an accessible name.
  Chrome checked desktop/390px/320px empty states and restored the viewport.
  Typecheck and diff checks pass. Populated rows remain unverified live; no
  promo code or usage record was created or modified.

- Lottery administration: pool metadata is now a two-column summary rather
  than a dense sentence; shared Toggle, compact add action, ghost cancellation
  and open desktop prize column match the shell. Save fieldsets lock pending
  drafts; duplicate saves are rejected. Pool/prize deletion uses the shared
  danger dialog and captures the target pool/id, with cancellation and pending
  guards. Four lottery suites / 48 tests pass, including three new action tests;
  typecheck and diff checks pass. Chrome verified populated desktop, 390px light
  and dark layouts, plus opening/cancelling pool deletion. Theme and viewport
  restored. No prize, pool, odds, site setting or balance was modified. A final
  redundant narrow-screen divider was removed after visual review.

- Priority scheduling now has a bounded, two-column mobile filter layout and
  compact ghost actions. Removed the duplicate candidate refresh control;
  sticky group statistics and clearing use a wrapping toolbar with smaller
  section headings. No scheduling or clearing logic changed. Four direct
  suites / 36 tests and typecheck pass. Chrome desktop and 390px error/empty
  states were checked; desktop window-label width was increased afterwards.
  Local configuration/catalog reads failed, so populated scoring, configuration
  and sticky binding states remain unverified in the live browser. No scheduling
  configuration or session bindings were changed.

- Request capture component now uses open sections for statistics, creation,
  records and detail instead of nested cards. Task actions and pagination use
  compact ghost controls. Shared danger confirmation snapshots the deletion
  target; pending operations reject duplicate submissions and cancellation.
  Three direct tests cover cancel, pending deletion and failure recovery;
  typecheck and diff checks pass. The component has no current router reference,
  so live page verification remains outstanding. No capture data was deleted.

- Frontend regression checkpoint: 520 files / 4145 tests passed before the
  request capture changes above. The system log confirmation was opened and
  cancelled without mutation, and the normal desktop light appearance was
  restored and checked. Mobile/dark dialog screenshots were inconclusive due
  to capture scaling and are not accepted as visual verification.

- System log cleanup and runtime reset now use the shared danger confirmation
  dialog instead of browser confirm. Existing warning copy and API payloads
  are preserved; pending operations lock confirmation/cancel and prevent
  duplicate submissions. Ten log tests pass including cancellation, pending
  cleanup and failed-reset recovery; typecheck passes. This pass uses mocked
  mutations only: no real cleanup or runtime change occurred. Live dialog
  visuals and dark mode are still unverified.

- System logs now render narrow-screen entries with paired time/level and
  full-width host/details; long hosts and message URLs wrap without requiring
  horizontal scrolling. Desktop retains the table. Removed outer table rules
  and header fill, and converted reset/health actions to ghost styling.
  Chrome verified two real log entries at 390px, including long remote-fetch
  errors. Viewport restored; no cleanup or runtime settings changes executed.
  Eight existing log tests, typecheck and scoped diff check pass. Dark mode
  and native cleanup/reset confirmation redesign remain unverified/unmodified.

- Supplier management moves each supplier's actions beside its name/status
  above the metrics and pricing check, with a wrapping toolbar on narrow
  screens. Nested heading is compact; editor removes repeated section rules
  and deletion cancel uses ghost styling. Add/edit/delete are disabled while
  refresh/save is pending. A dedicated toolbar test verifies pending locks;
  19 related pricing/profit tests pass, as do typecheck and scoped diff check.
  Chrome inspected the real empty panel and 390px add form, then cancelled
  without saving and restored viewport. Populated cards and dark mode remain
  visually unverified; no credentials entered or provider writes performed.

- Supplier costs combines date and refresh controls with its heading, uses
  a compact ghost action, and exposes pending state while preventing duplicate
  refreshes. Date/channel changes clear the report; stale successful or failed
  requests cannot overwrite the current selection. Three supplier tests and
  five channel operations tests pass, plus typecheck and scoped diff check.
  Chrome rechecked the 390px channel heading/refresh alignment after its final
  refinement. The apparent visible closed sidebar during resizing was only
  an intermediate animation frame: a subsequent DOM measurement confirmed
  aria-hidden=true and left=-256px. No sidebar code changed. Viewport reset.
  Supplier report visuals still lack live data; no account/provider writes ran.

- Channel operations uses a bounded two-field responsive filter grid with
  a lightweight apply action and title-aligned refresh. Delete/detach native
  confirmations now use the shared danger dialog with the selected name;
  channel and revision snapshots reject stale confirmations, and pending
  requests cannot be resubmitted. Cancellation preserves assignment selection.
  Five channel operations tests pass, including expected membership/revision,
  cancel, delete and pending detach behavior; typecheck and scoped diff pass.
  Chrome inspected desktop and 390px filters with no configured channels.
  The subsequent header alignment refinement still needs visual recheck.
  Populated tables, confirmation visuals and dark mode are not verified here.
  No channel assignments, upstream removals or provider operations ran live.

- Backup management replaces native restore/delete confirmation and restore
  password prompts with the shared in-app confirmation dialog. The selected
  file and archive-specific warning are retained; password is cleared on
  cancel/submit, and the confirmation closes before existing step-up runs.
  Pending deletion disables repeat submissions and record mutations. Secondary
  connection/refresh actions use ghost styling. Backup tests (13) and coverage
  inventory tests (6) pass, plus typecheck and scoped diff check. Tests cover
  archive flags, cancellation, pending duplicates and password requirements;
  step-up is mocked, not a live authentication verification. Chrome inspected
  the settings tab and 390px storage form; no live backup, restore, delete,
  connection test or settings save was executed. Viewport restored. Populated
  record/dialog visuals and dark mode still need live verification.

- Subscription loading states now distinguish API failure from an empty list,
  expose a named loading status and offer an unobtrusive refresh action. The
  regression test covers failure, pending retry and recovery to the true empty
  state. Chrome inspected the current logged-in desktop empty state only; no
  subscription purchases or renewals were performed. Populated cards, mobile
  and dark mode are not visually verified in this pass. Typecheck and scoped
  diff checks pass. Current complete frontend regression: 519 test files and
  4136 tests pass; existing warning output remains. This is behavioral test
  evidence, not full-project visual acceptance.

- User Keys: bounded three-field filter grid with full-width search and
  paired group/status controls on mobile; both selects and the table have
  translated accessible names. Refresh/column/clear-selection actions use
  ghost styling and create no longer doubles icon spacing. Chrome checked
  the populated masked-key list and 390px filter layout; viewport restored.
  No key creation, rotation, deletion, disabling or group changes executed.
  31 existing key tests, typecheck and scoped diff check pass (existing
  component-stub warnings remain). This pass does not verify dark mode
  or mutation dialogs.

- Profile login bindings: email retains a full-width management row while
  other providers use a two-column open layout on desktop and one column
  on mobile. Secondary actions use ghost styling, long values wrap and
  email/code/password inputs have explicit accessible names. Chrome checked
  desktop provider rows and 390px collapsed/expanded email management;
  closed the form and restored viewport without changing credentials,
  sending a code or binding accounts. 28 identity-binding tests, typecheck
  and scoped diff check pass. Bound third-party details and dark mode
  remain outside this visual pass.

- Mobile brand fix: browser measurement found the logo compressed to about
  8px by a shrinking brand link plus the global image max-width. The shared
  mobile header now reserves 74px for menu/brand, keeps the mark at 24px,
  hides the truncated name and reduces horizontal padding. Below 360px the
  locale action moves beside second-row navigation. Chrome measured a
  24x24 logo and no document horizontal overflow at 390px and 320px;
  screenshots checked the shared header on the user dashboard. Default
  viewport restored. Thirty header/branding tests and scoped diff check
  pass. Extreme custom logos, large balances and other locales still need
  dedicated visual review.

- Shared DataTable mobile sorting: browser review of populated Users found
  nine sort buttons consuming three rows. Replaced the button wall with one
  native field selector and a direction action, preserving every sort field
  and the existing server/client sorting semantics. Added Chinese/English
  labels and tests for client row order and server direction/field events.
  31 table/i18n/inventory tests, typecheck and scoped diff check pass. Chrome
  verified the populated Users view at 390px in light and dark themes;
  restored theme/viewport. Desktop dark filter popover was also inspected.
  No account or financial operations were executed. Other table consumers
  still require their own populated responsive visual review.

- Plugins: softened toolbar/test/disable actions and removed the redundant
  header divider. Shared confirmations now identify the plugin/version for
  untested enable, disable and uninstall; confirmation closes before the
  existing step-up challenge opens. Actions retain step-up and reject
  concurrent execution. Nine plugin tests, typecheck and diff check pass.
  Chrome checked desktop and 390px empty-list layouts, then restored the
  viewport. No plugins were installed, enabled, tested or removed. Populated
  cards, confirmations and dark-mode visuals remain unverified.

- Email template editor: ghost secondary actions, lighter header/empty
  notice and shared restore confirmation identifying the selected event
  and locale. Restoration snapshots its target, locks selection/editing
  while pending and prevents duplicate submissions. Three new tests cover
  cancellation, pending execution and failure preserving the draft;
  typecheck/diff check pass. No live template restoration was performed;
  browser visual acceptance remains outstanding.

- Shared overlay inventory now includes
  `frontend/src/components/admin/qqbot/QQBotDiagnostics.vue` (90 surfaces).
  The full frontend run reached 4,130 passing tests and one inventory-count
  failure caused by this added shared dialog; the count and entry were
  reconciled without weakening coverage assertions. Production build passes
  with the existing large-chunk warning. Inventory coverage does not prove
  browser visual acceptance of all listed surfaces.

- QQ diagnostics now use the shared confirmation dialog instead of a native
  browser confirm. The cost warning and copied probe list are preserved;
  pending execution blocks repeated confirmation/cancellation and stops on
  the first unsuccessful probe. Tests cover cancellation, blocked batches
  and pending controls. Refresh uses shared ghost/icon styling. Job and
  moderation records remove the redundant filter rule and use shared
  pagination icons, ghost actions and tabular time/counts. Typecheck,
  scoped diff check and 47 setup/record/member-entry tests pass. No live
  probes were run; populated diagnostics/dialog and records visual review
  remain outstanding because the local QQ API is unavailable in prior
  browser checks. This pass provides code/test evidence, not visual signoff.

- QQ records: compact heading, ghost header/pagination actions and shared
  line icons, bounded query toolbar with named icon-only refresh, semantic
  dividers and tabular timestamps. Desktop table scroll region is named
  and keyboard focusable. Updated two refresh test selectors to the
  accessible name; all 26 records/member-entry tests, typecheck and scoped
  diff check pass. Chrome verified desktop header/query/error state only:
  the local records API returns 404. Populated rows, mobile and dark
  visuals remain unverified; no records or settings were changed.

- IP management dialogs: replaced batch-entry SVGs with shared icons,
  flattened parse statistics and allowed them to wrap, softened cancel/close
  actions, and removed solid detail-table backgrounds. Report and account
  scroll regions are keyboard focusable and explicitly named. Typecheck,
  scoped diff check and 16 IPv6/credential tests pass (existing stub warnings
  remain). Chrome inspected the create form and 390px empty batch form;
  cancelled without saving and restored viewport. Populated parse results,
  edit/report/account dialogs and dark visuals remain unverified.

- IP management toolbar now separates the bounded three-field filter grid
  from grouped list actions: diagnostics left, import/export/create/delete
  right. Secondary actions use shared ghost styling and consistent small
  icons without doubled margins. Search/protocol/status have explicit names.
  At 390px search spans both filter columns and operation groups wrap.
  Chrome checked desktop/mobile empty-list states; viewport restored and no
  proxy tests, synchronization or writes were triggered. 24 filter/IPv6/
  credential tests pass, plus typecheck/diff check. Tests still log incomplete
  Mihomo mocks and table-stub attribute warnings; populated tables and
  dialogs remain outside this visual pass.

- Login protection: bounded search/status grid with 2:1 field widths and
  lightweight reset/refresh actions, tabular counts/timestamps, and detail
  fields grouped by whitespace instead of per-field rules. Long detail
  values now wrap anywhere. Chrome checked desktop and 390px mobile empty
  list and populated policy summaries; viewport restored. Typecheck and
  scoped diff check pass. No protection or release actions were changed or
  executed. Populated records/detail and dark visuals remain unverified.

- Registration protection records: separated query actions from fields, then
  corrected the global flex override with a scoped grid and bounded toolbar.
  Table cells use compact padding, bounded wrapping IP/email and tabular
  timestamps; detail/pagination icons and ghost review/cancel actions match
  the shared style. Error messages use a slim accent. Five existing tests,
  typecheck and diff check pass. Chrome checked empty source records at
  desktop and 390px, and rechecked desktop after the grid correction. No
  settings or restrictions were changed. Populated rows/review and dark mode
  still need visual verification.

- Audit logs follow-up: removed the redundant filter divider, reduced reset
  and modal cancellation emphasis, normalized trash icon spacing, added
  tabular time/latency values and named the TOTP input. Chrome inspected the
  populated desktop list and settled 390px mobile layout; filters wrap into
  two columns with actions below. Viewport restored. No logs were cleared.
  Vue typecheck and scoped diff check pass. Detail/custom-date/TOTP dialogs
  and dark-mode visuals were not exercised in this pass.

- Follow-up browser inspection of `/admin/qqbot/overview` confirmed navigation
  and lightweight controls; the overview API responds 404, so runtime data
  sections are not currently available for visual verification. No diagnostics
  or settings writes were triggered. Payment routes remain disabled as recorded
  in the preceding payment entry.

- Payment dashboard and plan list refresh controls now match the icon-only
  ghost pattern; plan actions have consistent icon treatment, controls wrap,
  and distribution values wrap safely. QQ bot overview now uses shared icons
  for checks and labeled lightweight navigation instead of glyph statuses and
  filled secondary actions. The existing reusable payment summary/chart
  layout remains card-light. 34 focused order/payment tests and 13 QQ member
  entry tests pass; Vue typecheck and scoped diff check pass. Local payment is
  disabled and redirects /admin/orders to overview, so dashboard/plan browser
  rendering was unavailable; API/payment settings were left untouched.

- Order filters now separate refresh from the four-field grid, and detail
  values wrap long content with tabular numerals. Refund and plan editors
  use light wrapping cancel footers, pending-dialog locks and duplicate-submit
  guards. Plan fields have associated labels/accessibility names; refund info
  uses the shared icon. Thirty-four focused payment/order/plan tests pass,
  including pending submission guards; typecheck and diff check pass. Chrome
  navigation to /admin/orders returned to overview with payment disabled,
  matching the router guard. No payment setting or transaction was changed.
  Live payment-page desktop/mobile/dark visual acceptance remains outstanding.

- Model plaza filters now align labels/search in a consistent grid, use 36px
  desktop chips with 44px mobile/coarse targets and an input-height clear
  control. Groups use open divided sections rather than enclosing cards;
  description/error surfaces are lighter and long descriptions wrap. Fifty
  filter/group/pricing tests, typecheck and diff check pass. Browser navigation
  to the local model plaza redirected to admin overview; route code contains
  the matching disabled-feature guard. No feature setting was changed, and
  this pass does not establish live model-plaza visual acceptance.

- Help-document management actions now use shared line icons, named delete
  controls, light pagination and an explicit editor cancel action. Preview
  stays left and save/cancel right in a wrapping footer. Delete uses shared
  confirmation including the document title and guards duplicate submission.
  Existing preview and new cancellation tests pass (2); typecheck/diff pass.
  Chrome inspected populated desktop list and blank editor, then cancelled.
  No document was saved, published or deleted. Mobile/dark, populated editor
  and pagination interaction remain unverified for this follow-up.

- Email broadcast create/cancel/retry now use shared confirmation dialogs;
  task actions include the task title, cancellation keeps danger semantics,
  and pending confirmation rejects duplicate execution/dismissal. Create and
  test controls cannot overlap; secondary footer/test actions are light.
  Four focused mocked-API tests cover cancellation, pending duplicate guards,
  creation payload and selected cancel/retry IDs. Typecheck and diff pass.
  Chrome checked creation confirmation and cancelled both dialogs; no task
  or email was sent. Populated task confirmations, mobile and dark visuals
  remain unverified. Initial test mock omitted createI18n; partial mock fixed
  the harness and the final test run passed.

- Announcement editor now separates content and publishing controls into a
  desktop two-column composition with a subtle divider; narrow screens stack
  the fields. Read-status search/refresh stay in one shrinkable toolbar and
  secondary footer actions use ghost styling. Chrome checked desktop and
  390px creation, scrolling to dates/targeting and cancelling without saving;
  viewport restored. Fifteen related tests, typecheck and diff check passed.
  Popup tests emitted missing time-label warnings; the corresponding labels
  exist in the real Chinese common locale. Populated read-status and dark
  editor visuals remain unverified. Actual ticket routes use TicketsPage.vue;
  unconnected SupportTicketsView/SupportTicketDetailView files were not edited.

- User create/edit fields now have linked labels (custom role selector has an
  accessible name), named ghost password-generation controls and shrinkable
  password input wrappers. Edit copy target spans input height with keyboard
  focus styling. Create/edit, balance, group replacement and allowed-group
  footers use wrapping light cancel actions. Four existing suites / 18 tests,
  typecheck and diff check passed. Chrome verified desktop create layout and
  closing without entering credentials or creating an account. Edit/password
  filled states and mobile visuals remain unverified; no key-list change was
  necessary in this pass.

- Bulk user limits now use the shared confirmation dialog with the reviewed
  selection/value snapshot, a light cancel action and wrapping footer. Pending
  requests lock dismissal and reject duplicate confirms. Ten tests pass,
  including negative-concurrency preservation, zero RPM, cancellation, error
  retry and the pending snapshot. Typecheck and diff check pass. Actual Chrome
  verified opening the confirmation, its line-separated summary, cancelling
  back to the unchanged draft, closing and clearing selection. No limits were
  applied. Mobile and dark confirmation visuals remain unverified.

- Consolidated regression before the quota-confirmation follow-up passed all
  516 files / 4119 tests in 53.71s. This establishes automated regression
  coverage only, not complete route/state visual acceptance.

- Platform quota clear/reset operations now use the shared nested confirmation
  instead of native browser prompts. Clear still changes local fields only
  after confirmation; reset retains window-specific busy feedback and prevents
  duplicate submissions/cancellation while pending. Main footer uses a light
  cancel action and locks during save/reset; subscription notice uses a side
  accent. Updated 29 focused tests cover cancel, confirm, unchanged clear
  persistence behavior and pending duplicate protection. Actual Chrome checked
  clear confirmation/cancellation and closing the original form without saving.
  No quotas or usage windows changed. An initial build found a missing reset
  success-message variable; fixed and rerun successfully. Final production
  build (including locale/type checks), focused tests and diff checks pass.
  Existing large-chunk warnings remain. Populated reset and mobile confirmation
  visuals remain unverified.

- Composite group routing editor now uses shared named icon actions for
  refresh/edit/delete/preview, a light cancel/close hierarchy and linked input
  labels. Editor columns can shrink; headings, result badges and action rows
  wrap, and duplicate footer top spacing is removed. Three group suites
  (19 tests), typecheck and diff check passed. The composite-platform suite
  is a static options check, not a live editor test. No composite group was
  created or changed; populated editor visual verification remains pending.

- Shared confirmations now use a light cancel action, wrapping footer and
  readable pre-line messages with long-token wrapping. Export counts wrap on
  narrow layouts and cancellation shares the ghost style. Auto-refresh uses
  the common line icons and tabular countdown; enabled state uses accent text
  instead of a perpetual loading animation. Actual Chrome inspection covered
  deletion confirmation (cancelled only) and the enabled monitor refresh menu,
  including Escape focus restoration. A first navigation immediately after
  closing the dialog did not transition; a subsequent click opened monitor
  normally. No refresh preference or data changed. Six shared-component
  suites (17 tests), typecheck and diff checks pass. Export/live long-message
  mobile states remain unverified.

- Redemption generation now uses responsive paired numeric fields, full-width
  type/group/expiry sections and a persistent dialog footer. Batch-edit fields
  use subtle separators and named inputs, with footer controls linked to their
  form. Selection summary is an open divided strip; delete-unused remains a
  semantic danger-text action with the original confirmation. Actual Chrome
  inspection covered desktop balance generation and 390px subscription plus
  custom expiry, including visible footer and complete inputs. No codes were
  generated; cancelled and restored viewport. Batch regression now clicks the
  external footer submit button and checks native form association, preserving
  selected IDs and checked-field payload. Test, typecheck and diff check pass.
  Populated batch dialog and generation result visuals remain unverified.

- Promo-code create/edit forms now use a responsive grid: code and notes span
  the form; numeric limits share a desktop row. Fields have linked labels and
  status has an accessible name. Cancel/close and list refresh use ghost
  controls. Promo/redeem copy buttons share named icon-control sizing;
  redemption toolbar secondary actions are light, with named filters and
  selection checkboxes. Actual Chrome inspection covered the empty lists,
  promo creation on desktop light/dark and at 390px. The mobile screenshot
  rendered correctly this time: every input measured within x=24..366 and
  the form switched to one 342px column. Cancelled without submitting,
  restored light theme and default viewport. Redemption batch-update test,
  typecheck and diff checks passed. Populated/edit-state visuals remain open.

- Subscription search-clear controls now use dedicated absolute positioning,
  avoiding generic button positioning conflicts in both filter and assignment
  forms. Bulk actions use light controls with semantic revoke color. Desktop
  browser selection/clear verified filter alignment (44px wide, 36px high,
  matching the input bounds). 31 subscription tests and typecheck passed.
  Assignment-form, selected-row and mobile visual states remain pending.

- User and group list secondary toolbar actions now share ghost styling;
  user bulk deletion retains danger text and its existing confirmation flow.
  User filter/column options expose pressed states; icon-only controls and
  group filters have explicit accessible names. Desktop browser inspection
  covered populated lists, user selection/clear and the filter menu without
  modifying account/group records or preferences. 34 user/group tests,
  typecheck and diff checks passed. Mobile/dark and full dialog verification
  remain pending; these checks do not establish project-wide completion.

- Account tools column controls now share menu styling, wrap labels and expose
  selected state. Pending-list feedback uses a wrapping side-accent notice
  with a light action and status semantics. Browser desktop inspection of the
  empty account page and tools menu confirmed the shared presentation; the
  unselected bulk bar was tightened to one row and visually rechecked. No
  account or column setting was changed. Ten account selection/column tests,
  typecheck and diff checks passed. Populated and mobile states remain pending.

- Account bulk actions now separate selection information from wrapping
  actions on an open divided surface. Selected-row editing is the sole primary
  action when rows are selected; secondary actions use neutral surfaces and
  destructive actions retain semantic text color. Buttons wrap long labels
  and meet 44px height on mobile/coarse pointers. Header refresh is a named
  ghost icon control; creation retains the primary style with a plus icon.
  Three mounted bulk-action tests pass, including event preservation and
  enable/disable boolean direction after reordering. Typecheck and diff checks
  pass. Populated browser and responsive visual verification remain pending.

- Usage filter follow-up: final equal-column desktop grid inspected in Chrome.
  Missing optional filter values now display their existing All option by
  normalizing undefined to null only at the Select display boundary. Existing
  parent query values remain unchanged until a selection. Ten filter tests
  pass, including real Select rendering for usage/errors/ranking defaults and
  update emission. Typecheck/diff checks pass. Browser confirms All labels
  instead of generic placeholders; no records were modified.

- Usage filters now take the full toolbar width, with equal responsive grid
  columns and a separate wrapping action row. Refresh/reset/cleanup use light
  actions while export remains primary. Selects have descriptive names.
  Search clear controls use dedicated positioning rather than conflicting
  generic button styles. Desktop Chrome verified user search, selection and
  clearing; measured clear/input vertical bounds match exactly (36px high).
  Seven filter regression tests, typecheck and diff checks passed. The two-row
  desktop layout was inspected before the final equal-column adjustment;
  mobile/dark and populated record visual coverage remain pending.

- Proxy follow-up: at 390px, DOM measurements show all standard fields within
  the viewport, with credentials stacked and no document horizontal overflow.
  The viewport screenshot was incorrectly scaled by the capture backend, so
  this is geometry evidence, not complete mobile visual acceptance. Desktop
  dark-mode creation was inspected through the bottom fields and fixed footer;
  cancelled, reset viewport and restored light mode without submitting data.
  Added missing create/edit field labels and descriptive select names; the
  live creation accessibility tree confirms names. Type and diff checks pass.

- Proxy create/edit credentials now share a responsive two-column row on
  desktop, with named visibility controls and linked labels. Expiry presets
  use light selected surfaces and pressed states; creation mode controls wrap.
  Desktop Chrome inspection confirmed the more compact creation form and
  corrected visibility-icon alignment. Cancelled without creating proxies.
  Five proxy/expiry test files (39 tests), typecheck and diff checks passed.
  Test stubs still emit existing missing-Mihomo-method and attribute warnings.
  Mobile, dark mode and populated edit-state visual verification are pending.

## Rose shell integration, November 27, 2026

This pass remains in progress. Shared styling and passing component tests do
not establish visual coverage for every route or state.

- Group name/description locale fields now use the shared ghost action,
  wrapping label row and bounded, wrapping locale options. Input labels retain
  caller IDs or use unique generated IDs; locale selection exposes its active
  state and menu relationship. Escape restores trigger focus and focus leaving
  dismisses options. Eleven mounted tests passed, including existing language
  editing/required-field behavior and new focus/label checks; type and diff
  checks passed. Live browser visual coverage remains pending for this field.

- Browser follow-up: TLS empty state and creation editor were inspected at
  desktop and 390x844, including scrolling to ALPN and the fixed footer; the
  draft was cancelled. Populated TLS rows and dark theme remain unverified.
  Error passthrough creation revealed squeezed two-column fields on mobile
  and nested section frames. These now use responsive columns and open divided
  sections, labeled fields, theme-accent selection controls and shared row
  actions. Browser recheck at 390x844 confirmed readable fields, wrapping
  platforms, response options and reachable footer; cancelled without saving.
  Existing rule toggle tests and type checking passed. Populated rule rows,
  desktop editor after this change and dark theme still need visual coverage.

- TLS fingerprint profiles now use an unframed scrolling table, shared named
  edit/delete icon actions, wrapping header/footer actions and a responsive
  one/two-column editor. Form labels are linked to their inputs and GREASE
  uses the shared accessible switch. A mounted test passed for YAML parsing,
  switch updates and the mocked create payload; component type checking and
  diff checks passed. Browser visual coverage remains pending; no live profile
  was created or deleted.

- Codex manifest account selection now uses compact wrapping selected items,
  shared theme surfaces, independent removal targets and wrapping search rows.
  The search field has an associated label and validation description; removal
  names are localized. Escape returns focus to search and closes results,
  typing reopens them, and leaving the control closes the popup. Five component
  tests passed for selection/removal, configuration guards, validation and
  dismissal; type checking and diff checks passed. Live browser visual coverage
  for this field remains pending; no group configuration was saved.

- User group replacement uses a compact radio list with selected surfaces and
  visible keyboard focus instead of double-bordered cards. Before/after group
  names can wrap independently; footer actions wrap and expose busy state.
  Backup monthly archive controls now use shared neutral/primary tokens,
  themed checkbox accents and a shared completion action. Fifteen related
  tests passed, covering migration feedback/errors and archive selection,
  retention validation, keyboard dismissal and deletion confirmation. Type
  checking and diff checks passed. This pass did not execute real migration,
  backup or restore operations; browser visual coverage remains pending.

- Shared OAuth authorization uses open divided steps instead of nested blue
  frames, neutral copy and theme-primary controls. Small-screen content can
  shrink and the leading icon stacks above the form. Both reauthorization
  entry components use compact divided account information and wrapping
  method/footer controls; the legacy pixel icon frame is removed. Safety
  notices and error surfaces remain distinct. Seven related tests passed,
  including new mounted generation/copy/refresh-token guard tests. No real
  authorization was submitted. Chrome verified the shared manual Claude
  authorization flow through account creation at desktop and 390px widths:
  steps wrap and fixed footer actions remain visible. The form was cancelled
  without generating a URL or submitting credentials, and viewport restored.
  This check exposed an English default method heading and native blue radio
  accent; both now follow translation/theme tokens with regression assertions.
  Reauthorization-specific and other provider states remain visually unverified.

- Single-account testing uses keyboard-operable image preview buttons,
  named selectors and lightbox close control, and removes redundant media
  preview frames. Footer controls wrap. Five single/batch account tests and
  type/diff checks passed. No live probes or browser visual checks ran in
  this pass.

- Group reasoning-effort mappings use separated open rows rather than
  individually framed cards. Add/remove controls use shared ghost buttons;
  the section heading wraps with its action. Existing validation and policy
  logic remain unchanged. Twenty-two component/policy tests passed, including
  mapping removal. Browser visual verification remains pending.

- Batch account testing replaces four large framed statistic cards with a
  compact metric strip, uses shared inputs, and removes the result table's
  outer frame. Duplicate result dropdown/chips become one wrapping button
  group with pressed states. Progress exposes numeric semantics and reduced
  motion is respected. The stream test passed with added 401 filtering,
  return-to-all and progress assertions; type and diff checks passed.
  Browser visual verification remains pending; no live account probes ran.

- Shared monitor advanced-request controls now stack header name/value fields
  on narrow screens instead of reserving a fixed 208px name column. Add,
  remove and format actions use shared ghost controls; body modes use flat
  selected surfaces. Header rows have unique accessible names and validation
  errors expose alerts/invalid states. Eighteen related tests, type checking
  and diff checks passed, including new header edit/remove and JSON recovery
  tests. Chrome verified the shared controls at 390px in both template and
  monitor creation dialogs; header inputs stack without crowding and template
  JSON formatting remains usable above the fixed footer. Forms were cancelled
  without saving and the viewport was restored. Dark mode remains unverified.

- Monitor template management uses separated list rows instead of framed
  cards, wrapping metadata and mobile-stacked ghost actions. Template names
  and descriptions have associated labels; provider/protocol choices expose
  pressed state. Both template and monitor forms use open protocol sections
  rather than nested blue panels; advanced settings retain their disclosure
  with a simple divider. Twenty related component tests passed, including
  protocol selection, request races and account selection. Type checking and
  diff checks passed. Chrome verified the populated Anthropic template list
  at desktop and template creation at 390px, including OpenAI protocol choices.
  The monitor creation advanced section was also checked at 390px. No template
  or monitor was created. Other provider lists and dark mode remain unverified.

- User platform quotas replace character-based reset controls with shared
  line icons and window-specific accessible names. Pending resets expose
  busy feedback with reduced-motion support; clear-all uses a lightweight
  danger action, retaining confirmation. Twenty-eight component tests passed,
  including unique names for all 39 controls and pending-state recovery.
  Type and diff checks passed. Browser visual verification remains pending.

- Group rate multipliers now match the RPM dialog: open summary, shared table
  inputs, lightweight batch/clear/remove actions and accessible field names.
  Long search results and footer content can wrap. Fifteen existing editing
  and request tests, type checking and diff checks passed. Chrome verified
  the empty dialog at desktop and 390px without saving any rates; viewport
  override was reset. Populated table visual coverage remains pending.

- Group RPM overrides use an open summary/table rather than nested outer
  frames; clear/remove actions and row inputs follow shared controls. Search,
  RPM inputs and row deletions have accessible names; long search results and
  footer content can wrap. Sixteen existing editing/request tests and type
  checking passed. Chrome verified the desktop empty state without saving
  any overrides. Populated rows and mobile appearance remain unverified.

- User balance adjustment now has an open account summary and separated live
  balance preview rather than gray/blue nested cards. Long email/amount values
  can wrap, form labels are associated, deposits use the shared primary
  action and withdrawals retain danger styling. Five balance tests and type
  checking passed. Chrome verified the deposit preview at desktop and 390px;
  the dialog was cancelled without submitting or changing account balances,
  and the viewport was restored. Withdrawal browser coverage remains pending.

- AdminOrdersView now uses the shared ghost-button treatment for row actions,
  with risk color limited to cancellation/refund actions. Query controls have
  accessible names and responsive widths. Its actual inline detail switches
  to a single column on narrow screens, retaining refund-request and audit
  information. Eight new view tests cover seven status-dependent action sets
  and opening details with CNY payment/USD balance amounts. All 26 related
  payment/view tests and TypeScript checking passed. Browser visual coverage
  of this feature-gated route remains pending; no payment configuration was
  changed to expose it.

- Payment detail/refund components use divided information sections instead
  of nested refund-history and balance cards. Actual refund warnings and
  confirmation remain prominent. Refund inputs have associated labels;
  detail actions retain status gating and explicit button types, and orders
  without actions no longer leave an empty action divider. Eighteen payment
  component tests passed. The local browser menu does not expose payment
  management (feature-gated); these dialogs are not newly browser-verified.
  AdminOrdersView uses its own inline detail, not AdminOrderDetail; the later
  entry above records its separate implementation and regression checks.

- Mobile header navigation no longer shrinks text links into 44px slots.
  Rose mobile grid rules now outrank the component's legacy three-column
  layout. Browser DOM measurements at 390px confirmed a 350px navigation row
  with non-overlapping 55/69/82px links and 20px gaps. Longer sets may wrap.
  Original viewport restored after testing; desktop layout is unchanged.

- Shared filter-grid and explicit query-controls inputs/selects use open
  baselines instead of boxed fields; edit forms keep their full boundaries.
  Focus outlines and coarse-pointer minimum heights remain explicit. System
  log selectors now expose meaningful accessible labels. Chrome verified the
  log query area at desktop and 390px widths, including dropdown and focus.
  Select, usage filter and log tests passed (29 tests); production build and
  locale checks passed with existing chunk/Browserslist warnings. The mobile
  header quick links still look crowded and need a separate spacing pass.

- System logs prioritize query controls and results before runtime settings;
  all settings remain directly visible below the list. Destructive cleanup is
  separated from search/reset, and zero dropped/failed counters are neutral.
  Eight log tests and TypeScript checking passed. Chrome verified the local
  desktop query, empty result and configuration order; populated/mobile log
  rendering is not newly verified by this pass.

- Alert events now use an open divided section, shared refresh control and
  contained horizontal scrolling. Mobile event rows support Enter/Space;
  desktop titles are keyboard-accessible buttons. Event pagination and rule
  duration tests passed (10 tests), along with TypeScript checking. Chrome
  review of the local operations page verified rule lists at desktop and
  390px widths; the duplicate rule-dialog heading was removed. The local event
  list is empty, so populated event rows are covered by component tests only.

- Operations email notifications use open summary columns and divided editor
  sections instead of nested filled cards. Recipient chips use rose tokens,
  wrap long addresses, and expose named removal targets. Recipient editing,
  validation, save completion and settings loading passed in 5 component tests;
  TypeScript checking passed. Browser visual review remains pending.

- The operations dashboard summary now uses an open health/KPI layout instead
  of nested filled cards; system resource metrics use quiet row dividers, and
  action accents follow the rose primary palette. Loading placeholders match
  the flatter summary and alert-list structure. Header/timezone tests passed
  (7 tests) and the frontend production build passed. Route-level screenshots
  have not yet been re-verified for this pass.

- Sidebar collapse control now lives as a bottom-edge handle attached to the
  expanded or 72px collapsed rail instead of a floating top control. The
  handle keeps the rose surface/line treatment, 44px coarse-pointer target,
  keyboard focus ring and reduced-motion behavior. Admin dashboard screenshots
  at 1440x900 verified both expanded and collapsed placement; AppSidebar tests
  passed (21 tests).

- Shared mobile table rows now render as one divided list rather than stacked
  bordered cards; row actions no longer add a second divider, selected rows use
  a soft rose surface, and mobile sort controls use a single-line/quiet active
  state. Loading skeletons follow the same divided-list structure. Desktop dense tables and pagination behavior are unchanged. Browser
  login state was unavailable for a new mobile screenshot, so this pass is
  covered by DataTable/Pagination component tests (23 tests) and the production
  build, not claimed as route-level visual verification.

- Monitor configuration choices use neutral single-line controls with quiet
  selected states and explicit keyboard focus. Monitor form and dashboard
  regressions passed in the shared 40-test run; production build passed with
  existing Browserslist data and Vite chunk/dynamic-import warnings.

- Auto-config's model billing, initial scheduling and upgrade sections now use
  open dividers instead of repeated raised cards. Group selection is presented
  as a compact divided checklist with a 40px row target. `vue-tsc -b` and the
  production build passed; authenticated route-level visual verification is
  still pending.

- Pelican test settings, plan list and history are now open divided regions;
  the account-quality summary and rule/operation workspaces use the same
  border-light surface structure. Its rule library now uses divided rows with
  quiet selected/checked indicators instead of nested outlined cards. Content
  layout, table density and actions remain intact. `vue-tsc -b` and production
  build passed; page-level visual verification remains pending because the
  prior authenticated browser session is unavailable.

- Mature-provider management replaces repeated bordered cards with one-column
  divided rows, unframed action targets and compact side accents for errors and
  low-balance warnings. Read-only fixture data checked at 1440px and 390px;
  document width remained 390px on mobile. Provider writes were blocked in the
  browser, so no provider credentials or records were changed. Full list state
  screenshots reviewed. ProviderProfit regression tests passed (12 tests) and
  production build passed; existing chunk-size and dependency-data warnings
  remain. Screenshots: `output/playwright/aivoza-provider-rows/`.

- Built-in BEpusdt wallet settings use open, divided rows, responsive fields and
  quiet icon/text actions. Desktop and 390px browser fixtures stayed within the
  viewport; wallet actions moved to their own row on mobile. Four component
  tests and production build passed. Only mocked reads were allowed during
  browser review; no BEpusdt settings were saved. Screenshots:
  `output/playwright/aivoza-bepusdt-manager/`.

- Settings tab viewport now observes width changes and reveals the selected
  tab after resize without using page-level scrollIntoView. Observer and
  animation frame are cleaned up with the watcher. Browser sequence
  1440/768/390/1100/390px kept the email tab fully visible with no document
  overflow; ArrowLeft selected USDT correctly. Fifty-three settings tests
  and production build passed.

- Shared header now measures its rendered height through ResizeObserver and
  updates the shell offset, removing the exposed-content gap above sticky
  settings tabs on mobile/tablet. Observer disconnects on unmount. Browser
  resize sequence 390/768/1100/1440/390px measured zero gap at every width
  (header heights 119/141/141/65/119px), with no document overflow. Twenty-four
  existing header accessibility/wallet tests and production build passed.

- Claude/Codex client version settings use open sections; Claude version
  bounds form responsive columns. Fingerprint/blacklist/whitelist rows wrap,
  shrink long values and use larger unframed removal controls and rose checks.
  All three rule types were added/removed in unsaved drafts; long values at
  390/1440px produced no page overflow. Zero writes. Fifty-three settings
  tests and production build passed.

- Subscription expiry, low-balance and quota notifications use open sections.
  Named balance fields and shared recipient switches replace inconsistent
  controls; recipient inputs shrink and deletion uses a named 44px button.
  Expanded balance/quota drafts checked at 390/1440px without page overflow;
  long-email add, enable/disable and delete succeeded. Zero writes or sends.
  Fifty-three settings tests and production build passed.

- SMTP and test-email settings use open sections with wrapping header actions,
  named fields and a mobile-stacked recipient/send layout. Disabled-email
  guidance uses a side accent. Unsaved enabled-email drafts checked at
  390/1440px without page overflow; TLS changed correctly. No connection
  test, email send or settings write occurred. Fifty-three settings tests
  and production build passed.

- Invoice configuration uses an open rose-accent section while retaining
  semantic status colors. Fee-payer options are native named radios with
  keyboard navigation; credential/timeout fields have accessible names.
  All three choices and ArrowRight verified in unsaved drafts; long URL and
  fake secret checked at 390/1440px without overflow or writes. Updated the
  existing submission test to select a radio, retaining its policy assertion.
  Fifty-three settings tests and final production build passed.

- Payment method selection uses flat marked options with pressed states;
  both Alipay options use shared switches (optional values render as false).
  Both switches and all six provider draft toggles verified at 390/1440px,
  without page overflow or writes. Help text has an accessible input name.
  Fifty-three settings tests passed; final build passed after correcting
  optional-boolean Toggle bindings found by the initial typecheck.

- Payment settings use an open wrapper and one/two/three-column amount fields
  instead of a narrow five-column layout. Product preview is unframed; key
  pricing inputs are named. Cancel-rate controls wrap and use shared Toggle.
  Enabled payment drafts checked at 390/768/1440px without page overflow;
  disabling the limit disabled both numeric inputs. Zero writes. Image-studio
  settings row alignment was corrected and errors moved below the switch.
  Fifty-three settings tests and production build passed.

- Site billing mode now uses an open section and named selector. All three
  modes were selected as unsaved drafts and checked at 390/1440px without page
  overflow or write requests. Risk allowlist guidance uses theme text color;
  the conditional session-block duration has an accessible name. Fifty-three
  settings tests and production build passed.

- Channel monitor, smart routing, available channels, subscription expiration
  and model plaza settings now use open sections with consistent switch gaps.
  Monitor mode buttons expose pressed state; v2/v1 correctly showed zero/one
  interval input. Both modes and expanded model-plaza long-text drafts checked
  at 390/1440px without page overflow. No writes. Fifty-three settings tests
  and production build passed.

- Login agreement configuration uses a flat mode selector with pressed states
  and divided document rows. Named date/title/slug/content inputs and larger
  delete controls improve editing access. Modal/checkbox mode drafts both
  selected correctly. Long-title/Markdown drafts checked at 390/1440px with
  no page overflow; adding/removing succeeded with zero writes. Fifty-three
  settings tests and production build passed.

- Custom menu settings use open divided rows, named fields and 44px ghost
  ordering/deletion buttons. Two unsaved menu drafts checked at 390/1440px
  without page overflow; moving a row retained its admin visibility and
  hide-open setting, and both drafts were removed. Zero writes. Checkbox
  uses the rose accent (computed rgb(163,79,106), 16px). Fifty-three settings
  tests passed; final production build passed after the accent adjustment.

- Site settings and custom endpoint drafts use open sections and divided
  rows, a restrained backend-mode accent, named inputs and larger delete
  controls. Long endpoint name/URL drafts checked at 390/1440px with no page
  overflow; adding/removing succeeded. Usage-record visibility now uses the
  shared accessible Toggle; changing its unsaved state succeeded. Zero writes.
  Fifty-three settings tests and production build passed.

- Web search emulation uses open sections and divided provider rows. Explicit
  keyboard-accessible expand buttons replace clickable headers; key actions
  have larger targets, quota/date fields stack on mobile, and proxy controls
  can shrink. An unsaved fake-key provider checked at 390/1440px without page
  overflow. Keyboard collapse/expand retained the date; test dialog opened and
  closed without running a search; provider deletion succeeded. Zero writes.
  Fifty-three settings tests and production build passed.

- Gateway forwarding uses an open section, paired address/TTFT fields on
  desktop and unframed system-prompt rows. Prompt controls have named,
  consistently sized ghost buttons; input/select names and switch spacing
  were improved. Unsaved long-text block checked at 390/1440px without page
  overflow; adding, moving up and deleting succeeded with zero write requests.
  Fifty-three settings tests and production build passed.

- Gateway scheduling uses an open section and unframed platform threshold
  fields with associated labels. Repeated range guidance is shown once;
  advanced child strategies use spacing instead of repeated rules. Ordinary
  and advanced drafts checked at 390/1440px without document overflow, with
  one OAuth multiplier in either state and eleven advanced weight inputs.
  Threshold draft retained across strategy toggle; no write requests. Final
  mobile check confirmed all eight threshold fields; fifty-three settings
  tests and production build passed.

- Upstream billing probe, Ollama Cloud and OpenCode Go usage settings use open
  sections. Usage timing fields form two columns on desktop and stack on mobile;
  OpenCode Go now uses semantic theme colors. Expanded sections checked at
  390/1440px with no document overflow. OpenCode Go disable/re-enable retained
  the unsaved timing draft; zero write requests. Fifty-three settings tests
  and production build passed.

- Request rectifier settings use an open section with spaced switch rows,
  a single side-accent for custom patterns, named inputs and larger removal
  controls. Expanded API-key pattern drafts checked at 390/1440px with a long
  value and no document overflow; adding and removing a pattern succeeded.
  Zero write requests. Fifty-three settings tests and production build passed.

- Gateway 529/429 cooldown and stream-timeout settings use open sections;
  stream action and thresholds use responsive columns with named inputs.
  Expanded states checked at 390/1440px without document overflow. Switching
  temp_unsched/error/none retained three/two/two numeric controls respectively.
  Independent save actions were untouched and not clicked; zero write requests.
  Fifty-three settings tests and production build passed.

- Gateway Beta and OpenAI Fast/Flex policy settings now use open sections and
  divided rule lists. Empty state is unframed; model inputs can shrink and have
  accessible names; model/rule remove controls use shared icon buttons. Existing
  Beta rules and a new Fast/Flex draft checked at 390/1440px without document
  overflow. Added qa-model-* and removed it successfully in a mobile draft.
  No save action clicked. Fifty-three settings tests and production build passed.

- Access-key populated list and one-time-secret states checked with browser
  fixtures at 390/1440px: long names, descriptions and IPv6 wrapped; secret
  dismissed completely. The one creation POST was fulfilled in-browser with
  an obviously fake key and never sent to the server. List title/status, prefix,
  description and usage metadata now occupy separate rows; final mobile/desktop
  screenshots show no overflow. Twenty tests and production build passed.

- Administrator access keys use open list/draft sections, divided rules and
  side-accent global permission groups instead of nested frames. Permission
  labels wrap, checkboxes retain 44px rows, and date inputs remain bounded.
  Create draft checked at 390/768/1440px with no document overflow. Full-access
  confirmation opened and Escape canceled it; zero mutations. Twenty component
  and localization tests plus production build passed. Populated key list and
  one-time-secret visuals still need fixture-based visual checks.

- Registration/session settings use an open section, wrapping email-domain
  tags with named 44px delete controls and a single input boundary. Passkey
  status uses a colored side rule; session switches retain spacing and audit
  retention input cannot shrink. Draft domain add/remove verified at
  390/768/1440px with no document overflow and zero writes. Mobile screenshot
  reviewed for unconfigured Passkey and audit retention. Fifty-three settings
  tests and build passed. Admin access-key card above remains to be restyled.

- Linux DO settings now use an open section, desktop credential columns and a
  full-width callback row with a nonshrinking copy control. All three inputs have
  accessible names. Unsaved expanded/disabled states checked at 390/768/1440px,
  no document overflow, fields hidden correctly after disabling, zero settings
  writes. Fifty-three settings tests and production build passed. Registration,
  Passkey status and session-security rows remain for the next settings pass.

- Captcha settings use an open section and wrapping, underline-selected provider
  and region choices with aria-pressed. Credential inputs have accessible names;
  Turnstile fields use two desktop columns. Turnstile/Tencent/Aliyun drafts checked
  at 390/1440px without document overflow and with selected state true. No save
  action was clicked. Three existing tests now locate the section by test ID
  instead of its removed .card class; behavior assertions remain. All 53 settings
  tests and final production build passed.

- Panel rate-limit settings use an open section and neutral side-accent note,
  with three threshold columns on wide screens and stacked mobile controls.
  Inputs have accessible names and switches retain text spacing. Draft 240 RPM
  retained across 390/768/1440px, all three inputs visible with no document
  overflow; zero write requests. Existing independent save action remains.
  Fifty-three settings tests and production build passed.

- API Key forwarded-IP settings use an open section and single-line input
  boundary; long header tags wrap and deletion targets measure 44x44px.
  Browser drafts checked at 390/768/1440px with no document overflow; adding
  and removing the long header worked without settings writes. Updated the
  existing behavior test to locate the section by test ID instead of .card,
  preserving its load/edit/validation/save assertions. All 53 tests and build
  passed.

- Full frontend regression after the authentication/settings layout passes:
  495 test files, 3987 tests passed in 50.96s. Log:
  /tmp/rose-full-regression-auth-nov27.log. This covers existing automated
  behavior assertions, not comprehensive visual acceptance of all routes.

- OIDC settings use an open container and light section dividers for endpoint,
  scope, token validation and user mapping fields. Validation switches no longer
  have enclosing cards; all 18 inputs/selects expose accessible names. Browser
  drafts at 390/768/1440px had no document overflow and retained the selected
  client_secret_basic method. Zero settings writes. Fifty-three settings tests
  and production build passed. Broader regression results are tracked below.

- DingTalk settings now use open credential columns, full-width policy sections
  and responsive identity-sync label/input rows. Nine text/password fields have
  accessible names; policy radio labels have 44px targets. Unsaved internal-only
  drafts with name/email/department sync checked at 390/768/1440px without
  document overflow. Switching to unrestricted hid the sync fields. No settings
  writes. Fifty-three settings tests and production build passed.

- WeChat login settings use open divided PC/Official Account/Mobile sections,
  an inset identity warning and accessible names for six credential fields.
  Existing Official Account/Mobile mutual exclusion remains unchanged. Initial
  QA incorrectly tried all three and timed out; corrected PC+Official Account
  and PC+Mobile drafts passed at 390/1440px without document overflow, each with
  two visible password fields. Zero settings writes. Fifty-three tests and
  production build passed.

- Email OAuth configuration now uses open GitHub/Google columns with mobile
  stacking, side-accent setup guidance, and eight associated input labels.
  Expanded drafts checked at 390/768/1440px with matching document widths and
  zero settings writes. Fifty-three tests and production build passed before
  final copy-button shrink prevention. Element screenshots contain sticky
  header overlays, so they are not clean whole-panel visual evidence.
  Investigated earlier blocked POST: it was email-template-preview on load,
  not a settings save. Source toggles did not issue save requests.

- Both settings platform-quota matrices now stack platform rows on phones,
  showing daily/weekly/monthly inputs together with translated labels and
  per-platform accessible names. Desktop keeps the comparison table. At 390px
  global/source table client and scroll widths matched (358/358, 340/340);
  768/1440px also matched. Monthly draft value 123.45 survived viewport changes.
  Fifty-three settings tests and build passed before the final label flex-grow
  alignment polish. Settings writes were blocked; the screenshot includes the
  resulting network toast. No live quota values were saved.

- Settings user defaults and authentication-source defaults now use open
  sections, divided source rows, inset enabled-source forms and unframed
  subscription empty states. Subscription forms have flexible desktop columns
  and wrapping add controls. Fifty-three tests and build passed. Browser drafts
  enabled email/GitHub panels at 390/768/1440px without document overflow.
  Non-GET settings requests were blocked (one intercepted); no settings writes
  were allowed. Screenshots expose remaining horizontally scrolling quota
  matrices on mobile; those need a separate responsive layout pass. Full-page
  screenshots also include the sticky toolbar at its current scrolled position.

- MCP connection management now uses open desktop columns and stacked mobile
  sections, inline endpoint copy, unframed empty state and wrapping client IDs.
  Its authorization page uses the canvas palette, an open metadata grid and a
  side-accent trust warning instead of nested cards. Browser GET fixtures checked
  both routes at 390/768/1440px with long names/IDs and no document overflow.
  Revoke confirmation opened and Escape closed at every size; consent scope and
  permission drafts retained the admin-write warning. No mutation requests were
  made. Thirty-two component/router tests and production build passed.

- Cross-route mobile sweep visited 20 requested paths: 17 stayed on their
  requested routes with document width 390px; purchase/orders/admin order plans
  redirected and are not counted as coverage. Lottery administration now uses
  single dividers, selected-pool side markers, and hides the empty detail column
  without pools. Records use vertical mobile entries and a desktop table with
  wrapping details. Long-prize fixtures checked at 390/768/1440px, new pool draft
  opened, and ledger entries verified at 390/1440px. Eleven tests passed; no
  configuration or account data was saved.

- Risk record detail metadata now uses side dividers with complete wrapping
  email/category/keyword values. Body text follows surface tokens and wraps
  unbroken strings inside its bounded scroll area. Threshold entries and keyword
  strategy choices use open dividers; choices expose aria-pressed and the keyword
  textarea has an associated label. Long-text fixtures checked at 390/1440px
  (body client/scroll widths 340/340 and 846/846). Keyword mode switching preserved
  textarea enabled/enabled/disabled states and Escape closed the settings dialog.
  Eleven tests and production build passed. No configuration was saved.

- Risk settings scope uses soft selected rows and side markers instead of
  outlined cards; group names wrap and group/model choices expose aria-pressed.
  Notification switches use open dividers. Browser-only enabled-feature checks
  covered scope, notifications and runtime at 390/1440px, including unsaved group
  selection. Screenshots confirm nonshrinking mobile navigation labels after
  the prior fix. Eleven tests passed. No settings were saved or hashes removed.

- Risk control runtime panels, record filters and basic/runtime switches use
  open sections and dividers; pre-block metrics use side rules. Removed two
  obsolete test assertions requiring card classes, retaining metric/content
  checks. Eleven tests and build passed. Initial browser checks redirected to
  settings and were discarded. Corrected fixtures override both injected public
  config and public-settings responses in-browser: observe/pre-block routes at
  390/1440px and runtime settings dialog at 390px showed no horizontal overflow.
  No server settings, moderation tests or unblock operations were submitted.

- Priority scheduling configuration, filters, candidates and sticky sessions
  use open dividers rather than local hard-coded card styling. Preset weights
  use plain numeric rows; thresholds have responsive section separation.
  Existing-data checks at 390/1440px covered closed/open configuration,
  candidate rows and unsaved custom strategy selection without document
  overflow. Shared compact NewFeatureBadge now separates its 8px dot from the
  button hit area: touch-browser measurements confirmed 44x44px buttons and
  8x8px dots, with dismissal working. Thirty-five scheduling tests and final
  production build passed. No configuration, recompute or sticky-clear action
  was submitted. Router audit found 90 unique imported Vue views, all already
  listed in this ledger; listing alone does not prove state/theme coverage.

- Audit log filters now use an open divider instead of a padded card. Detail
  actions use the shared ghost button, and four text inputs have associated
  labels. IPv6 fixture records checked at 390/1440px with no document overflow;
  the wide table retains its own scrolling and the detail dialog opened.
  Production build passed. No logs were cleared. Route inspection also confirms
  legacy AIOpsView/ControlledExperimentsView are not imported by router/index.ts;
  their missing legacy component imports are not live-route coverage evidence.

- Check-in administration now uses open configuration/record sections,
  divided compact metrics and soft reward-type selection. Unrecharged-user
  policy no longer has an amber outer card. Below desktop, records show
  participant, date, reward mode, random value and before/change/after balances
  in divided entries instead of a wide table. Positive/negative fixture records
  and long emails checked at 390/768/1440px with no document overflow. Five
  regression tests and production build passed. No configuration was saved.

- Plugin management uses open divided entries instead of nested bordered
  cards; notices use a left accent and the empty state has no dashed frame.
  Long keys, version constraints and runtime errors wrap; rollout sliders
  have plugin-specific accessible names. Disabled/error plugin fixtures at
  390/768/1440px had no document overflow. Six regression tests and production
  build passed; subsequent header polish removes the repeated shell title
  and reserves flexible space beside the configuration action. No plugin was
  uploaded, tested, enabled, disabled or removed.

- QQ activity records now use underlined mode navigation, soft selected
  activity tabs, open panels and divided mobile entries. Long prize labels
  wrap in both presentations. Fixture checks covered check-in/lottery/invite
  at 390/1440px, with no document overflow; clean screenshots were retaken
  after dismissing delayed onboarding. Dark invite view and Home keyboard
  selection were checked. Thirteen records tests and production build passed.
  No reward or account operations were performed.

- Full frontend regression after the settings/QQ passes: 495 test files and
  3,987 tests passed (`/tmp/rose-full-regression-nov27.log`). This confirms test
  coverage only, not remaining route/state visual completion.

- QQ account bindings and transfer history now use open sections and divided
  records; category links use underlined navigation with aria-current. Mobile
  and desktop unbind actions share the ghost button style, and the confirmation
  summary uses a left divider. Transfer amount/time/account hierarchy is explicit.
  Fixture browser checks with long emails and QQ identifiers at 390/768/1440px
  showed no document overflow. Seven regression tests and production build
  passed. No binding was removed and no transfer was submitted.

- QQ overview metrics now use compact two/four-column divided rows instead of
  eight cards. Setup, dependency status and diagnosis use open sections;
  member selection occupies its own row and diagnostic jobs use dividers.
  Setup wizard steps use progress lines with aria-current, and the first three
  step panels no longer have card shells. Current overview and first setup step
  checked at 390/1440px with no document overflow; 14 overview/setup regression
  tests passed. Browser checks did not save credentials or run diagnostics.

- Settings horizontal tabs now reveal the selected category after initial
  render and selection changes. Keyboard focus uses preventScroll so it does
  not move the document. At 390px, direct email entry and End/Home navigation
  kept the selected tab fully visible with document scrollY remaining zero.
  Settings regression tests passed 53 tests. No settings were saved.

- Settings save control moved from the bottom floating dock into the settings
  tab toolbar to stop obscuring mobile switches. Removed global overrides that
  made the toolbar static and wrapped tabs into several rows; tabs now scroll
  horizontally beside a persistent save action. Scrolled browser checks at
  390/1440px confirmed a 56px toolbar at top offsets 153/65px, widths 366/1128px
  without overflow, and unobscured risk controls. Settings tests passed 53 tests;
  final production build passed after global CSS correction. No save was clicked.

- Feature settings plugin/risk/affiliate parent sections now use open headings,
  shared spacing and section dividers instead of cards. Risk switches have
  explicit text gaps. Current-state browser checks at 390/1440px measured
  358/358px and 1120/1120px for all three sections; settings regression passed
  53 tests and production build passed. No settings were toggled or saved.
  These checks cover current visibility, not every optional affiliate state.

- Shared OpenAI-policy/risk allowlist user selector now uses soft selected tags,
  shrinkable long labels, 44px remove/search/result targets and a lighter popup.
  The search input has an explicit accessible name. Browser-intercepted long-email
  fixture selected and removed successfully without saving settings; at 390/1440px
  widths equaled scroll widths (310/1072px), and remove targets measured 44px.
  Settings and selector tests passed 53 + 3 tests; production build passed.

- Email-editor placeholder controls now use shared ghost styling and 44px targets;
  the preview removes redundant wrappers while retaining one iframe boundary and
  unchanged sandbox restrictions. At 390/1440px content widths equal scroll widths
  (358/1120px); all five current placeholder targets measured 44px. A first dark
  screenshot captured an empty frame before preview content settled; a follow-up
  waited for srcdoc (5176 characters), verified 131 body-text characters and
  inspected the loaded 356px-wide frame. Settings regression passed 53 tests and
  build passed. No template saves, restores or email sends occurred.

- Expanded activity-rule comparison now has open before/after columns, wrapping
  values and a 44px disclosure target. Email-template editor header/event metadata
  no longer use outer card framing or badge shadows. Browser checks measured
  activity comparison 358/358px and 1024/1024px at 390/1440px; email editor content
  measured 358/358px and 1120/1120px. Related settings/activity regression passed
  113 tests and production build passed. Existing email template content was
  read only; no saves, restores, sends or activity-template application occurred.

- Reward records retain desktop columns and become labeled stacked entries below
  768px, with wrapping content and shared row actions. Platform balance displays
  `$` while retaining eight-decimal precision. Populated browser fixtures covered
  a pending physical prize with long instructions/email and a fulfilled tiny
  balance reward. Table widths equaled scroll widths at 390/768/1440px
  (358/720/1024px). Fulfillment confirmation opened and cancelled successfully;
  no update was submitted. Eight reward tests and production build passed.

- Activity-template budget/summary and reward-management parent sections now
  use open layouts. Template selection uses a soft action background, left
  accent and aria-pressed; reward confirmation retains a warning accent without
  a full frame. Browser checks at 390/1440px measured 358/358px and 1024/1024px
  for templates and the current empty reward list. Switching templates updated
  pressed states to false/true without applying anything. Related regression
  passed 2 files / 68 tests and build passed. Populated reward-table responsive
  layout and expanded full-rule comparison remain unverified in this pass.

- QQ activity preview, diagnostics and chat preview now use open sections and
  divided result entries. Diagnostic actions use shared controls; milestone,
  task and model-result content wraps long text. Related regression passed
  17 files / 175 tests and build passed. At 390/1440px, activity/chat preview
  fixtures measured 358/358px and 1024/1024px; actual diagnostic list measured
  358/358px and 1120/1120px. A chat-preview POST was intercepted once with a
  long-response/source fixture; no request reached a model. No probes ran and
  no activity rewards or configuration were changed.

- QQ connection/group parent panels and group-policy rows now use open sections.
  Configuration tabs use underlines instead of framed gray tabs, and scoped-save
  help/webhook information use light dividers. Group discovery entries are divided
  rows; inheritance disclosures retain behavior with 44px targets. Fixtures with
  two groups, a long group label and an expanded custom quota policy were checked
  at 390/1440px: both connection/group panels measured 358/358px and 1024/1024px.
  ArrowRight from the first group tab selected group-admins correctly. Related
  regression passed 16 files / 148 tests and production build passed. No settings
  were saved or discovered groups removed.

- QQ parent notification, command, chat, image and quota panels now use open
  sections. Quiet hours, health alerts and custom commands use separators;
  notification records wrap errors. The sticky save area uses a single top
  divider without a framed floating card or heavy shadow. Related regression
  passed 16 files / 148 tests and build passed. Browser checks of all five
  current panels at 390/1440px measured 358/358px and 1024/1024px, recovering
  the former 48px mobile padding loss. No configurations were saved, notifications
  sent or AI requests made. Populated custom commands and enabled notification
  states still require dedicated visual checks.

- QQ task/moderation records now use divided entries with open metadata sections;
  filter grids align controls at the top and separate from results with one line.
  Configuration history uses 44px disclosure rows and wrapping before/after
  values. Browser-only fixtures covered a failed task with site-query details,
  failed moderation, long identifiers/errors and expanded config history at
  390/1440px. All three sections measured 358/358px and 1120/1120px client/scroll
  widths. Related regression passed 16 files / 118 tests; build passed.
  No actual bot actions or configuration changes were made.
  Screenshot review then exposed tall member hints stretching the filter grid.
  Member selection was moved below ordinary filters into a full-width row and
  search buttons made content-width. Follow-up browser screenshots confirmed
  ordinary filters no longer stretch beside member hints; 390/1440px widths
  remained 358/358px and 1120/1120px. Follow-up production build passed.

- QQ announcement editor and command inventory now use open sections/divided
  entries instead of nested frames; command replies wrap beside a light divider.
  Announcement/command tests passed 8 tests. Browser checks at 390/1440px covered
  the disabled announcement state and a long custom reply fixture without
  overflow (310/310px mobile; 976/976px announcement and 476/476px command desktop).
  No announcements were sent. Parent notification/command panels still have
  card framing and remain part of the next layout pass.

- Shared QQ group/member pickers now use divided group rows with soft selected
  backgrounds and open member details. Group rows and identity disclosures have
  44px minimum targets; refresh, clear and pagination use shared ghost controls.
  Browser fixtures with matching AppID covered eight groups, one selected group,
  a resolved long-named member, long message preview and pagination at 390/1440px.
  Member widths were 358/358px and 506/506px; group widths were 358/358px and
  1024/1024px. Related regression passed 16 files / 148 tests and build passed.
  Fixtures stayed in intercepted browser responses; no identities were saved.

- Autonomous chat settings now share the open-section layout; advanced,
  statistics and record disclosures have 44px minimum summary targets. Group
  metrics and execution records use separators and wrap long errors. Browser-only
  config/runtime fixtures covered long administrator nicknames, exemptions,
  moderation errors, six funnel metrics and a failed autonomous job at 390/1440px.
  All three sections measured 358/358px or 1024/1024px client/scroll widths.
  Administrator member lookup displayed its retained/stale identity warning
  because the fixture AppID differs from the backend; no identity mutation was
  performed. This supplements the previously empty group-management checks.
  Related regression passed 16 files / 148 tests; production build passed.
  No configuration was saved and no bot operation was dispatched.

- QQ group-admin, moderation and knowledge editors now use open sections,
  divided rows and shared add/delete controls. Long administrator legends and
  moderation record text can wrap. Browser checks at 390/1440px measured
  358/358px and 1024/1024px client/scroll widths for each section. Reviewed the
  unconfigured administrator state, actual moderation form and an unsaved
  knowledge-entry draft. Populated administrator/exemption rows and moderation
  records still need visual fixtures; the local AppID was not configured.
  Related tests passed 16 files / 148 tests and production build passed.
  No configuration saves or moderation actions were performed.

- QQ ranking, invite and transfer configuration forms now use open sections,
  divided prize entries and shared actions instead of nested cards. Inspected
  ranking prize drafts plus actual invite/transfer settings at 390/1440px.
  Stable mobile widths were 358/358px and desktop widths 1024/1024px; the
  transfer route correctly redirects to bindings?tab=transfer. Initial
  resize-transition measurements were discarded and rechecked after settling.
  No configuration saves or transfers were performed. Related QQ regression
  passed 16 files / 165 tests and production build passed. This pass does not
  verify payout execution or every reward-type visual variant.

- QQ check-in configuration now uses open sections for probability, eligibility,
  milestones and streak rewards. Growth task and periodic-task forms use divided
  rows, shared delete controls, soft preset entries and open reward fields.
  Inspected unsaved milestone/task drafts at 390/1440px and a dark periodic-task
  draft; both growth forms measured 358/358px and 1024/1024px client/scroll widths.
  No settings were saved and no rewards issued. QQ activity/component regression
  passed 16 files / 165 tests; production build passed after all these edits.
  Coupon and physical-prize variants are not visually verified by this pass.

- QQ lottery configuration now has open rule/guarantee/lookup sections and
  divided prize entries. Reward rows shared by activity editors use a left
  divider instead of nested gray cards; empty rewards no longer have dashed
  frames. Add/delete actions use shared controls. Actual two-prize state was
  inspected at 390/1440px with equal client/scroll widths (358/1024px).
  Activity tests passed 60 tests and build passed before the final shared
  reward-row cleanup; the wider QQ component regression was then run.
  No probabilities, guarantees or rewards were saved or issued. Enabled
  guarantee and mixed-coupon visual states still need explicit browser checks.

- Populated subscription purchase was verified with three browser-only plans,
  long titles/features, CNY labels and eight-digit prices/quotas. Prices now
  occupy their own row below the bounded two-line title; quota cells and
  feature text wrap. At 390/1440px all three cards had equal client/scroll
  widths (358/360px). Payment enabled only in the browser HTML response; no
  checkout/order was submitted. Plan-card tests preserve currency, validity
  and title checks with updated layout assertions. Build passed before the
  final restoration of the existing two-line title constraint. Dark checkout
  and actual payment widgets remain outside this verification.

- Full frontend regression after recent user/account/menu refinements passed
  495 files / 3987 tests. Build passed. Usage cleanup was then visually refined:
  open task rows and warning accent, flat embedded filters with two mobile /
  three desktop columns. A browser-only failed-task fixture was inspected at
  390/1440px; final mobile filters measured 342px wide with no overflow and
  398px high, leaving warning/task content visible. Cleanup tests passed 3
  tests after the final grid change; build preceded that CSS-only adjustment.
  No cleanup or cancellation request was submitted. These checks do not close
  the remaining populated-commerce, dark-state and overlay coverage gaps.

- Key group selection now has 44px targets, measured viewport clamping,
  initial option focus, arrow/Home/End navigation, Escape focus return and
  Tab dismissal. Browser checks at 390/1440px confirmed the complete picker
  stays onscreen and Escape preserves the parent dialog. A new regression
  test covers clamping/focus; combined user/key suites: 16 passed. Build
  passed before the subsequent user-menu scroll correction. No group changed.
  The user list reproduced the same delayed-scroll race previously fixed
  for accounts; its handler now compares trigger positions and ignores menu
  internal scroll, and the menu has a viewport-bounded scrolling area.

- User API-key and balance-history dialogs now use open identity headers and
  divided records instead of individual framed cards. Long identities/names
  wrap; balance filters occupy a full mobile row; deposit/withdraw actions use
  shared ghost buttons. Browser-only long-name and large-value fixtures were
  inspected at 390/1440px with no visible horizontal clipping. Existing user
  component suites: 66 tests passed; build passed. No balances or key groups
  changed. The compact key group trigger and dropdown still need interaction
  sizing/position verification; this pass did not validate changing a group.

- Account connection testing uses a compact open identity header, shorter
  borderless terminal, wrapping output, and an always-visible named copy
  action instead of a hover-only icon. Footer actions use shared button styles
  independent of success/error color; result semantics remain in the log.
  Browser-intercepted SSE success with long content fit 390/1440px (342/480px
  content, no overflow), copy remained visible, and Escape closed the dialog.
  One request was intercepted, with no real upstream test. Existing account
  and batch test suites: 5 tests passed; build passed before footer class
  cleanup. Grok media branches and pending/error visuals remain unverified in
  this browser pass.

- Follow-up on the mobile account-menu issue: reproduced a delayed document
  scroll closing the newly opened menu. AccountsView now compares the live
  trigger position before closing, while still ignoring internal menu scroll.
  Browser verification at 390px opened the menu and scheduled-test panel three
  consecutive times, including the initial auto-scroll; real page scrolling
  still closed it. Regression tests cover delayed scroll, horizontal trigger
  movement and internal scrolling. Menu targets are at least 44px and icons
  use the shared rose palette. Targeted tests: 34 passed; build passed. This
  resolves the mobile-entry limitation recorded in the preceding pass.

- Scheduled test plans/results now use divided rows and open add/edit forms;
  quality-probe fields no longer add another enclosing card. Shared action
  buttons replace custom sizes. Model and result disclosures are native
  buttons with expanded state, separate from enable/edit/delete controls.
  Browser GET fixtures verified long model names, expanded failure text and
  the unsaved quality form at 390/1440px (310/864px, no horizontal overflow).
  Escape closed the dialog. Existing suites: 14 tests passed; build passed
  before the final arrow relocation beside the model disclosure. No plan was
  saved, enabled, deleted or executed. The mobile account menu detached during
  one navigation attempt; desktop opening then viewport switching verified
  dialog content only. Mobile menu stability remains to be investigated.

- Account/proxy JSON import dialogs now use open result sections, left-accent
  warnings, and wrapping file/error text. Account drag-and-drop retains its
  functional dashed target; proxy selection uses a simple divided file row.
  Both dialogs were exercised at 390/1440px with browser-intercepted failure
  POST responses and inspected in desktop dark mode; Escape closed each.
  Account form widths were 342/480px with equal scroll widths; screenshots
  confirmed long error wrapping for both dialogs. No import reached the server.
  Existing import integration suites: 15 tests passed; build passed before
  the final removal of a duplicate divider. Success/pending visual states
  remain covered by behavior tests rather than this browser pass.

- Support contacts and recharge bonus tiers now use open sections and divided
  entries instead of nested framed cards. Contact actions use shared ghost
  controls; bonus mode uses underlined, named toggle controls and named inputs.
  Browser checks at 390/1440px covered an unsaved contact, preview dialog,
  unsaved tier addition, discount mode, and duplicate-amount validation.
  Contact content widths were 310/1072px; tier widths 358/1120px, with no
  horizontal overflow. Payment visibility was enabled only in an intercepted
  settings GET response (including its timezone query), not saved remotely.
  Relevant existing suites: 18 tests passed; build passed. Dark populated
  states for these two editors are not yet visually verified.

- User bonus writeoff configuration now uses an open section with responsive
  date/limit fields and shared pagination controls. Audit records retain the
  desktop table and become labeled rows on phones. Browser-only long-request
  and large-amount fixtures fit at 390/1440px (342/848px content, no overflow).
  Existing user editor and attribute suites: 73 tests passed; build passed.
  No writeoff settings, balances, or user records were saved. This verifies
  the nested writeoff section, not every user-editor state.

- User group authorization now uses a compact identity header and divided
  group rows instead of thick colored cards. Mobile rate controls sit below
  group descriptions; checkbox/rate controls have explicit names and the
  exclusive checkbox has visible keyboard focus. The real two-public-group
  state was inspected at 390/1440px without dialog overflow; Escape closed it.
  Existing group-access tests: 4 passed; build passed. No permissions or rates
  were saved. An exclusive-group populated browser fixture remains unverified.

- User platform quotas now keep the desktop comparison table but use labeled
  platform sections on phones. All period inputs have platform-specific
  accessible names; reset controls use shared icon-button sizing. The actual
  user-action menu opened the modal at 390/1440px; all 39 inputs remained
  present, and the table/form had equal client and scroll widths (342/848px).
  Existing quota tests: 27 passed; build passed. No limits were saved or usage
  windows reset. The user's default visible columns omit the quota cell, so
  browser access was verified through the More Actions menu.

- Populated affiliate overview was inspected at 390px with a long email and
  large quotas, closing the overview check left in the previous entry. User
  invitation sections now use open separators and compact copy rows. At
  390/1440px, browser-only long-code/large-quota fixtures caused no document
  overflow. A mobile split-decimal issue was found and fixed by giving money
  metrics a full row; both eight-digit currency values then occupied one
  measured 32px line. Affiliate tests: 15 passed. The old copy-button CSS
  snapshot test now checks complete rendered values and exact clipboard calls.
  Build passed before the final mobile metric CSS adjustment. No quota was
  transferred and no invitation relationship was modified.

- Affiliate overview uses open identity details and two-column statistics.
  Withdrawal selection/balance areas use separators, wrapping email/amounts
  and a shared clear-user control; transaction warnings remain visible.
  Browser-only user/overview fixtures verified the withdrawal dialog at
  390/1440px and Escape closure. A corrected query-aware fixture additionally
  displayed $12345678.123456 at 390px. No withdrawal was submitted. Affiliate
  tests: 14 passed; build passed. Overview layout itself still needs a populated
  browser check, separate from the withdrawal dialog.

- Profit analytics now separates filters, summary and result sections with
  rules rather than uniform cards. Mobile filters/metrics use two columns,
  with full-width date inputs. The long attribution/formula explanation was
  moved after results into the existing disclosure pattern so data comes
  first. Existing profit/provider tests: 43 passed after the final move; build
  passed before that markup-only move. Actual profit, upstream-channel,
  priority-scheduling and channel-pricing routes were visited at 390/1440px:
  no document overflow or uncaught page errors. Profit screenshots used the
  existing mostly empty dataset; populated monetary extremes remain a separate
  check. No provider-refresh button, configuration save or binding was invoked.

- Active upstream channel management now uses open query/list/editor areas,
  consistent table spacing and lightweight row/pagination controls. Its
  standalone expanded view no longer repeats the shell heading. An unsaved
  new-channel form was inspected at 390/1440px without document overflow;
  the wide table retains internal scrolling. Four existing manager tests
  passed; build passed before the final heading/toolbar-only adjustment.
  No channel or binding was saved. AccountOpsView was also inspected but has
  no current route and imports absent components; it was left untouched and
  is not counted as a working, browser-verified surface.

- Alert rules use unframed divided lists and shared lightweight row actions.
  Editor checkboxes now have enclosing clickable labels and separated rows
  instead of filled cards. The actual unsaved create dialog was inspected at
  390/1440px without horizontal overflow. Escape closed only the editor and
  retained the parent rules dialog. Existing duration validation tests: 3
  passed; frontend build passed. No rules were created, updated or deleted.

- System logs now use open configuration/query sections and an unframed table.
  Mobile fields use two columns; date/time inputs remain full width. All
  filters remain directly visible. At 390/768/1440px the actual section had no
  horizontal overflow; its log table retains internal horizontal scrolling.
  Alert list/detail frames were reduced to separators and open metadata, with
  wrapping silence controls and shared text actions. The existing alert detail
  was inspected at 390/1440px without overflow; Escape closed it. Related ops
  tests: 48 passed; build passed. No logs were cleared, alerts changed or runtime
  settings saved. These checks supersede the tall log-filter follow-up below.

- Ops settings uses open divided sections instead of filled nested cards.
  Alert/report recipient chips use rose tokens, wrap long emails and have
  named removal controls. The actual settings dialog was inspected at
  390/1440px with browser-only long-recipient fixtures and no horizontal
  overflow. No notification settings were saved and no email was sent.
  Ops component tests: 48 passed; frontend build passed. The standalone
  OpsRuntimeSettingsCard also has flat threshold/silence sections, but no
  current Vue caller was found, so that component has source/build coverage
  only. The active mobile ops page still has a tall system-log filter area;
  that layout needs a subsequent pass.

- Help document management uses divided article rows, lightweight inline
  actions and actual version numbers. The editor keeps preview/save in the
  shared dialog footer, reachable while the form scrolls. Browser-only long
  article fixtures were inspected at 390/1440px with no document overflow and
  visible footer controls. No draft was saved, published, rolled back or deleted.
  Help and inventory checks: 46 tests passed after the inventory repair below;
  frontend build passed. This does not replace a dedicated admin editor test
  for its save/publish API flows.

- Payment dashboard summaries now use open metric rows on narrow screens,
  keeping large amounts readable; date selectors use underlines and payment
  distribution/ranking use divided rows. The daily chart has fewer axis ticks
  and no permanent point markers. A fresh 390px browser render confirmed real
  painted chart pixels; an earlier blank capture could not be reproduced.
  Order audit entries use a side rule instead of nested cards. Payment plan
  row actions are inline, long names wrap, and the editor uses responsive open
  sections. Browser-only plan fixtures at 390/1440px had no dialog horizontal
  overflow; the desktop dark editor was also inspected. No plan or payment was
  changed. Related payment tests: 13 passed; frontend build passed.

- The latest full frontend run passed 3984 tests and failed one inventory
  assertion: shared overlay owners increased from 84 to 87 after the profile
  migrations. The inventory now includes
  `frontend/src/components/user/profile/ProfilePasskeyCard.vue`,
  `frontend/src/components/user/profile/TotpDisableDialog.vue`, and
  `frontend/src/components/user/profile/TotpSetupModal.vue`.
  Their browser/test verification is documented in the profile entry below.
  The repaired inventory check passed in the subsequent focused run; the
  entire suite was not rerun after that documentation/count-only repair.

- Registration protection uses flat tabs and an open configuration form;
  its records toolbar and pagination wrap, and wide detail dialogs use a
  responsive definition grid with long-value wrapping. IP-ban policy strips
  and actions use shared surfaces/buttons. Audit detail now uses open summary
  fields instead of nested hero/path/identity cards. Browser-only fixtures with
  full IPv6 addresses, long User-Agent and hash/request IDs were inspected at
  390px and 1440px on the actual three routes without modal horizontal overflow.
  Registration tests: 5 passed; frontend build passed. No settings, bans or
  audit records were mutated. The IP-ban and audit views have no dedicated view
  tests; their layout verification here is browser-based.

- Announcement targeting now uses divided OR groups and lightly marked AND
  rows with responsive fields, replacing three nested card frames. Unsaved
  mixed balance/subscription conditions were inspected at 390px and 1440px
  without horizontal overflow; Escape closed the editor. No announcement was
  published. Related announcement tests: 10 passed. The active admin tickets
  workspace was checked with browser-only long-message fixtures, exposing a
  stale header lookup after shell restructuring. Height measurement now finds
  the shared header and handles resize; at 390/768/1440px the reply button stays
  inside the viewport and messages scroll. No ticket was sent or changed.
  Build passed; the added layout test covers measurement, resize and cleanup.

- Proxy/Mihomo configuration now uses open source/editor sections and divided
  listener rows. Source selection uses a soft fill and side accent with
  aria-pressed; source actions no longer overlap the name. At 390px and 1440px,
  empty and unsaved long-name static-source states had no modal overflow.
  No source configuration was saved, fetched or synchronized. Proxy tests:
  21 passed; build passed. Shared filter-grid action groups now span a complete
  row instead of being constrained to 200px. Browser checks reached the actual
  announcements, promo codes, subscriptions, groups, IP bans, audit logs,
  redeem and usage routes at both widths without document overflow. Only the
  direct filter-grid action groups inherit that change; populated table and
  feature-specific states still need separate review.

- Group create/edit Messages mappings use open sections and divided mapping
  rows instead of nested framed cards; add/remove controls use shared buttons.
  A 390px check exposed overflow from the copy-account tooltip, now constrained
  to available width. Shared pricing entries have keyboard-operable disclosure,
  named delete controls, wrapping model tags and responsive field columns.
  At 390px and 1440px, populated unsaved mapping/pricing forms had no horizontal
  overflow; Enter/Space toggled the pricing disclosure. No group was saved.
  Settings endpoint/menu additions now use shared secondary buttons.
  Related settings/channel tests passed 91 tests; subsequent group/pricing
  tests passed 44 tests and build passed. These checks do not cover every
  pricing mode or every saved-group configuration.

- Profile summary/avatar sections now use compact circular avatars and open
  sections; identity bindings use divided rows instead of individually framed
  cards. Key client choices use soft surfaces with keyboard focus outlines.
  Passkey deletion and TOTP setup/disable use BaseDialog, with pending-action
  close guards. Profile/key/passkey tests passed 115 tests before the TOTP
  changes; the updated profile suite passed 80 tests and build passed afterward.
  At 390px, profile and the TOTP setup dialog had no horizontal overflow;
  Escape closed the dialog and returned focus to its trigger. TOTP availability
  and verification method were intercepted only in the browser; no credentials
  or security settings were changed. Existing TOTP tests now stub Teleport to
  retain their input/error/timer assertions inside the component wrapper.

- Checkout renewal plan selection now uses BaseDialog. Stripe amount and status
  areas use flat surfaces; its WeChat QR remains on white with the official
  marker and is constrained to available width. Checkout/Stripe tests: 42
  passed. At 390px the actual missing-parameter Stripe state was inspected with
  no horizontal overflow. No order was created and no payment was initiated;
  live third-party payment widgets remain outside this read-only visual check.

- MASTER.md now records the approved rose/flat application direction rather
  than the obsolete pixel-card specification. Payment result status icons and
  receipt details no longer use thick frames or offset shadows. A 390px browser
  check with an intercepted paid order and a long order number confirmed
  readable wrapping and no document overflow. Payment result tests: 15 passed;
  build passed. No payment was made or changed.

- Full frontend regression after the accumulated shell/dialog changes passed
  495 files / 3984 tests. Subsequently, supplier add/edit and delete confirmation
  switched from hand-written overlays to BaseDialog, with responsive filters
  and wrapping pagination. Build passed. At 390px, the add form was inspected,
  document overflow was absent, and Escape restored trigger focus. Provider
  list data was intercepted as empty; no credentials, refresh, save or delete
  operation ran. A follow-up read-only fixture now covers populated provider
  rows at 390/1440px without document overflow; delete-confirmation visual
  verification remains.

- Embedded image studio model settings now use open sections instead of an
  outer card. Equal-height section headings align the desktop selectors; mobile
  sections stack with one separator. Browser-only bootstrap data verified the
  actual React application at 1200px (equal selector top coordinates) and 390px
  without document overflow. No generation request was made. Image studio
  build passed and its full suite passed 39 files / 599 tests. This verifies the
  settings and empty gallery, not populated image editing or generation flows.

- User subscription headers now wrap long group names independently of the
  status/renewal row; renewal uses shared buttons. Order filtering and invoice
  actions share one wrapping toolbar. A browser-only subscription with a long
  name and quota usage was confirmed visible at 1440/768/390px without document
  overflow and inspected in dark mode. Related order/invoice/quota tests: 17
  passed; build passed.
- Mobile user and admin routes now share an off-canvas sidebar, replacing the
  expanded user navigation below the content. Both route types were verified
  in Chrome at 390px: closed sidebar is hidden/inert, opening isolates the
  workspace, Escape closes and restores trigger focus, and no document overflow
  occurs. Layout tests: 78 passed. A visible close icon supplements the backdrop
  and keyboard dismissal; desktop navigation remains unchanged.

- Settings search tests, affiliate editing/batch rates, and the subscription
  guide now use the shared dialog shell. Subscription guide open/Escape close
  was verified in Chrome. Settings/subscription regression checks: 63 passed.
- Email broadcast rows now use their container width: desktop table, two-column
  intermediate layout, and stacked mobile layout. A browser-only sample task
  verified actual populated rendering without overflow at 1440/1024/390px;
  no email was sent. API regression checks: 4 passed. No dedicated broadcast
  view test exists. Build and type checking passed for this pass.

- Admin and user routes now share the top-level header structure. The admin
  mobile sidebar retains its modal behavior, inert header, and Escape close.
  Checked at 390, 768, 1024, and 1440 pixels.
- Admin overview uses compact metric strips, early quick actions, and a chart
  layout that responds to the chart container width.
- User creation and account platform selection were checked in desktop and
  mobile dialogs. Existing form validation and disabled states are retained.
- Risk control, admin orders, and purchase routes were reached at 1440 and
  390 pixels without document overflow. Disabled public feature flags were
  overridden only in the browser document response; server settings were not
  changed. Purchase showed its disabled recharge state, so populated checkout
  and subscription cards still need visual verification.
- Admin check-in and QQ activity settings were visually checked at 1440 and
  390 pixels after consolidating metrics and flattening navigation. No settings
  were saved. Check-in tests: 5 passed; QQ activity tests: 60 passed; risk control
  tests: 11 passed.
- Backup storage configuration uses two desktop columns and one mobile column.
  Its R2 guide and multipart downloads now use BaseDialog. Redeem generation,
  batch editing, and generated results also use BaseDialog. R2 and generation
  dialogs were checked at 390px in light/dark themes, with no document overflow;
  Escape removes the dialog and returns focus to the trigger. No backup,
  restore, deletion, or code generation was executed in this browser check.
  Backup and batch-edit regression tests passed 12 tests; the frontend build
  passed after all dialog replacements. Populated result/download dialogs
  still require browser verification.
- The preceding full frontend run passed 495 files / 3984 tests. Subsequent
  payment component tests passed 3 files / 17 tests. These are regression
  checks, not proof of browser coverage of every feature.

Remaining verification includes populated commerce states, dark variants of
recent changes, long content and error states, remaining administrative
overlays, and the separate image workspace. Existing inventory below is a
checklist, not a completion declaration.

## Global Default Pricing

- `frontend/src/components/admin/channel/GlobalPricingDialog.vue`: existing BaseDialog and semantic surface/input/button tokens; accessible labels, loading/error states, draft-preserving save errors, exact model validation, and per-million/per-unit conversion tests. Opened from the existing Channels page without adding a route.

## Existing Local Feature Inventory

These entries reconcile the structural inventory with the current checkout;
they do not claim a new browser screenshot review of these existing features.

- `frontend/src/views/user/LotteryView.vue`: semantic theme variables and explicit global dark selectors for the wheel surface.
- `frontend/src/views/user/EmbeddedUSDTView.vue`: delegates its complete surface to the existing PaymentView.
- `frontend/src/views/user/CryptoPaymentView.vue`: payment status and wallet view with dark-aware classes.
- `frontend/src/views/admin/QQCommunityView.vue`: existing group operations management surface with dark-aware classes.
- `frontend/src/views/admin/ChannelOperationsView.vue`: shared AppLayout, input/button tokens, and explicit dark text colors.
- `frontend/src/views/user/QQCommunityTransferView.vue`: shared AppLayout, input/button tokens, and explicit dark text colors.
- `frontend/src/views/admin/LotteryView.vue`: existing prize management view with dark-aware classes.
- `frontend/src/components/account/MatureProviderImport.vue`: existing provider import dialog, delegated to BaseDialog.
- `frontend/src/components/admin/operations/MatureProvidersPanel.vue`: existing provider administration overlay, delegated to shared dialog primitives.

This ledger is the release gate for the second-pass UI refresh. `MASTER.md` is
the visual source of truth; this file records every route-level view and every
view-owned workflow that must inherit it. A file is not considered covered by
appearance alone: its loading, empty, error, success, warning, disabled, long
content, overlay, light, dark, 375px, 768px, 1024px, and 1440px states must all
remain usable.

## Verification matrix

### v0.2.16 support tickets

- `frontend/src/views/user/TicketsView.vue`: theme-aware TicketsPage; creation, replies, closed/read-only state, keyboard and mobile conversation verified in support ticket smoke report.
- `frontend/src/views/admin/TicketsView.vue`: theme-aware administrator queue and reply/status actions.
- `frontend/src/components/tickets/TicketsPage.vue`: shared CSS theme variables; loading, empty, error, long text and plain-text rendering.


### v0.2.8 surfaces

- `frontend/src/views/user/HelpCenterView.vue`: published tutorials using theme variables, selector states and API probes.
- `frontend/src/views/admin/HelpDocumentsView.vue`: draft, preview, publication and rollback workflows using theme variables.

- `frontend/src/views/admin/affiliates/AffiliateOfflineWithdrawDialog.vue`: offline withdrawal dialog, null order values and idempotent submission.
- `frontend/src/views/admin/ops/components/LogRetentionSelect.vue`: delegates to the theme-aware Select and input controls.
- `frontend/src/components/account/OpenAIReferralCell.vue`: referral detail overlay and loading/error states.

| Dimension | Required variants |
| --- | --- |
| Theme | Light, dark, initial system preference, persisted explicit preference |
| Viewport | 375px, 768px, 1024px, 1440px |
| Identity | Guest, user, administrator |
| Product mode | Standard, simple, backend mode, feature disabled |
| Data state | Loading, populated, empty, recoverable error, long values, wide data |
| Interaction | Keyboard, pointer, dialog, dropdown/Teleport, nested flow, reduced motion |

## Wave 1 — public and setup

- `frontend/src/views/HomeView.vue`
- `frontend/src/views/KeyUsageView.vue`
- `frontend/src/views/ModelPlazaView.vue`
- `frontend/src/views/NotFoundView.vue`
- `frontend/src/views/public/LegalDocumentView.vue`
- `frontend/src/views/setup/SetupWizardView.vue`

## Wave 2 — authentication and callbacks

- `frontend/src/views/auth/DingTalkCallbackView.vue`
- `frontend/src/views/auth/DingTalkEmailCompletionView.vue`
- `frontend/src/views/auth/EmailVerifyView.vue`
- `frontend/src/views/auth/ForgotPasswordView.vue`
- `frontend/src/views/auth/LinuxDoCallbackView.vue`
- `frontend/src/views/auth/LoginView.vue`
- `frontend/src/views/auth/OAuthCallbackView.vue`
- `frontend/src/views/auth/OidcCallbackView.vue`
- `frontend/src/views/auth/RegisterView.vue`
- `frontend/src/views/auth/ResetPasswordView.vue`
- `frontend/src/views/auth/WechatCallbackView.vue`
- `frontend/src/views/auth/WechatPaymentCallbackView.vue`

## Wave 3 — user core

- `frontend/src/views/user/AvailableChannelsView.vue`
- `frontend/src/views/user/BatchImageGuideView.vue`
- `frontend/src/views/user/ChannelStatusV1View.vue`
- `frontend/src/views/user/ChannelStatusV2View.vue`
- `frontend/src/views/user/ChannelStatusV3View.vue`
- `frontend/src/views/user/ChannelStatusView.vue`
- `frontend/src/views/user/DashboardView.vue`
- `frontend/src/views/user/KeysView.vue`
- `frontend/src/views/user/UsageView.vue`

## Wave 4 — user commerce and account

- `frontend/src/views/user/AffiliateView.vue`
- `frontend/src/views/user/AirwallexPaymentView.vue`
- `frontend/src/views/user/CheckinView.vue`
- `frontend/src/views/user/CustomPageView.vue`
- `frontend/src/views/user/PaymentQRCodeView.vue`
- `frontend/src/views/user/PaymentResultView.vue`
- `frontend/src/views/user/PaymentView.vue`
- `frontend/src/views/user/ProfileView.vue`
- `frontend/src/views/user/RedeemView.vue`
- `frontend/src/views/user/StripePaymentView.vue`
- `frontend/src/views/user/StripePopupView.vue`
- `frontend/src/views/user/SubscriptionsView.vue`
- `frontend/src/views/user/UsdtDepositView.vue`
- `frontend/src/views/user/UserOrdersView.vue`

## Wave 5 — administrative resources

- `frontend/src/views/admin/AccountsView.vue`
- `frontend/src/views/admin/ChannelMonitorView.vue`
- `frontend/src/views/admin/ChannelsView.vue`
- `frontend/src/views/admin/GroupsView.vue`
- `frontend/src/views/admin/ProxiesView.vue`
- `frontend/src/views/admin/SubscriptionsView.vue`
- `frontend/src/views/admin/UsersView.vue`

## Wave 6 — operations, billing, and engagement

- `frontend/src/views/admin/AnnouncementsView.vue`
- `frontend/src/views/admin/CheckinView.vue`
- `frontend/src/views/admin/DashboardView.vue`
- `frontend/src/views/admin/EmailBroadcastsView.vue`
- `frontend/src/views/admin/PromoCodesView.vue`
- `frontend/src/views/admin/RedeemView.vue`
- `frontend/src/views/admin/UsageView.vue`
- `frontend/src/views/admin/affiliates/AdminAffiliateInvitesView.vue`
- `frontend/src/views/admin/affiliates/AdminAffiliateRebatesView.vue`
- `frontend/src/views/admin/affiliates/AdminAffiliateRecordsTable.vue`
- `frontend/src/views/admin/affiliates/AdminAffiliateTransfersView.vue`
- `frontend/src/views/admin/orders/AdminOrdersView.vue`
- `frontend/src/views/admin/orders/AdminPaymentDashboardView.vue`
- `frontend/src/views/admin/orders/AdminPaymentPlansView.vue`
- `frontend/src/views/admin/orders/PlanEditDialog.vue`

## Wave 7 — security, settings, and recovery

- `frontend/src/views/admin/AuditLogView.vue`
- `frontend/src/views/admin/AuthIPBanView.vue`
- `frontend/src/views/admin/RegistrationProtectionView.vue`
- `frontend/src/views/admin/BackupView.vue`
- `frontend/src/views/admin/PluginsView.vue`
- `frontend/src/views/admin/RiskControlView.vue`
- `frontend/src/views/admin/SettingsView.vue`
- `frontend/src/views/admin/settings/EmailTemplateEditor.vue`
- `frontend/src/views/admin/settings/OpenAIFastPolicyUserSelector.vue`
- `frontend/src/features/prompt-audit/PromptAuditView.vue`

## Operations workspace owned by the route-level views

- `frontend/src/views/admin/ops/OpsDashboard.vue`
- `frontend/src/views/admin/ops/components/OpsAlertEventsCard.vue`
- `frontend/src/views/admin/ops/components/OpsAlertRulesCard.vue`
- `frontend/src/views/admin/ops/components/OpsConcurrencyCard.vue`
- `frontend/src/views/admin/ops/components/OpsDashboardHeader.vue`
- `frontend/src/views/admin/ops/components/OpsDashboardSkeleton.vue`
- `frontend/src/views/admin/ops/components/OpsEmailNotificationCard.vue`
- `frontend/src/views/admin/ops/components/OpsErrorDetailModal.vue`
- `frontend/src/views/admin/ops/components/OpsErrorDetailsModal.vue`
- `frontend/src/views/admin/ops/components/OpsErrorDistributionChart.vue`
- `frontend/src/views/admin/ops/components/OpsErrorLogTable.vue`
- `frontend/src/views/admin/ops/components/OpsErrorTrendChart.vue`
- `frontend/src/views/admin/ops/components/OpsLatencyChart.vue`
- `frontend/src/views/admin/ops/components/OpsOpenAITokenStatsCard.vue`
- `frontend/src/views/admin/ops/components/OpsRequestDetailsModal.vue`
- `frontend/src/views/admin/ops/components/OpsRuntimeSettingsCard.vue`
- `frontend/src/views/admin/ops/components/OpsSettingsDialog.vue`
- `frontend/src/views/admin/ops/components/OpsSwitchRateTrendChart.vue`
- `frontend/src/views/admin/ops/components/OpsSystemLogTable.vue`
- `frontend/src/views/admin/ops/components/OpsThroughputTrendChart.vue`

## Hidden feature surfaces

These feature-owned views and panels are reachable through feature flags,
dynamic routing, or parent views and are part of the same release gate.

- `frontend/src/features/channel-monitor-v2/FilterMultiSelect.vue`
- `frontend/src/features/channel-monitor-v2/MetricCell.vue`
- `frontend/src/features/channel-monitor-v2/MonitorRankBadge.vue`
- `frontend/src/features/channel-monitor-v2/MonitorSettingsPanel.vue`
- `frontend/src/features/channel-monitor-v2/MonitorTrendChart.vue`
- `frontend/src/features/channel-monitor-v2/RelayPulseMatrix.vue`
- `frontend/src/features/prompt-audit/PromptAuditView.vue`
- `frontend/src/features/prompt-audit/components/EndpointPool.vue`
- `frontend/src/features/prompt-audit/components/EventDetailDialog.vue`
- `frontend/src/features/prompt-audit/components/EventWorkspace.vue`
- `frontend/src/features/prompt-audit/components/FilterDeleteDialog.vue`
- `frontend/src/features/prompt-audit/components/PolicyPanel.vue`
- `frontend/src/features/prompt-audit/components/RuntimeOverview.vue`

## Shared overlay and Portal archive

The following shared components contain a Portal/Teleport, dialog semantics, or
compose the shared dialog contracts. Every item must pass focus containment,
focus return, Escape/top-stack behavior, scroll lock, nested overlay, busy
state, light/dark, and narrow viewport review. This exact inventory is enforced
by the coverage contract test so new overlays cannot ship unrecorded.

- `frontend/src/components/account/AccountGroupsCell.vue`
- `frontend/src/components/account/AccountStatsModal.vue`
- `frontend/src/components/account/AccountTestModal.vue`
- `frontend/src/components/account/BulkEditAccountModal.vue`
- `frontend/src/components/account/CreateAccountModal.vue`
- `frontend/src/components/account/EditAccountModal.vue`
- `frontend/src/components/account/OllamaCloudUsageSettings.vue`
- `frontend/src/components/account/OpenAIQuotaResetCell.vue`
- `frontend/src/components/account/ReAuthAccountModal.vue`
- `frontend/src/components/account/SyncFromCrsModal.vue`
- `frontend/src/components/account/TempUnschedStatusModal.vue`
- `frontend/src/components/admin/AdminComplianceDialog.vue`
- `frontend/src/components/admin/ErrorPassthroughRulesModal.vue`
- `frontend/src/components/admin/TLSFingerprintProfilesModal.vue`
- `frontend/src/components/admin/account/AccountActionMenu.vue`
- `frontend/src/components/admin/account/AccountStatsModal.vue`
- `frontend/src/components/admin/account/AccountTestModal.vue`
- `frontend/src/components/admin/account/BatchAccountTestModal.vue`
- `frontend/src/components/admin/account/ImportDataModal.vue`
- `frontend/src/components/admin/account/ReAuthAccountModal.vue`
- `frontend/src/components/admin/account/ScheduledTestsPanel.vue`
- `frontend/src/components/admin/announcements/AnnouncementReadStatusDialog.vue`
- `frontend/src/components/admin/group/GroupRPMOverridesModal.vue`
- `frontend/src/components/admin/group/GroupRateMultipliersModal.vue`
- `frontend/src/components/admin/monitor/MonitorFormDialog.vue`
- `frontend/src/components/admin/monitor/MonitorKeyPickerDialog.vue`
- `frontend/src/components/admin/monitor/MonitorRunResultDialog.vue`
- `frontend/src/components/admin/monitor/MonitorTemplateApplyPickerDialog.vue`
- `frontend/src/components/admin/monitor/MonitorTemplateManagerDialog.vue`
- `frontend/src/components/admin/payment/AdminOrderDetail.vue`
- `frontend/src/components/admin/payment/AdminRefundDialog.vue`
- `frontend/src/components/admin/proxy/ImportDataModal.vue`
- `frontend/src/components/admin/subscription/BulkSubscriptionActionDialog.vue`
- `frontend/src/components/admin/usage/UsageCleanupDialog.vue`
- `frontend/src/components/admin/usage/UsageTable.vue`
- `frontend/src/components/admin/user/BulkEditUserModal.vue`
- `frontend/src/components/admin/user/GroupReplaceModal.vue`
- `frontend/src/components/admin/user/UserAllowedGroupsModal.vue`
- `frontend/src/components/admin/user/UserApiKeysModal.vue`
- `frontend/src/components/admin/user/UserBalanceHistoryModal.vue`
- `frontend/src/components/admin/user/UserBalanceModal.vue`
- `frontend/src/components/admin/user/UserCreateModal.vue`
- `frontend/src/components/admin/user/UserEditModal.vue`
- `frontend/src/components/admin/user/UserPlatformQuotaModal.vue`
- `frontend/src/components/auth/LoginAgreementPrompt.vue`
- `frontend/src/components/channels/SupportedModelChip.vue`
- `frontend/src/components/checkin/CheckinShortcut.vue`
- `frontend/src/components/checkin/LuckyCheckinConfirmDialog.vue`
- `frontend/src/components/common/AnnouncementBell.vue`
- `frontend/src/components/common/AnnouncementPopup.vue`
- `frontend/src/components/common/BaseDialog.vue`
- `frontend/src/components/common/ConfirmDialog.vue`
- `frontend/src/components/common/ExportProgressDialog.vue`
- `frontend/src/components/common/HelpTooltip.vue`
- `frontend/src/components/common/ProxySelector.vue`
- `frontend/src/components/common/Select.vue`
- `frontend/src/components/common/DateRangePicker.vue`
- `frontend/src/components/common/Toast.vue`
- `frontend/src/components/keys/UseKeyModal.vue`
- `frontend/src/components/keys/BulkEditKeysModal.vue`
- `frontend/src/components/layout/AppSidebar.vue`
- `frontend/src/views/user/ImageStudioView.vue`
- `frontend/src/views/user/InfiniteCanvasView.vue`：同源授权画布入口；宿主会话通过受限桥接调用本站网关，布局按可用视口适配。
- `frontend/src/components/layout/SupportContact.vue`
- `frontend/src/components/admin/SupportContactsEditor.vue`
- `frontend/src/components/payment/PaymentProviderDialog.vue`
- `frontend/src/components/payment/PaymentQRDialog.vue`
- `frontend/src/components/user/MonitorDetailDialog.vue`
- `frontend/src/components/user/UserAttributesConfigModal.vue`
- `frontend/src/components/user/UserErrorDetailModal.vue`
- `frontend/src/components/user/monitor/ChannelMonitorV3Timeline.vue`
- `frontend/src/features/channel-monitor-v2/FilterMultiSelect.vue`
- `frontend/src/features/channel-monitor-v2/RelayPulseMatrix.vue`
- `frontend/src/features/prompt-audit/PromptAuditView.vue`
- `frontend/src/features/prompt-audit/components/EndpointPool.vue`
- `frontend/src/features/prompt-audit/components/EventDetailDialog.vue`
- `frontend/src/features/prompt-audit/components/FilterDeleteDialog.vue`

## Release evidence

- 2026-09-05 inventory gate: the coverage contract archived all 90 current
  `frontend/src/views/**/*.vue` files and all 70 shared overlay/Portal owners.
- Automated verification: 287 Vitest files / 2020 tests, `vue-tsc`, ESLint,
  production Vite build, `go test ./...`, and both root/deploy Docker image
  builds passed. The final images are tagged
  `sub2api-local:aivoza-system-20260905` and
  `sub2api-local:aivoza-system-deploy-20260905`.
- Live browser gate at `http://127.0.0.1:18081`: 70 routes x 2 themes x 4
  breakpoints (560 combinations) completed with zero navigation, runtime,
  theme, whole-page overflow, header clipping, sidebar-brand clipping, or
  poster-heading findings. The final sidebar geometry preserves a 44px brand
  mark and interaction target around the visually compact 28px version chip.
  A read-only mocked ordinary-user identity pass also
  covered light/dark at 375px and 1440px without database writes.
- Visual archive: 20 final screenshots cover the fixed homepage and
  authenticated administrator shell in light/dark at 375px, 768px, 1024px,
  and 1440px, plus the read-only ordinary-user shell at 375px and 1440px,
  under `output/playwright/aivoza-system/`.
- Runtime contract: the public settings response neutralizes both legacy home
  fields, configured branding remains active, nonce-bearing HTML is served
  `no-store` without an ETag, and each response receives a matching fresh CSP
  nonce. Existing PostgreSQL and Redis container IDs and named volumes remained
  unchanged throughout candidate validation and cutover.

### v0.2.14 新增共享界面

- `frontend/src/components/account/ClaudeResetCreditsCell.vue`：Claude 重置额度单元格与浮层，保留主题和暗色模式。

## v0.2.20 新增界面

### Community branch surface inventory (2026-11-26)

The following inventory records source surfaces for theme and accessibility checks.
It is not evidence that every imported reference page is routed or functionally integrated.
Priority scheduling, profit operations and upstream channels have active routes;
other entries must be checked against the router before release.

- `frontend/src/views/admin/AIOpsView.vue`
- `frontend/src/views/admin/AccountOpsView.vue`
- `frontend/src/views/admin/AccountQualityView.vue`
- `frontend/src/views/admin/AutoConfigView.vue`
- `frontend/src/views/admin/ControlledExperimentsView.vue`
- `frontend/src/views/admin/GroupCacheTestView.vue`
- `frontend/src/views/admin/HarvestFlowView.vue`
- `frontend/src/views/admin/MiniMaxH3VideoPricing.vue`
- `frontend/src/views/admin/PelicanTestsView.vue`
- `frontend/src/views/admin/PrioritySchedulingView.vue`
- `frontend/src/views/admin/ProfitOperationsView.vue`
- `frontend/src/views/admin/QQBotActivitiesView.vue`
- `frontend/src/views/admin/QQBotBindingsView.vue`
- `frontend/src/views/admin/QQBotCouponsView.vue`: shared QQ navigation and coupon management panel.
- `frontend/src/views/admin/QQBotOverviewView.vue`
- `frontend/src/views/admin/QQBotRecordsView.vue`
- `frontend/src/views/admin/QQBotSetupView.vue`
- `frontend/src/views/admin/QQBotView.vue`
- `frontend/src/views/admin/RequestCaptureView.vue`
- `frontend/src/views/admin/SafetyPromptAuditView.vue`
- `frontend/src/views/admin/SupportTicketDetailView.vue`
- `frontend/src/views/admin/SupportTicketsView.vue`
- `frontend/src/views/admin/UpstreamChannelOperationsView.vue`
- `frontend/src/views/admin/UpstreamChannelsView.vue`
- `frontend/src/components/account/AccountPerformanceDialog.vue`


- `frontend/src/views/user/MCPView.vue`：沿用现有卡片、对话框和深色模式组件；MCP 页面受部署开关控制。
- `frontend/src/views/auth/MCPOAuthAuthorizeView.vue`：沿用现有卡片、对话框和深色模式组件；MCP 页面受部署开关控制。
- `frontend/src/components/admin/settings/RegistrationEmailBlacklistEditor.vue`：沿用现有卡片、对话框和深色模式组件；MCP 页面受部署开关控制。
- `frontend/src/components/admin/settings/AdminAccessKeysSettings.vue`：沿用现有卡片、对话框和深色模式组件；MCP 页面受部署开关控制。

### Group cache testing layout (2026-11-27)

- Follow-up: no `GroupCacheTestView` registration or cache-test entry was found in the current router or SmartOpsNav. This component is not counted as a verified reachable page; browser coverage remains pending rather than implying a successful route check.

- `frontend/src/views/admin/GroupCacheTestView.vue`: replaced nested panel and metric cards with open configuration/results/history sections, compact metric strips and shared secondary actions. Long history labels wrap and keyboard focus remains visible. Preserved billing warnings, configuration controls and stop behavior.
- Verified: production Vite build into `/tmp/aivoza-style-build-20261127`, `vue-tsc --noEmit`, and `git diff --check`. Build completed with bundle-size and mixed-import warnings.
- Pending: browser checks of desktop/mobile, populated results/history and dark mode. No billable cache run was started for this styling change.

### Proxy forms and quality report (2026-11-27)

- `frontend/src/views/admin/ProxiesView.vue`: create/edit host and port fields now stack on small screens; desktop gives more width to the host. Quality report summary and table use open sections instead of nested frames, with compact score typography and wrapping metadata.
- Browser checked the local create dialog at desktop and 390x844: field layout and visible footer actions; cancelled without submitting, then restored viewport. Existing proxy list is empty, so edit and populated quality report still need visual coverage. Dark mode not checked in this pass.
- Credentials, filters and IPv6 suites: 21 tests passed. Existing test mocks emit missing `getProjectMihomo` and attribute fallthrough warnings; these tests do not prove Mihomo behavior or visual fidelity. `git diff --check` passed.

### Channel statistics pricing rules (2026-11-27)

- `frontend/src/views/admin/ChannelsView.vue`: statistics pricing rules use divided open sections, shared compact actions and soft selected group/account chips instead of repeated bordered cards. Rule names have normal input affordances; long account/group labels can wrap. Account remove buttons and rule/search inputs have accessible names.
- Added mounted rule-editor regression coverage for rule naming, group selection/deselection appearance and removal without saving. Four channel suites passed (21 tests); the updated selection assertions were rerun in the 5-test pricing suite. Typecheck and diff whitespace check passed.
- Pending: browser validation of this rule editor at desktop/mobile and in dark mode. No live channel settings or prices were saved. Existing test-stub attribute fallthrough warnings remain.

### Operations error detail density (2026-11-27)

- `frontend/src/views/admin/ops/components/OpsErrorDetailModal.vue`: removed extra inner padding and individual summary cards in favor of a compact responsive metadata grid. Diagnostic and correlated upstream sections are open, with restrained log surfaces and shared preview buttons. Root-cause warning and status semantics remain emphasized.
- Logs are named keyboard-focusable scroll regions; preview buttons expose expanded state; long metadata can wrap. Loading animation respects reduced motion.
- Verified: 2 mounted tests cover diagnostic deduplication, upstream root cause, keyboard-focusable logs and preview expansion/collapse. `vue-tsc --noEmit` and `git diff --check` passed. Actual browser desktop/mobile/dark-mode visual verification remains pending.

### Operations error list filters (2026-11-27)

- `frontend/src/views/admin/ops/components/OpsErrorDetailsModal.vue`: responsive filter grid replaces narrow fixed eighth-width columns; search and reset use shared controls and rose theme focus. Status, phase, owner and view filters have visible labels and accessible names. Removed the unscoped `.compact-select .select-trigger` override to avoid changing unrelated screens.
- Added mounted coverage for unique filter names, status/owner query parameters and reset behavior. List/detail suites passed (3 tests), with typecheck and diff whitespace check passing. Browser checks at desktop/mobile and dark mode remain pending.

### Operations error list browser follow-up (2026-11-27)

- Checked local request-error filters at desktop, 390x844 and desktop dark mode. The mobile empty message was offscreen inside the wide scroll table. `OpsErrorLogTable.vue` now renders its empty state outside that table and uses the actual no-errors title instead of an unused message prop. Loading and populated tables are unchanged.
- Rechecked the fixed mobile empty state in Chrome; restored light theme, normal viewport and closed the dialog. No operational data or configuration was changed.
- Three error-list/detail suites passed (10 tests), including empty/loading/populated transitions; typecheck and diff whitespace check passed. Populated detail browser coverage remains pending because the selected local window has no error records.

### Channel operations tables (2026-11-28)

- `ChannelOperationsView.vue`: removed outer table frames; upstream actions use compact shared ghost buttons with contextual names. Account performance is split into request count and latency lines, names can wrap, and assignment controls have account-specific accessible names. Named keyboard-focusable scroll regions and captions cover upstream, models and accounts tables.
- Verified: 3 mounted tests including assignment revision/expected membership, typecheck and diff whitespace checks passed. Browser visual verification of populated tables remains pending; no real channel assignment or pricing was changed.
- Inventory note: `AccountOpsView.vue` is not registered in the current router and references absent AccountOps operation components. It is not counted as a reachable verified page. Do not infer completion from styling this orphan file.

### Channel onboarding and reconciliation layout (2026-11-28)

- `ChannelKeyOnboarding.vue`: responsive labeled field grids, full-width inputs and consistent checkbox/error styling; manual credentials and managed-provider selection logic preserved.
- `SupplierCosts.vue`: compact labeled date/refresh toolbar, aligned numeric columns, wrapping supplier names and a named keyboard-focusable table scroll region. Added Chinese/English reconciliation-date labels; retained variance warning semantics.
- Verified: SupplierCosts and ChannelOperationsView suites passed (4 tests), typecheck and diff whitespace check passed. No live supplier account was created or credentials changed.
- Browser verification remains pending: the local Chrome tab became debugger-unattached, so this pass does not establish visual fidelity at desktop/mobile or dark mode.

### Supplier key import dialog (2026-11-28)

- `MatureProviderImport.vue`: replaced nested enclosing card with an open selection section and replaced its custom fixed overlay with shared BaseDialog. Dialog now shares theme, scroll, focus and stack behavior; errors appear in the active context only.
- Preserved group confirmation, idempotency and uncertain-result safeguards. Pending requests prevent dialog dismissal. Two mounted tests cover named dialog/Escape and confirmation/pending creation with mocked APIs; typecheck and diff whitespace check passed.
- Browser visual verification remains pending. No live supplier credentials or keys changed.

### Account connection and CRS sync dialogs (2026-11-28)

- `components/account/AccountTestModal.vue`: replaced thick account card and pixel icon shadows with a compact open header. Model selects have accessible names; logs wrap and are keyboard-scrollable; copy action remains visible with a copy icon and explicit name.
- `components/account/SyncFromCrsModal.vue`: open preview/result sections, shared selection actions, wrapping account names and keyboard-accessible existing-account/error lists. Shared dialog reflects pending preview/sync work, preserving existing close guards.
- Verified: account test suite (3 tests), shared dialog suites (12 tests), typecheck and diff whitespace check passed. These checks do not establish populated CRS visual fidelity. Desktop/mobile and dark-mode browser checks remain pending; no live sync or billable account test was performed.

### Supplier editor browser follow-up (2026-11-28)

- Browser connection recovered using a fresh local Chrome tab and accessibility controls. The channel selector currently has no channels, so populated channel tables/onboarding remain unverified.
- Found the supplier editor actions below the visible scroll area. Moved cancel/save to BaseDialog's footer and associated submit with an instance-specific form ID, retaining native validation and the existing submit handler.
- Visually verified footer visibility at desktop and 390x844. Cancelled without saving and restored the normal viewport. Typecheck and diff whitespace check passed. Dark mode and actual submission remain outside this pass.

### Shared group selection and model plaza surfaces (2026-11-28)

- `GroupSelector.vue`: removed nested thick frames and selected pixel shadows; retained native checkboxes with soft selection backgrounds, a labeled search input and a named group. Empty state now spans the actual grid at every breakpoint.
- Model plaza group sections and empty state no longer have thick enclosing frames. Generic filter chips use soft selected backgrounds without pixel shadows; platform badges and pricing logic remain unchanged.
- Verified: GroupSelector, PlazaGroupSection and PlazaModelPricingTable suites passed (51 tests), typecheck and diff whitespace check passed. Populated browser filters, long lists and dark-mode visuals remain pending; tests establish selection/pricing behavior only.

### Public legal and payment status surfaces (2026-11-28)

- Legal documents use quiet icon surfaces and a single header divider; empty
  documents no longer have a heavy dashed frame. Markdown sanitization unchanged.
- Stripe popup and inline success indicators use shared check icons on compact
  circular surfaces. Inline amount summary uses the shared surface and typography
  instead of a thick purple banner. Payment provider logic and currencies unchanged.
- WeChat callback errors appear once in the page, with an accessible alert and
  an unframed return action. Existing toast behavior remains intact.
- Verification: WeChat callback and Stripe payment view regression tests passed
  (13 tests); TypeScript and diff whitespace checks passed. These tests do not
  constitute direct coverage of Stripe inline/popup states. Browser checks of
  these changed surfaces remain pending; no payment was initiated.

### Account rule editing and statistics header (2026-11-28)

- Header override and provider protocol rules now use responsive grids: fields
  stack on narrow screens, with a separate deletion column, and align in one
  row from the small breakpoint. Inputs/selects and delete actions have names.
- Add/reset controls use shared ghost buttons instead of full-width dashed
  boxes; extra protocol toggles retain pressed state and explicit focus rings.
  Fallback information uses a quiet left divider. Routing and mutation logic
  are unchanged.
- Account statistics header uses a flat divider and soft icon surface, wraps
  long account names and status, and removes the thick colored frame/shadow.
- Verification: existing protocol selection/swap/fallback tests passed (3);
  TypeScript and diff whitespace checks passed. Narrow-screen browser checks
  of these changed components remain pending.

### Routed account statistics browser follow-up (2026-11-28)

- Browser verification found that AccountsView imports the separate
  `components/admin/account/AccountStatsModal.vue`; the previous change under
  `components/account` did not cover this routed entry. Applied the header
  treatment to the actual admin component and replaced its four differently
  colored metric backgrounds with shared muted surfaces.
- Verified the updated populated statistics at desktop and 390px width in
  Chrome: wrapping header, metric layout, scrolling content, and visible fixed
  close action. Inspected the lower trend/model/endpoint sections on mobile.
  Distribution tables retain horizontal scrolling for all columns; added named
  focusable scroll regions and captions for keyboard/screen-reader access.
- No account settings or credentials were changed. Viewport reset afterward.
  The rule editors from the preceding entry are used by create/edit/bulk-edit
  account components; their visual checks remain pending.

### Distribution disclosure and public key usage follow-up (2026-11-28)

- Model and endpoint distribution rows now expose native disclosure buttons with expanded state, rose text, and keyboard focus styling. Existing row-click behavior remains; button clicks do not trigger duplicate requests.
- Request sequencing prevents stale breakdown responses from replacing the currently selected row's data.
- KeyUsageView date filters and daily range controls no longer use thick borders or pixel shadows. Status is inline, summary spacing is compact, and detail values wrap on narrow screens. Daily usage has a named keyboard-focusable horizontal scroll region.
- Validation: 6 disclosure tests, 4 existing model chart tests, and 4 key usage tests passed; Vue typecheck and diff whitespace checks passed.
- Browser: public query entry checked at desktop and 390 x 844 mobile sizes. Result-state browser validation with a valid local test key remains pending; component tests are not counted as visual verification.

### Setup and group authorization follow-up (2026-11-28)

- SetupWizardView uses a compact rose step indicator, a simple form surface, and divided configuration summaries instead of pixel frames and nested summary cards. Labels are associated with inputs; status/error messages have live semantics.
- Removed the duplicate Redis TLS control from the database step; the Redis step retains the same setting and payload. A mocked workflow test verifies connection-gated navigation and TLS propagation without installing or changing services.
- UserAllowedGroupsModal selection controls and badges use the shared rose palette. Default public access is indicated by an unboxed check; restricted public selection remains an actual checkbox. Group names use the standard compact type scale.
- Validation: setup workflow test and 4 existing group configuration tests passed, along with Vue typecheck and whitespace checks.
- Browser: populated public group configuration inspected at desktop and 390 x 844 mobile, then closed without saving. Exclusive group browser state and setup wizard browser rendering remain pending.

### Announcement popup and shared floating controls (2026-11-28)

- AnnouncementPopup now uses an open title/time/body composition with a compact rose icon, unboxed metadata, and a single footer divider. Removed nested body card, accent rail, thick header/footer borders and pixel icon shadow. The body remains independently scrollable and now has a named keyboard focus target; sanitization and dismissal logic are unchanged.
- ProxySelector uses single-line input/menu boundaries and a lighter menu shadow. Search can shrink alongside its action on narrow screens.
- Header balance details and user avatar no longer retain thick pixel-style framing; both use the shared surface/brand tokens.
- Validation: 43 announcement, proxy-selector, header accessibility and wallet tests passed; Vue typecheck and diff checks passed. Test-only locale fixture warnings remain in announcement tests.
- Browser: announcement management was inspected, but the local list is empty and preview is only exposed for saved rows. An unsaved creation draft was cancelled; no announcement was created or published. Popup visual coverage remains pending.

### Unsaved announcement preview and visual verification (2026-11-28)

- Announcement editing now offers an unsaved preview through the same sanitized AnnouncementPopup used by users. Empty title/content disables preview; preview creates only an in-memory snapshot. Title/content labels are associated with inputs and footer actions wrap.
- Preview metadata and footer now identify preview mode rather than claiming unread status or asking to mark read. Markdown links and list markers use shared rose tokens instead of hard-coded blue.
- Chrome verified a long unsaved title/body at desktop and 390 x 844: title wraps, body has an independent scroll region, footer remains visible. A follow-up preview confirmed corrected metadata and rose list markers. Escape returned to the intact draft and restored preview-button focus. The draft was cancelled, and the announcement list remained empty; nothing was published.
- All 14 AnnouncementPopup tests passed, including preview dismissal without marking read. Typecheck passed. Dark theme and real automatic-notification sequencing still need browser coverage.

### Shared contextual help follow-up (2026-11-28)

- HelpTooltip uses shared surface/text tokens, a single border and a light shadow. Long content has bounded scrolling, and click-mode text reserves room for its close control.
- Fixed positioning no longer adds document scroll offsets. Tooltip placement clamps horizontally to the viewport and chooses below the trigger when insufficient space exists above. Hover help now also closes with Escape; visible content is associated with the trigger through aria-describedby.
- Updated monitor model details and payment guide slots that previously assumed a dark tooltip background, including their text and separators.
- Four tooltip tests passed, including viewport/scroll positioning and keyboard dismissal; typecheck and diff checks passed. Browser visual verification of the new placement and dark mode remains pending.

### Help tooltip browser verification and operations toolbar (2026-11-28)

- Chrome verified the shared health/QPS help in the real operations dashboard: light desktop, dark desktop, and 390 x 844 light mobile. Text remains readable, mobile placement stays inside the viewport, and Escape dismisses help. Theme and viewport restored afterward. This covers ordinary text help, not every rich slot or extreme-length state.
- Mobile operations filters now place platform/group side by side, reducing three filter rows to two. Toolbar actions share ghost controls with adequate touch targets; refresh metadata wraps and platform/group controls have localized accessible names.
- Chrome rechecked the revised mobile toolbar. Seven operations header/timezone tests, Vue typecheck and diff whitespace checks passed. No operations configuration was saved.

### Full frontend regression after shared style changes (2026-11-28)

- Complete frontend Vitest run passed: 504 files and 4039 tests. The initial run exposed one stale English remove-button selector in the group manifest test; updated its scoped lookup and asserted the localized action and account name while retaining removal and final submission assertions.
- Vue typecheck and diff whitespace checks passed. This regression covers automated behavior, not the outstanding populated, dark-mode, long-content and external-integration browser states documented above.

### Image studio search and confirmation controls (2026-11-28)

- Search actions now use borderless ghost controls, a rose selected state and 44px targets. The search field has an explicit accessible name; filtering and destructive-clear confirmation behavior are unchanged.
- Confirmation dialogs remove the glass blur and double frame, use compact rounded surfaces, allow tall content to scroll within the viewport and give actions 44px minimum height. Primary confirmation uses theme action/foreground tokens for dark-mode contrast; destructive tones remain distinct.
- Image studio TypeScript/Vite build and all 599 tests across 39 files passed. Build reports existing Browserslist age and chunk-size warnings; npm also reports its installed version does not support the active Node version. Browser verification of these specific controls remains pending.

### Image studio collection manager browser follow-up (2026-11-28)

- Chrome verified the real embedded studio search/favorites toolbar and opened the collection manager. Removed its remaining glass blur and double frame; compact solid surface, rose default marker, theme-aware primary action and 44px operation targets now match the main application. Collection name fields have explicit accessible labels.
- Verified the revised manager on desktop and at 390 x 844 in light and dark modes. Restored light theme and viewport; no collection creation, deletion, default changes or image generation was performed. The current account has no enabled image models, so populated generation and confirmation flows remain separate pending coverage.
- Image studio production build and diff checks passed.

### Image studio favorite cards and collection picker (2026-11-28)

- Favorite cards now use compact 96px covers, rose empty-cover/default states and flat surfaces without hover shadows or decorative outer borders. Adaptive columns retain usable action space, with 44px action targets and a clear selected ring. Collection names are native buttons, allowing keyboard activation through the existing open handler.
- Collection picker adopts the shared lightweight collection dialog, viewport-bounded height, named fields and checkboxes, ghost cancel and theme-aware confirm. Mobile rows separate names from management actions to avoid compressing checkbox labels.
- Chrome verified empty/default collection cards at desktop and 390px mobile width, including Enter activation of the default collection. No collection or image records were modified. Picker with populated image tasks remains pending browser verification.
- TypeScript/Vite production build and diff checks passed.

### Image studio shared select controls (2026-11-28)

- Shared select menus now use solid theme surfaces, one separator border, modest shadow and 44px option rows instead of glass blur and duplicate rings. Inline option actions have larger targets and explicit accessible names.
- Trigger is a native disabled-aware button with expanded/control relationships. Options support keyboard activation; Escape dismisses the menu and selection returns focus to the trigger. Existing pointer selection and reorder handlers remain intact.
- TypeScript/Vite build, diff check and all 600 tests across 40 files passed, including keyboard selection, Escape, focus restoration and disabled behavior. Browser placement, rich action rows and touch reorder remain pending for this revision.

### Admin usage detail surfaces (2026-11-28)

- Token and cost detail popovers now use shared surface/text/divider tokens and a modest shadow, replacing black surfaces and heavy borders. Colored numeric values retain contrast on light and dark surfaces; obsolete directional arrows were removed.
- Popovers measure after rendering and clamp horizontal/vertical placement to viewport edges. A mounted regression checks measured right-edge and top-edge placement and dismissal. All 34 UsageTable tests passed; production build passed with existing chunk-size/Browserslist warnings.
- Browser verification of these updated detail surfaces and extremely tall detail content remains pending; existing hover trigger behavior is unchanged.

### Admin usage details interaction follow-up (2026-11-28)

- Token and cost details now have native, localized icon buttons with described-by relationships. Focus/click opens details, Escape dismisses them, and moving from the trigger into the detail surface keeps it open. Opening either detail closes the other.
- Detail surfaces accept pointer/focus interaction and bound long content to viewport height with internal scrolling. This replaces the previous pointer-events-none behavior while preserving compact table rows.
- UsageTable regression covers focus/click, pointer transfer, Escape and blur; all 35 tests, Vue typecheck and diff check passed. Real-browser interaction and long-content visual verification remain pending.

### Admin usage detail browser follow-up (2026-11-28)

- Chrome exposed fixed popovers shrinking into a narrow column at the right
  edge. Explicit responsive widths and left-side fallback now preserve readable
  labels and values without covering the trigger when space permits.
- Escape suppresses immediate hover reopening until the pointer leaves, while
  click/focus can deliberately reopen details. A document listener handles
  dismissal after focus moves. Light-theme cost/service-tier contrast improved.
- Verified populated local usage rows: desktop light cost details, desktop dark
  token details, and cost details at 390x844. Escape dismissal verified in both
  desktop and narrow layouts; theme and viewport restored. Extreme long detail
  content remains outside this visual check. No usage records were changed.
- UsageTable's 35 tests, frontend type checking, production build to /tmp and
  diff checks passed. Shared table sticky cells and hover rows additionally use
  semantic surface tokens to eliminate the remaining blue-gray dark hover.
- Shared table follow-up: Chrome confirmed the hovered row and sticky cell
  now match in dark mode; restored light mode after inspection. DataTable's
  regression suite passed after the token-only change.

### Admin diagnosis and toolbar menus (2026-11-28)

- Ops health diagnosis now uses the shared teleported, bounded tooltip rather
  than a hover-only nested panel with a ring and heavy shadow. Diagnostic copy
  uses readable text sizes and the score track follows theme tokens. Chrome
  verified the idle diagnosis on desktop and at 390x844, including keyboard
  focus and Escape. Active warning/critical reports remain visually unverified.
- Account tools use uniform line icons without six colored icon tiles, shared
  surface colors and 44px menu rows. Auto-refresh uses a ghost trigger and
  exposes expanded/selected state. Chrome found and verified a fix for its
  left-edge clipping at 390px: narrow layouts now anchor the menu on the left.
  Escape dismisses either toolbar menu and restores trigger focus.
- Desktop tools and narrow refresh menu were visually checked; viewport was
  restored. No account mutations, imports, synchronization or live probes ran.
  Eight ops/tooltip tests and twenty account tests passed; type and diff checks
  passed. The import test has a pre-existing missing optional API mock warning.

### User list group controls (2026-11-28)

- Owner: `frontend/src/components/admin/user/UserGroupsCell.vue`.

- Replaced black group-name tooltips and nested clickable spans with a shared
  public-group tooltip and a dedicated UserGroupsCell. Exclusive-group choices
  use a teleported, viewport-bounded panel with wrapping names and shared line
  icons. Opening focuses the first choice; Escape restores the trigger; outside
  focus/pointer dismisses. Replacement emits the original group ID/name into
  the existing replacement dialog. Accessible-group filtering remains in the
  parent unchanged.
- Fourteen user-list/component tests passed, covering replacement target,
  outside-table rendering, focus, Escape, edge positioning, outside dismissal,
  empty state and unmount cleanup; type and diff checks passed.
- Chrome verified populated public groups on desktop light and 390px dark.
  Restored original column visibility, theme and viewport afterward. The local
  user has no exclusive groups, so exclusive choices are component-tested but
  not yet visually verified in the live app. No group permissions were changed.

### Payment transition surfaces (2026-11-28)

- Stripe popup uses theme-primary amount/spinner styling, compact spacing,
  wrapping order IDs/errors, ghost close actions and announced loading/success
  states. Currency and provider routing remain unchanged. WeChat payment
  callback uses the same bounded public panel and full-width recovery action.
- Three callback tests, type checking and diff checks passed. Chrome verified
  WeChat missing-token error and Stripe loading at 390x844, plus Stripe's
  no-credentials timeout at desktop size. Viewport restored. No credentials
  were supplied and no transaction was initiated; success/provider checkout
  and dark-theme states remain visually unverified.
- Port 13001 had no listening process; restored Vite on loopback with the
  responding local backend at 8081. The earlier browser authentication was not
  valid against that backend, so these checks used public routes only.

### Usage breakdown and monitor cards (2026-11-28)

- PlatformUsageBreakdown replaces its black, unbounded hover panel with the
  shared keyboard-accessible tooltip and wrapping definition-list rows. The
  sorting and unmatched-cost calculation are unchanged. MonitorCard removes
  glass blur, outer border, elevation animation and gradient icon tiles;
  compact headers wrap long names/models/groups while retaining status colors,
  quota visibility, metrics and timeline.
- Full regression before this batch: 504 files/4044 tests passed and one
  inventory assertion failed because UserGroupsCell added the 88th overlay.
  Registered that owner and updated the explicit count. All 13 focused tests
  passed afterward, including inventory, cost reconciliation and quota guards.
  Type checking, production build and diff checks passed. Build retains its
  existing large-chunk warning. These two updated surfaces still require live
  populated visual verification; test results do not establish that coverage.

### Channel status metric hierarchy (2026-11-28)

- ChannelMonitorV3Card and MonitorMetricPair replace nested metric panels with
  open columns, shared surfaces, tabular values and wrapping labels. Provider
  marks no longer sit in gradient tiles. Group names and status badges wrap
  without imposing a fixed card height.
- MonitorAvailabilityRow, MonitorTimeline and ChannelMonitorV3Timeline use
  readable small labels and wrapping timeline headers instead of 9-10px
  uppercase captions and decorative separators. Availability colors, timeline
  order, latest-bucket calculation, quotas and refresh logic are unchanged.
- All 28 focused tests passed across quota, detail, version selection, platform
  selection and refresh behavior. Type checking and diff checks passed before
  the final class-only timeline adjustment. Live populated verification remains
  pending: the responding local frontend currently has no valid browser login.

### Quality result detail layout (2026-11-28)

- AccountQualityView removes nested frames from the result summary and answer
  column. Selected results use a theme fill, warning explanations retain their
  semantic amber surface, and response text uses the shared muted surface.
  Headers and footer actions wrap; model/judge metadata can break long words.
- Mobile result navigation uses fixed-width horizontal choices with vertical
  spacing reset, avoiding uneven alignment inherited from the desktop list.
  Detail footer actions retain a 44px target. No detection, account action or
  result-selection logic changed.
- Type checking passed. Nine field/inventory tests passed; these do not cover
  this detail view's rendered layout. Populated result/conflict states still
  need desktop/mobile and dark-theme browser verification with a valid local
  login. No account quality probe or account mutation was executed.

### Concurrency list hierarchy (2026-11-28)

- OpsConcurrencyCard uses open lists with light row separators for user,
  platform, group and account dimensions, replacing bordered containers with
  nested filled tiles. Names/group labels wrap, long emails break safely, and
  capacity totals move to the next line when space is constrained. Dimension
  headers and primary metadata use readable small text.
- Data loading, grouping, polling, status selection, load colors and queue
  calculations are unchanged. Type checking and diff checks passed; no direct
  component behavior test exists for this card. Populated browser verification
  remains pending a valid local test login. Backend 18082 and frontend 13001
  were confirmed listening; 18082 public settings returned HTTP 200. Requested
  test credentials rather than changing an account password or permissions.

### Request detail actions (2026-11-28)

- OpsRequestDetailsModal drops the table's nested outer frame and dashed empty
  box. Time-range controls wrap and refresh/copy/error-detail actions use the
  shared ghost-button treatment. Mobile actions retain 44px touch targets;
  loading uses the theme accent rather than standalone blue.
- Five request-detail tests passed, including desktop/mobile latency and
  account-name fallback. Type checking and diff checks passed. This does not
  establish live browser visual coverage; populated responsive and dark states
  remain pending local test authentication. Filtering/pagination/error-detail
  dispatch and request data are unchanged.

### Frontend regression checkpoint (2026-11-28)

- Full frontend regression completed successfully: 506 files, 4047 tests.
  Output: `/tmp/aivoza-ui-full-regression.log`. Production build also passed
  with the existing large-chunk advisory. This replaces the earlier failed
  overlay-inventory run as the latest test result, without closing any pending
  populated browser, responsive or dark-theme visual checks above.

### User balance row actions (2026-11-28)

- UsersView removes the absolute black hover-only balance-history bubble,
  which could be clipped by the table. The existing balance button retains
  its history action, has a localized accessible name including the amount,
  native title and visible keyboard focus. Deposit uses the theme accent and
  focus treatment without increasing row height or changing its handler.
- Seventeen user-list/inventory tests, type checking and diff checks passed.
  These tests do not establish visual validation of the populated balance row.
  No recharge, account or permission mutation was performed.

### Proxy copy format interaction (2026-11-28)

- ProxiesView retains direct copy and context-menu behavior while adding a
  visible chevron trigger for keyboard/touch access to copy formats. The
  dialog is teleported outside the table, viewport-bounded and repositioned
  on viewport changes; long addresses wrap and choices have 44px targets.
- Opening focuses the first format; Escape and selection restore the trigger.
  Outside pointer/focus dismisses. Listeners are removed on unmount. Formatting
  and clipboard payload generation are unchanged.
- Twenty-nine proxy/filter/credential/IPv6/inventory tests passed, including
  new focus, outside-dismissal and clipboard assertions. Type checking and
  production build passed. Live populated visual verification remains pending;
  the test clipboard is mocked and no real proxy credentials were copied.

### Isolated component visual checkpoint (2026-11-28)

- Chrome rendered the actual ChannelMonitorV3Card, PlatformUsageBreakdown and
  UserGroupsCell components through a temporary local entry using explicitly
  labeled fake data, real theme CSS and Chinese locale messages. No business
  API/authentication was used. The temporary entry was deleted after review.
- At 1440x1000 light and 390x844 dark, long unbroken group names wrapped within
  cards, all metric columns remained visible, and timelines stayed bounded.
  Platform usage reconciled the other category and its tooltip remained within
  the viewport. Exclusive group choices opened outside their parent surface,
  wrapped long labels and opened upward near the mobile viewport bottom.
  Escape closed the overlays; theme and viewport were restored afterward.
- This supplies isolated populated component visual evidence for those three
  components. It does not establish authenticated route integration, actual
  permissions, real account data, or MonitorCard (v1) visual coverage.

### Risk configuration hierarchy (2026-11-28)

- RiskControlView removes the nested key-editor frame, boxed title icon and
  extra audit-input panel. Mode choices use theme fills with an amber replace
  state, visible focus and aria-pressed. Headers wrap on narrow layouts; form
  controls and the image drop-zone boundary remain identifiable.
- Test-image removal is always visible instead of hover-only, with a 44px
  target and localized accessible name including its index. No moderation,
  key testing, saving or credential operations were executed.
- Eleven existing risk-control tests, type checking and diff checks passed.
  Populated browser verification of this form is still pending; these tests do
  not prove responsive visual behavior or image-button appearance.

### Broadcast long-content layout (2026-11-28)

- EmailBroadcastsView wraps task titles, audience descriptions, progress counts
  and preview heading/action text. Locale and delivery-mode choices expose
  aria-pressed with visible focus; coarse-pointer controls have 44px targets.
  Existing recipient, scheduling, cancel and send handlers are unchanged.
- Four broadcast API tests, type checking and diff checks passed. API tests do
  not establish layout coverage. Populated mobile/dark browser verification
  remains pending; no task was created and no email was sent.
- PelicanTestsView was inspected but not changed: its referenced components
  are absent and no current router import exists. It is not counted as a
  completed reachable application page.

### Help document editor comparison (2026-11-28)

- HelpDocumentsView places generated preview beside the editor at wide
  breakpoints and below it on narrow screens, with a named preview region,
  bounded horizontal overflow and resizable source text. The creation action
  aligns with the page heading rather than stretching to the heading height.
- A component test verifies new-draft preview makes no POST request, keeps
  the external save button associated with its form and clears stale preview
  after source edits. Type checking, production build and diff checks passed.
  Authenticated visual coverage remains pending; no document was saved,
  published or deleted.

### Payment summary component verification (2026-11-28)

- OrderStatsCards now expresses its flat styling directly through named icon,
  content and value classes instead of overriding colored icon tiles with deep
  positional selectors. Line icons share the theme accent. Mobile amount
  columns can shrink and wrap without forcing labels outside the viewport.
- Chrome verified the real component with isolated fake CNY/USD amounts up to
  nine integer digits at 1440x900 light and 390x844 dark. Currency rows and order
  counts remained distinct and legible. No payment API was connected; this is
  component visual evidence, not authenticated dashboard integration coverage.
  Temporary preview files were removed and viewport/theme restored. Type
  checking passed; currency formatting and calculations were not changed.

### Operations chart toolbar consistency (2026-11-28)

- Updated routed OpsDashboard throughput and error trend components to use shared ghost/small buttons instead of bordered 11px controls. Preserved handlers, disabled states, chart data and semantic series colors.
- Error trend header/actions now wrap with a minimum-width-safe chart area. Throughput group/platform filters show wrapping names and tabular counts rather than truncating long group labels.
- Validation: 4 focused chart tests passed; vue-tsc, Vite build to `/tmp/aivoza-ui-build-20261128`, and git diff --check passed. Build retains the existing large-chunk advisory.
- Full frontend regression after recent UI batches: 507 files, 4050 tests passed in 50.54s. This is automated regression evidence, not authenticated browser validation of every route. Chart toolbar visual verification remains pending.

### Promo usage record list (2026-11-28)

- Verified `/admin/promo-codes` routes to PromoCodesView. Converted its usage records from independently bordered cards to a semantic list with fine separators and plain theme-colored user icons.
- Long emails can wrap; amounts use tabular digits and move below user details on narrow layouts. Existing data requests, currency formatting, empty/loading states and pagination are unchanged.
- vue-tsc, production Vite build to the temporary output directory and git diff --check passed. Populated authenticated browser verification remains pending; source layout checks do not establish visual completion.

### Auth icon controls and responsive verification (2026-11-28)

- Browser navigation to `/admin/promo-codes` still redirects to login; authenticated shell verification is not complete. No credentials or account state were changed.
- Verified real LoginView at desktop light and 390x844 dark: branding, form and footer fit without observed horizontal overflow. Restored light theme and viewport afterward.
- Found unnamed password visibility controls in the accessibility tree. Login, registration and reset-password now share a 44px icon target, theme colors and keyboard-only focus outline, with translated show/hide labels and input associations.
- Browser verified LoginView label changes on toggle and visible keyboard focus at 390x844. Regression test verifies reveal/hide retains the entered value and uses a non-submit button. Registration/reset views share the implementation but are not counted as browser-verified.
- 21 focused auth/i18n tests, vue-tsc, temporary-output production build and git diff --check passed.

### Settings affiliate user management (2026-11-28)

- Removed the custom affiliate table outer frame; wrapped section actions, search/batch toolbar and pagination. Added long email wrapping, tabular pagination and shared ghost edit/delete controls.
- Affiliate user selection now matches the existing offline-withdraw picker: side accent for selected identity, 44px clear/search-result controls, wrapping identity text and keyboard focus indication. Search/all-selection/row-selection controls have accessible names. No API or state-handling logic changed.
- SettingsView's 53 tests, vue-tsc, temporary-output Vite build and diff check passed. The settings test environment reports router/locale mock warnings and caught jsdom network errors; passing assertions do not substitute for real integration validation. Populated affiliate UI browser verification remains pending.

### Group locale field and long tooltip browser checkpoint (2026-11-28)

- Served real GroupI18nField and HelpTooltip components with local-only fixture props, actual theme CSS and Chinese translations; no APIs or account data were involved.
- Desktop light: locale menu rendered fully; choosing English displayed the supplied translation and returned focus to the input.
- At 390x844 dark: locale choices fit within the viewport; Escape closed the menu and returned focus to its trigger. A long click-triggered HelpTooltip remained inside the viewport with readable wrapping; Escape dismissed it.
- This closes the isolated component visual gap for these demonstrated states only. In-page clipping/integration and rich tooltip slots still need their own verification. The tooltip close accessible name remains English (`Close`), noted for the localization follow-up.
- Temporary fixture files were removed; theme and viewport restored. No production code changed in this verification pass.

### HelpTooltip localized controls and dismissal (2026-11-28)

- Resolved the English-only close label found in the preceding browser checkpoint. HelpTooltip uses the injected locale for close and icon-only fallback names.
- Clicking close restores trigger focus. Escape from inside the tooltip also restores focus without stealing it when dismissal originates elsewhere. Existing hover/click and outside-click behavior remains covered.
- Five tooltip tests cover locale switching and value-independent focus restoration in addition to placement and interaction. An initial global-i18n import exposed incomplete mocks in seven suites; switched to the standard useI18n injection and installed the locale plugin in the isolated tooltip tests.
- Final full frontend run: 507 files / 4052 tests passed (53.20s). Typecheck, production build to temporary output and diff check passed. These updated labels/focus paths are unit-verified; preceding browser screenshots cover the unchanged geometry.

### Request header JSON tools and protocol editor checkpoint (2026-11-28)

- HeaderOverrideJsonTools now uses shared ghost/primary controls, a named import textarea, expanded/control relationships and wrapping action rows. Closing, applying or cancelling returns focus to the import trigger; Escape closes only this panel.
- Chrome fixture rendered real HeaderOverrideEditor and OpenCodeGoProtocolRulesEditor with local-only values and actual CSS/i18n. Desktop light verified header pairs and expanded import panel. At 390x844 dark, names/values and model/protocol fields stack, removal controls remain reachable and protocol chips/hints wrap. Valid local JSON replaced fixture rows only. No API, account credentials or clipboard operation was used.
- Browser discovery of focus loss after applying JSON prompted the focus fix. Two new tests cover invalid JSON preserving rows, valid import, focus recovery and Escape isolation; three protocol editor tests passed. Final header-tool rerun passed after test cleanup adjustments. Typecheck, temporary-output build and diff check passed.
- Removed fixture files and restored theme/viewport. These are isolated component checks, not authenticated account-dialog integration. ReasoningEffortPolicyFields remains a separate visual gap.

### Reasoning effort mapping responsive layout (2026-11-28)

- Mapping heading and helper text stack above the add action on narrow screens. Mapping scope and source/target pairs now keep fields min-width-safe, with delete actions aligned beside the editable control on mobile; desktop retains the two-column mapping and source-to-target arrow.
- Chrome fixture used local fake values only. At 390x844 dark, mapping controls and validation remain reachable without horizontal page overflow; at 1440x900 desktop layout retains the paired columns. Restored the viewport and closed the temporary tab afterward.
- Component tests now guard the responsive grid and stacked header classes. This is isolated component verification; authenticated group editor integration remains unverified.

### Sidebar collapse handle visibility (2026-11-28)

- The desktop collapse control is now a visibly attached rose tab on the sidebar's outer edge. Expanded state includes the localized “Collapse” label; icon-only collapsed state remains 48px wide. Raised it from the bottom edge and retained a clear keyboard focus ring and reduced-motion behavior.
- Shared AppSidebar tests cover placement, label, theme token pairing and the collapsed width. Browser screenshot verification is pending because the local browser fixture was closed after the prior component check; authenticated sidebar integration was not exercised.

### Shared table viewport sizing (2026-11-28)

- TablePageLayout now derives its desktop scroll viewport from the active rose header height and responsive main-content vertical spacing instead of a stale fixed 64px header assumption.
- Added a focused CSS regression assertion for shell-driven sizing. The table pages share this component across user and admin routes; authenticated, per-route visual review remains outstanding.

### Shared listing controls and table styling (2026-11-28)

- DataTable mobile rows remain a divided list instead of framed cards. Empty states are open, field labels no longer use uppercase letter-spacing, desktop headers use quieter medium text, and body surfaces now follow theme tokens. Row rhythm is slightly tighter without changing sorting, selection, virtualization or actions.
- Pagination controls now use borderless page buttons and a restrained selected state. Mobile previous/next controls have 44px minimum targets; coarse-pointer styles also preserve target sizes for table actions, sorting and selection.
- Select triggers now use a semantic surface, softer line, compact radius and visible keyboard focus; option group labels use normal casing. Auto-refresh menu separators are reduced to a single line while retaining the existing touch-size and focus behavior.
- DataTable, Pagination, Select and AutoRefreshButton focused tests passed (46 tests) after all edits; typecheck, i18n validation and production build passed. The full frontend suite passed earlier in this pass (508 files / 4058 tests, before the pagination, select and auto-refresh styling follow-up). The production build still reports the existing Browserslist, dynamic-import and large-chunk warnings. Authenticated route screenshots remain unverified.

### QQBot integration (2026-11-26)

- `frontend/src/views/auth/QQBotBindView.vue`: one-use email binding confirmation with the token removed from browser history.
- `frontend/src/views/auth/QQBotTransferView.vue`: transfer review and confirmation with explicit recipient and fee.
- `frontend/src/components/admin/QQBotBindings.vue`: existing BaseDialog, accessible confirmation and protected unbinding.
- QQBot overview, setup, groups, activities, bindings and records now have authenticated admin routes. The existing community entry and historical records remain accessible.

### Shared workspace navigation and listing filters (2026-11-28)

- The sidebar collapse control now attaches to the lower outside edge instead
  of floating above the footer. Its 52px handle remains labeled while expanded,
  shifts with the 256px/72px sidebar widths and respects mobile safe-area
  insets; footer spacing reserves room for it.
- Shared listing filter toolbars place search/filter controls and actions on a
  common row when desktop width allows, wrap rather than compressing fields,
  and return to a stacked layout below 768px. This is shared by routed user and
  admin pages; no filtering behavior changed.
- AppSidebar and TablePageLayout focused tests passed (25 tests). TypeScript
  checking and a Vite production build to `/tmp/aivoza-workspace-build-20261128`
  passed. Build still reports existing Browserslist, dynamic-import and large
  chunk advisories. Browser visual verification of the new edge position and
  representative authenticated route toolbars remains pending.

### Risk-control runtime density (2026-11-28)

- Replaced the worker runtime's four filled statistic tiles with a semantic,
  compact definition list. Worker slots now read as a wrapping status list
  instead of individual bordered boxes; a visible legend explains active, idle
  and disabled states, while each slot exposes its state to assistive tech.
- Status values, queue calculations, polling and moderation behavior are
  unchanged. The 11 RiskControlView tests and frontend typecheck passed.
  Authenticated browser screenshots for this route remain unverified.

### Shared table row actions (2026-11-28)

- Scoped compact horizontal action controls to DataTable desktop action cells
  and mobile-card action regions. Multiple actions can wrap instead of stacking
  icon-over-label controls; coarse-pointer devices retain 44px hit targets.
- No action visibility, labels or handlers changed. TablePageLayout and group
  action tests passed (13 tests). Browser visual verification remains pending.

### Channel group selection density (2026-11-28)

- Replaced nested gray/bordered group chips in the channel editor with an open,
  scrollable option list. Platform and group options use selected surfaces,
  visible focus and larger checkboxes; long group names wrap. Coarse-pointer
  devices retain 44px option targets. Cross-channel unavailable groups remain
  disabled.
- Selection and save behavior are unchanged. Channel editor pricing/model-sync/
  web-search tests passed (17 tests) and frontend typechecking passed. Browser
  visual verification of the channel dialog remains pending.

### User-management menu consistency (2026-11-28)

- Filter settings, column settings, usage sorting and row-action popups now use
  a shared theme-token surface, subtle separator, smaller corners and no heavy
  shadow. Options wrap long labels, preserve semantic destructive color and
  provide keyboard focus plus 44px coarse-pointer targets.
- Settings and row-action triggers expose expanded state. Existing filtering,
  sorting, action visibility and handlers are unchanged. All 13 UsersView tests
  passed, including two new menu regressions; targeted diff check passed.
- Browser visual verification of these popups remains outstanding.

### User action popup anchoring and keyboard access (2026-11-28)

- Replaced mouse-coordinate placement and hardcoded height with the shared
  viewport-aware positioning helper. Keyboard clicks now anchor to the row
  button; short viewports open upward with bounded internal scrolling.
- Opening focuses the first action, Escape restores trigger focus, focus leaving
  the popup dismisses it, and resizing closes an open popup without stealing
  focus when already closed. Existing row actions and permissions are preserved.
- UsersView and floating-panel tests passed (19 tests), covering keyboard origin,
  Escape, focus departure and a 320px viewport. Typecheck and targeted diff check
  passed. These are DOM/geometry tests, not browser screenshot verification.

### Subscription management controls and selected-user list (2026-11-28)

- Replaced the framed bulk-action box with a divided toolbar. Search results
  and column settings now use theme surfaces without heavy shadows, wrapping
  labels, visible keyboard focus and 44px coarse-pointer targets. Column choices
  expose their selected state and the trigger exposes expansion.
- Batch assignment uses an open divided list instead of repeated gray cards.
  Long email addresses wrap and removal actions have 44px targets. The user
  search field has an associated label and its clear action an accessible name.
- Both subscription suites passed (11 tests), including batch eligibility,
  partial failure/retry, user links and column-state regression. Typecheck and
  targeted diff check passed. Browser visual verification remains outstanding.

### Request history and group column controls (2026-11-28)

- Column settings in request history and group management share the lightweight
  menu surface used by user management: no heavy shadow, wrapping options,
  non-shrinking check icons, visible focus and 44px coarse-pointer targets.
- Icon-only triggers expose labels and expanded state; each option exposes its
  selected state without changing saved column preferences or filtering logic.
- Both suites passed (22 tests), including selected-state regressions. Frontend
  typecheck and targeted diff check passed. The local browser is at the login
  screen; authenticated browser visual verification remains outstanding.

### Account tools and proxy inline controls (2026-11-28)

- Account auto-refresh, account tools and proxy copy-format panels now use the
  same lightweight workspace menu surface. Account tool scrolling is bounded on
  the outer panel, removing extra inset padding from its viewport height budget.
- Account icon-only toolbar actions have accessible names and panel links.
  Proxy copy, format and password controls have consistent 28px desktop targets,
  44px coarse-pointer targets, focus rings and explicit password visibility state.
- Five targeted suites passed (39 tests), frontend typecheck and Vite production
  build passed. Build output went to /tmp/aivoza-style-build, not the served
  backend assets. Targeted diff check passed. Existing test mock warnings and
  build chunk-size warnings remain; these runs do not prove browser appearance.

### Group and channel editor help and account selection (2026-11-28)

- Replaced all 12 duplicate dark hover-only help bubbles in group creation and
  editing with HelpTooltip. All translation keys and exclusive-group examples
  remain. The shared component uses a flat theme surface, keyboard focus,
  viewport positioning and coarse-pointer targets rather than a heavy shadow.
- Account search results in group routing and channel rules use the shared
  workspace option surface. Group routing selections wrap long names and have
  named, consistent removal controls in both create and edit forms.
- All ten group/channel/help test suites passed (53 tests), including tooltip
  placement, language changes, group duplication and channel pricing. Typecheck
  and targeted diff check passed. Browser visual verification remains pending.

### Shared subscription, version and picker surfaces (2026-11-28)

- Subscription progress, version details, date filtering and proxy selection
  now use flat theme surfaces with consistent small corners and subtle borders.
  Removed heavy shadows and the framed unlimited-subscription badge. Subscription
  names wrap independently of expiry text, and the all-plans link has a 44px
  target and keyboard focus. Reduced-motion preference disables popup animation.
- Version details have bounded scrolling and the refresh icon uses the shared
  button style. Update and rollback operations were not changed.
- Seven targeted suites passed (22 tests) after allowing the subscription close
  transition to finish in its new regression test. Typecheck and targeted diff
  check passed. These are component checks, not authenticated browser validation.

### Shared component browser spot check (2026-11-28)

- Loaded the actual DateRangePicker, ProxySelector and HelpTooltip with the
  application styles, Pinia and Chinese locale in a temporary local fixture.
- Checked the date popup at desktop and 390x844, then the proxy popup and long
  help text in dark mode at 390x844. No visible horizontal clipping; Escape
  dismissed the date and proxy panels. No browser console errors were recorded.
- This was an isolated component check, not authenticated admin route coverage.
  No account, proxy or database settings were changed. Removed all three fixture
  files, closed the temporary tab and reset the browser viewport afterwards.

### Account actions and group override selectors (2026-11-28)

- Account row actions and user API key group selection now use the shared flat
  workspace menu surface rather than shadows and rings. Account actions wrap
  translated labels, retain visible keyboard focus, and use 36px desktop / 44px
  coarse-pointer targets. Key group choices expose their selected state.
- Rate multiplier and RPM override user searches use the same menu surface.
  Results separate identity and email into stacked lines with a non-shrinking
  user ID, rather than competing for a single narrow line.
- Nine targeted suites passed (57 tests), including menu positioning, shadow
  account action permissions, key loading/focus, override edits and request
  ordering. Typecheck and diff check passed. This batch still needs authenticated
  browser visual verification; tests do not establish full-page coverage.

### Usage search and model manifest selectors (2026-11-28)

- User, API key and account search in UsageFilters now use shared flat menus.
  Names wrap while IDs remain visible; clear actions use the shared icon button
  and localized labels. Inputs have accessible names and space for clear icons.
- Codex model manifest account results use the same menu and option treatments;
  selected tags have smaller corners without changing selection behavior.
- Both suites passed (12 tests), including new key/account selection and clear
  regressions, deleted-user ordering, stale search handling, and manifest account
  selection/removal. Typecheck and diff check passed. Browser visual validation
  of these authenticated views is still outstanding.

### Model whitelist selection layout (2026-11-28)

- Separated selected model tags from the explicit picker button, removing the
  nested framed container and click-only div trigger. Long model IDs wrap; tag
  removal and copy controls use shared icon buttons. Quick actions use ghost
  buttons instead of differently colored outlined boxes.
- The popup uses the shared flat menu. Opening focuses search; Escape returns
  focus to the trigger, and outside clicks dismiss it. Model options expose
  pressed state. Custom entry remains separate and has an accessible name.
- All 43 selector tests passed, including new focus/selection-state coverage,
  upstream sync, conflict validation, custom entry and independent copying.
  Corrected the test helper to match model IDs exactly and used a current catalog
  entry in the focus regression. Typecheck and diff check passed. Browser layout
  verification of the updated picker is still pending.

### Login agreement and verification surfaces (2026-11-28)

- Login and step-up verification use the same flat theme panel, smaller icon
  treatment and responsive six-column OTP input grid. Each digit has a label;
  verification/submission logic is unchanged.
- The agreement prompt uses shared action buttons and a plain document list
  instead of nested framed cards. Long titles wrap. A viewport-bounded flex
  panel gives the document list its own scroll area and keeps footer actions
  separate. Consent requirements, links and dialog management remain unchanged.
- Three suites passed (four tests): pasted OTP submission, pending step-up
  controls, verification errors, and agreement focus trapping/Escape rejection.
  Typecheck and diff check passed. Real narrow-screen rendering remains to verify.

### Check-in and table detail popovers (2026-11-28)

- Check-in quick choices and exclusive-group choices now use workspace menu
  surfaces/options without heavy shadows. Check-in action icons no longer sit
  inside separate colored boxes; the page link shares option sizing and focus.
  Reduced-motion preference disables the check-in menu transition.
- Supported model pricing bubbles use the theme surface without a large shadow.
  Model names and exclusive-group names wrap; platform color distinctions remain.
- Three suites passed (20 tests), covering check-in shortcut flows, group
  replacement/focus and user/admin price display. Typecheck and diff check passed.
  No real check-in or account operation was performed. Visual browser checks
  for these changed surfaces remain outstanding.

### Upload and archive controls; build checkpoint (2026-11-28)

- ImageUpload uses a thin empty-preview outline and unframed populated preview.
  Controls wrap, removal uses a ghost action, and file input remains keyboard
  reachable through sr-only styling with visible label focus. Errors expose an
  alert and invalid state; long hints wrap.
- Monthly archive date options use the workspace surface, bounded scrolling,
  a sticky completion row and 44px day targets. Retention behavior is unchanged.
- Image upload and backup suites passed (16 tests), typecheck and diff check
  passed. No real file upload or backup mutation was performed.
- A production Vite build started before these two edits passed in 16.14s,
  confirming the preceding shared-component batches compile together. Output
  was /tmp/aivoza-style-build. Existing chunk-size, mixed-import, Node shell and
  stale Browserslist warnings remain. This is not all-route visual verification.

### User key and usage menu parity (2026-11-28)

- User key and usage column controls now match the admin workspace menus, with
  named triggers, expanded state, linked panels and pressed option states. Key
  toolbar actions wrap and use the same grid icon as usage column settings.
- Key group selection uses the flat surface and shared search input, with a
  bounded scrolling result list and selected option semantics. Removed large
  shadow/ring, extra inset padding, per-row borders and entrance animation.
- Both view suites passed (44 tests), including key one-time visibility,
  selection/bulk operations, filters and column preferences. Typecheck and diff
  check passed. Existing missing-router-injection warnings remain in the key
  suite. Browser visual checks for these changes remain outstanding.

### Model picker and auth browser follow-up (2026-11-28)

- A temporary local fixture rendered the real components with application CSS,
  Pinia and Chinese translations. At 390x844, selected long model IDs wrapped,
  the model list remained within width, opening focused search, and Escape
  dismissed it. The image-upload preview and controls were also visible.
- At 320x568, the OTP panel showed all six inputs and its cancel action. The
  agreement panel in dark mode wrapped a long document title and kept both
  footer actions visible. Its desktop dark layout was checked as well; Escape
  returned focus to the preview opener. No code or consent was submitted.
- The initial fixture lacked its named legal-document route; adding that route
  resolved the preview load error. No further console errors were recorded.
  Removed all fixture files, closed the temporary tab and reset the viewport.
  These checks establish isolated component appearance, not authenticated route
  integration or every theme/state combination.

### Batch image task details and popovers (2026-11-28)

- Task detail metrics now form an open two/four-column strip. Removed the
  redundant detail-table frame, empty-state outline and result badge rings,
  retaining row separators and status colors.
- Retry/delete options use workspace menus; prompt preview uses the theme
  surface without heavy shadow and a shared copy action. Long unbroken prompt
  text wraps inside a bounded scrolling area. Preview icon controls have names.
- Removed legacy focus suppression on prompt triggers and row actions, replacing
  it with theme focus outlines. Typecheck and diff check passed. Two existing
  access-lookup tests passed; these cover eligibility lookup retry/cache only,
  not task-detail interactions or rendering. No generation, retry or deletion
  was executed, and authenticated browser visual validation remains pending.

### Account usage explanations and wallet surface (2026-11-28)

- Replaced the Antigravity eligibility and Gemini quota policy hover-only dark
  bubbles with click-mode HelpTooltip. They now use themed, viewport-positioned
  surfaces outside table clipping; the Gemini documentation link remains
  available inside the popup. Warning icon and all policy copy are preserved.
- Header wallet details use a smaller corner/gap and no heavy shadow, keeping
  the existing available/frozen/total display and dismissal behavior.
- Three suites passed (111 tests), including expanded Gemini policy content,
  account quota behavior and wallet interactions. Typecheck and diff check passed.
  The expected mocked 401 log remains in the quota recovery test. Browser visual
  verification of these specific states is still pending.

### Account status, cache details and group overflow (2026-11-28)

- Account errors, 429/529 recovery times and model quota status details now use
  themed click-mode HelpTooltip surfaces instead of dark hover-only bubbles.
  Cache token breakdown uses the same component outside the summary layout.
  Status colors, model aliases, countdowns and token values are preserved.
- Account group overflow uses the workspace menu surface, viewport-aware width
  and height, resize/scroll positioning, named controls and Escape/close focus
  restoration. Removed the heavy shadow, scale animation and full-page overlay.
- Four focused suites passed (21 tests). New checks cover detail activation,
  dismissal, focus return, narrow viewport sizing and disappearing overflow.
  Fixed test setup to preserve createI18n, stub transitions and mock window
  dimensions. Typecheck and diff check passed; mocked countdown locale warnings
  remain. Authenticated browser visual verification of these states is pending.

### Usage row controls and admin switches (2026-11-28)

- Request and upstream-request copy actions now share button size, theme and
  accessible labels. Removed the remaining heavy shadow from both usage-detail
  surfaces while retaining token/cost rendering and positioning behavior.
- Missing Gemini AI Studio OAuth configuration is explained inline below its
  option instead of in a hover-only warning bubble, including on touch screens.
- Account scheduling and payment-plan sale controls now use the existing shared
  Toggle, including the plan editor. Preserved update handlers and the account
  pending-request guard; account switches now expose names and checked state.
- Six related suites passed (110 tests), including the added editor switch
  interaction check. Typecheck and diff check passed. These tests cover behavior,
  not browser layout or row-height visual acceptance, which remain pending.

### Account controls browser follow-up (2026-11-28)

- Inspected real summary, status, group and Toggle components with disposable
  in-memory data in Chrome: desktop light, 390x844 light group overflow and
  dark cache breakdown, and 320x568 dark error details. Long group names wrapped
  inside the bounded menu; the error and cache text remained readable.
- Found flex stretch made the last group badge taller beside the overflow
  button. Centered both badge rows; browser measurements now show all three
  visible badges at 22px. Kept short status labels on one line, while retaining
  wrapping recovery explanations. At the narrow viewport the fixture table
  scrolls internally and document scrollWidth equals clientWidth (312px).
- Initial preview fixture typing was corrected before inspection. Removed
  fixture files, closed its tab and reset the viewport. Three related suites
  passed (16 tests), plus diff check. This is component-level visual evidence;
  authenticated admin route coverage and real DataTable row heights are still
  pending, because the local application remains at the login page.

### Shared pagination and empty states (2026-11-28)

- Mobile pagination uses the same quiet ghost actions as desktop. Added
  accessible names for page size and jump fields and explicit button types,
  so pagination inside forms does not submit the surrounding form.
- Empty results now display a single disabled page instead of page 1 of 0.
  EmptyState honors the supplied message when no title is given, omits an
  empty description and uses a non-submit action button.
- Three suites passed (32 tests), including zero-result pagination, jump
  handling, message precedence and action emission. Typecheck and diff check
  passed. Full Vite build succeeded in 16.33 seconds to /tmp/aivoza-style-build;
  existing chunk-size, mixed-import and browser-data warnings remain. No
  deployment was performed; this does not establish all-route visual coverage.

### Image studio panel consistency (2026-11-28)

- Added explicit studio dialog/menu surface classes using existing rose theme
  tokens, thin boundaries and no heavy shadows. Applied them to settings,
  size selection, both collection dialogs, confirmation, history and image
  context menu surfaces. Content and action handlers remain unchanged.
- Settings data operations now use open divided sections rather than nested
  bordered cards; destructive action colors and confirmation remain intact.
- Image studio TypeScript/project build and Vite production build passed,
  writing to /tmp/aivoza-studio-style-build. Diff check passed. Build emitted
  existing browser-data/chunk warnings; npm also warned about its installed
  Node version compatibility but completed successfully. No data operation or
  deployment occurred. These studio surfaces still require browser inspection.

### Image studio tooltip and context-menu bounds (2026-11-28)

- Shared viewport tooltips now use a flat theme surface, bounded wrapping text,
  vertical clamping and Escape dismissal. Removed the dark bubble and arrow;
  existing global modal-dismiss behavior remains.
- Image context actions have 44px minimum height and wider text space; menu
  coordinates clamp against every viewport edge with bounded vertical scrolling.
  Escape now dismisses this menu. Copy/download/edit handlers were not changed.
- Tooltip and select suites passed (3 tests), including viewport clamping,
  dismissal/reopening and existing select keyboard handling. Corrected the
  DOMRectList test mock to pass TypeScript project compilation. Diff check
  passed. Context-menu placement still needs browser verification; no image
  generation, copy, download or edit action was executed in this batch.

### Studio detail lists and composer menus (2026-11-28)

- Raw image links use divided rows instead of bordered shadow cards. Both raw
  detail dialogs use the shared studio surface, dynamic viewport height and
  wrapping header controls. Close/copy icon actions expose accessible names.
- Added shared quiet actions with 36px desktop and 44px coarse-pointer targets.
  Image-reference and mobile-upload menus now use the shared flat menu surface.
  Image references are bounded by their input container; upload menu text has
  more horizontal space. Existing image and clipboard operations are unchanged.
- TypeScript project compilation, Vite build to the temporary studio output
  directory and diff check passed. Browser-data and chunk-size warnings remain.
  Browser checks for these detail states and complete-page integration remain
  pending; no clipboard, image generation or upload operation was performed.

### Full component regression pass (2026-11-28)

- Ran the complete frontend Vitest suite: 511 files / 4088 tests, with 510
  files and 4087 tests passing initially. The only failure was a bulk account
  editor test still selecting the former div-based model picker trigger.
  Updated it to the actual named test trigger; retained its Gemini inclusion
  and GPT exclusion assertions. All 67 tests in that file passed on rerun.
  Full-run log: /tmp/aivoza-frontend-regression.log (records the initial failure).
- Ran the entire image-studio Vitest suite: all 41 files / 602 tests passed.
  Log: /tmp/aivoza-studio-regression.log. Diff check passed. Expected mocked
  error logs and existing environment warnings were not treated as failures.
- These results establish the checked-in test suite's behavior coverage, not
  full manual visual acceptance, authenticated route coverage, production
  integration, or a deployment. The overall design goal remains unfinished.

### Studio nested detail keyboard behavior (2026-11-28)

- Raw-link and raw-response dialogs now register their own Escape handlers,
  preserving the parent detail view on the first Escape. Added scoped modal
  focus handling with initial focus, Tab cycling, outside-focus containment and
  opener restoration. The helper respects the active dialog stack.
- Four focused tests passed, covering the new focus/Escape behavior and shared
  tooltip dismissal. TypeScript project compilation and diff check passed.
  These hook tests are not full DetailModal browser tests.
- Rechecked local listeners: frontend 13001 and backends 8081/18082 are running.
  Existing verification documents identify 18082 as isolated QA but do not
  provide current credentials. Requested the intended test environment/login;
  no password, permission, data or proxy configuration was changed.

### Studio confirmation interaction (2026-11-28)

- Confirmation surfaces now declare their modal role/name and use the shared
  focus helper. Default dialogs begin at the cancel control; actions have
  explicit non-submit button types. Scroll locking permits scrolling within
  the confirmation itself so long content is not trapped on touch devices.
- Four focused tests passed: confirmation initial focus, pending-action guards,
  focus cycling/restoration and nested Escape behavior. TypeScript project
  compilation and diff check passed. Pending async confirmation still disables
  repeat submission and prevents Escape dismissal. No real destructive action
  was performed; browser visual verification remains pending.

### Authenticated usage layout alignment (2026-11-28)

- Confirmed the existing local Chrome session is authenticated. Removed the
  temporary studio visual-check entry files and stopped its preview server.
- Admin usage now uses the user's compact time toolbar and an open detail
  section. Shared model, group, endpoint and token trend panels use open
  surfaces with theme-token separators instead of nested cards on both sides.
- Both usage-view test suites passed (27 tests). Inspected the authenticated
  admin usage page in light and dark themes, then restored light mode. The
  current account has no usage data, so populated charts, narrow viewports
  and every other route are not established by this visual check.

### Shared analysis controls and group disclosure (2026-11-28)

- Analysis switches now use transparent underline controls with explicit focus
  outlines rather than bordered pill groups. Checked their rendered appearance
  on the authenticated local admin usage page without generating fixture data.
- Group breakdown rows now expose focusable disclosure buttons and a named
  scrollable table region, consistent with model and endpoint distributions.
- Extended disclosure regression coverage to groups. This exposed stale async
  responses overwriting the selected group; a request sequence now prevents
  older success, failure or loading completion from replacing current state.
- All four chart suites passed (19 tests) and frontend typecheck passed.
  Populated group data was covered by component tests, not the empty local
  account's browser view. Full-project visual acceptance remains incomplete.

### Group list action layout (2026-11-28)

- Authenticated desktop inspection showed the fixed action column obscuring
  usage/status data. Kept Edit visible and moved secondary actions to a named
  More disclosure, preserving their existing handlers and simple-mode guards.
  Filters now share a full-width wrapping row with separate trailing actions.
- Added a reusable body-mounted action surface with viewport-aware bounds,
  enabled-action initial focus, Escape/selection focus return and outside,
  scroll and resize dismissal. Confirmed the populated local default-group
  row and opening/closing its action surface without executing mutations.
- Five suites passed (27 tests), including duplicate-in-flight guards, column
  settings and new action-surface interaction checks. Frontend typecheck and
  diff check passed. Existing jsdom network warnings remain in group suites.
  Mobile/dark group layouts and remaining administration routes need review.

### Administration action and table surfaces (2026-11-28)

- User and subscription row actions now use shared ghost-button sizing and
  horizontal icon/text layout. Announcement icon actions use shared icon
  targets and explicit accessible labels. All changed actions declare their
  non-submit type; existing handlers, conditional guards and danger colors
  remain intact.
- Removed the outer card/background from shared TablePageLayout while keeping
  table header, data-row and sticky-cell surfaces. Authenticated user-list
  inspection confirmed unused table space blends into the page; announcement
  empty state also renders correctly. No account or announcement was changed.
- User/subscription suites passed (27 tests), shared layout suite passed
  (4 tests), and frontend typecheck passed. Populated announcement/subscription
  rows and mobile/dark states remain outside this browser verification.

### Remaining core table action normalization (2026-11-28)

- Accounts, proxies, channels, promo codes and redeem-code row actions now
  use shared ghost-button sizing. Promo icon actions have explicit names and
  non-submit types; delete actions retain danger colors and existing guards.
- Six relevant suites passed (46 tests), frontend typecheck and Vite build
  to /tmp/aivoza-style-build passed, and diff check passed. Proxy test mocks
  still emit missing-interface/attribute warnings; builds retain existing
  browser-data and chunk warnings.
- Authenticated proxy management was inspected with its current empty table
  and existing Mihomo summary. No proxy tests, imports or configuration writes
  were executed in the browser. Populated rows and mobile/dark checks remain
  required before claiming full visual coverage.

### Channel operations information order (2026-11-28)

- Moved operational metrics, model details and account membership ahead of
  setup forms. On wide screens, key onboarding and supplier/upstream setup
  share two open columns; narrow screens use one column in the same DOM order.
  Existing provider-management disclosure remains available after these areas.
  Page heading/body now use shared semantic text colors.
- Three existing tests passed for catalog loading, upstream creation and
  revision-safe membership assignment. Frontend typecheck passed. Authenticated
  browser inspection confirmed the no-channel state; the current local catalog
  has no channels, so populated responsive layout is not visually verified.
  No channel, supplier, account or billing data was created or changed.

### QQ community configuration layout (2026-11-28)

- Application connection and group rewards now occupy two open columns at
  wide widths and stack on small screens. Reward inputs share a consistent
  grid; each form's save action follows all of its fields instead of appearing
  before activity rewards. Existing application and reward saves stay separate.
- Application/check-in switches use the shared Toggle with explicit names.
  Authenticated desktop inspection confirmed the real stored configuration
  renders in this layout; no secret, reward or group setting was saved.
- Existing secret-preservation, validation and reward-save tests passed and
  typecheck passed. Mobile/dark layouts and populated reward history still
  require browser verification. Full-project acceptance remains incomplete.

### Profit operations hierarchy (2026-11-28)

- Moved summary metrics before discovery/member lists, and placed upstream
  configuration after analytical content. Query controls remain visible;
  preset actions use compact ghost buttons. Analysis sections and methodology
  now use open surfaces with separators rather than repeated cards.
- Profit and provider suites passed (43 tests), frontend typecheck passed,
  and diff check passed. Authenticated desktop inspection confirmed filter
  and configuration layout. The local profit query failed on initial load
  and manual refresh; no zero-data success was substituted. This runtime
  failure and populated-summary visual verification remain unresolved.

### Priority scheduling configuration controls (2026-11-28)

- Replaced configuration checkboxes with named shared switches and open
  settings rows. Optional legacy values retain their established defaults.
  Switching does not save until the form is submitted.
- Four priority suites passed (36 tests), including legacy defaults and
  deliberate switch submission; frontend typecheck passed.
- Actual authenticated page still fails to read configuration. Profit logs
  confirm a 404 on its snapshot route; the running backend binary predates
  the source route changes. Backend alignment and populated visual checks
  remain outstanding. No production or persisted settings were changed.
- Distinguished the admin document editor as Document Management while
  retaining the fixed Help Documents reader link. Both routes remain intact.

### Lottery administration information layout (2026-11-28)

- Rebalanced pool selection and prize detail columns; stack below xl to
  avoid a narrow prize editor. Prize weight, probability and stock use
  aligned definition columns. Icon actions use named shared ghost buttons.
- Replaced the records selector with visible underline controls. Six tests
  passed, including records switching without configuration writes; frontend
  typecheck passed. Actual existing four-prize pool inspected in Chrome and
  ledger switch verified. No fixtures or saved settings were created.
- Responsive/dark lottery states remain unverified. Current backend source
  builds successfully to /tmp/aivoza-ui-review-server, but the running local
  backend was not replaced because its configuration source is not yet
  established. Profit and priority runtime verification remains outstanding.

### Check-in administration hierarchy and responsive follow-up (2026-11-28)

- Check-in statistics and records now precede the full configuration form.
  All configuration remains expanded. Record filters use a bounded compact
  grid, loading-disabled actions and a keyboard-focusable table region.
- Five existing check-in tests and frontend typecheck passed. Actual stored
  configuration and empty records inspected in Chrome. At 390px both filter
  fields measured 350px wide, inside the viewport; document width was 382px.
  Populated records still need live verification; no reward setting saved.
- Lottery desktop dark theme checked and restored to light. At 390px the
  document width measured 382px without horizontal overflow. The browser's
  narrow screenshot was scaled unexpectedly, so this is geometry evidence,
  not a complete mobile visual approval. Temporary viewport was reset.

- Overlay inventory addition: `frontend/src/components/common/RowActions.vue`
  is the 89th shared overlay surface. Group-list desktop opening/dismissal
  and mounted focus/selection tests passed in the earlier action-layout pass;
  mobile and dark menu appearance remain unverified. Inventory coverage does
  not establish completion of visual acceptance.

### Settings navigation visibility (2026-11-28)

- Desktop settings categories wrap instead of hiding late categories behind
  horizontal scrolling. The separate save action remains visible. Small
  screens keep a single scrolling row with a thin scrollbar and an explicit
  keyboard focus outline.
- Authenticated desktop inspection confirmed all ten categories visible.
  Home/End keyboard navigation reached Backup and returned to General.
  At 390px the selected Backup tab stayed inside the navigation bounds and
  document width was 382px. Viewport restored; no configuration was saved.
- Settings regression suite passed (53 tests) and diff check passed. This
  verifies navigation layout, not every settings panel or external service.

### Risk key health and group ordering (2026-11-28)

- Risk key health now uses open divided rows instead of nested framed cards;
  pending deletion and errors retain distinct cues. Actions have accessible
  names, expansion reports state, and row status/actions can wrap.
- Group ordering uses divided rows, wrapping names and explicit move controls
  alongside a drag handle. Reordering is local until Save; controls and drag
  are disabled during submission. Mounted tests verify boundary controls,
  no premature mutation and the exact reordered save payload.
- Three suites passed (24 tests), frontend typecheck passed. Chrome verified
  the actual single-group dialog and disabled boundaries; cancelled without
  saving. Multi-group browser sorting and risk key populated visual checks
  remain outstanding. Test output included existing mock-network warnings.

### Payment revenue readability (2026-11-28)

- Revenue series retain separate currency labels and no longer layer filled
  areas when multiple currencies exist. Order count uses a dashed line,
  independent integer axis and zero baseline. A named, keyboard-scrollable
  daily table provides exact currency amounts and counts below the chart.
- Nineteen chart/currency/locale tests and frontend typecheck passed. Tests
  verify separate series, missing-currency zero values, count axis styling,
  table rows and stale-detail hiding while loading.
- The actual local payment route redirected to the admin dashboard under
  the payment-disabled guard. No setting was changed to bypass it. Populated
  payment dashboard browser verification remains outstanding.

### Shared row action focus and wrapping (2026-11-28)

- Opening and restoring action focus now prevent browser scrolling; after
  the DOM flush, a closed/unmounted control cannot attach new listeners.
  Long action labels wrap while icons retain their size.
- Six menu and positioning tests passed, including panel-local scrolling
  versus surrounding-page dismissal. Narrow browser observation reached an
  open group menu, but a later unexpected route change prevented reliable
  geometry and Escape verification. The viewport was restored. This does
  not establish mobile or dark menu acceptance; recheck remains required.

### Broadcast editor and task surface (2026-11-28)

- Removed the outer task-list card and normalized icon actions with explicit
  accessible names. Language and delivery controls use underline selection.
  The wider editor gives content and preview equal desktop columns, with a
  separator and stacked preview below the desktop breakpoint.
- Associated 18 input/select/textarea labels with stable IDs. Actual desktop
  editor inspected and cancelled; at 390px the form measured 334px wide and
  no field extended outside the viewport. No mail, test send or task creation
  was executed. Restored viewport. Typecheck and diff check passed.
- Populated task/failure lists and dark editor remain unverified.

### Affiliate and profile surfaces (2026-11-28)

- Affiliate metrics and invitation instructions now use open sections;
  invitees have mobile reading rows and a named desktop table region.
  Platform rebate amounts retain a literal dollar symbol in both locales.
  Actual empty affiliate page verified, with no transfer executed.
- Profile overview, source hints and settings use dividers rather than nested
  cards. Password settings sit beside a stacked 2FA/Passkey column; mobile
  stacks all sections. QQ binding actions use primary/ghost hierarchy and
  semantic state colors without boxed status panels.
- Actual desktop profile inspected; at 390px the security grid was 350px,
  document width/scroll width both 382px, and no input/button overflowed.
  Viewport restored. No credentials, bindings or profile data were changed.
- Populated affiliate rows, enabled security states, QQ binding states and
  dark profile still need browser verification; local security features are
  disabled. Component tests exercise these functional paths separately.
- Fourteen targeted suites passed (83 tests), frontend typecheck and diff
  checks passed. Existing mock-network warnings remain in the test output.

### Registration protection organization (2026-11-28)

- Grouped the twelve thresholds into signup quotas, failed attempts/blocks,
  and source observation using open fieldsets. Replaced the native checkbox
  with the shared named switch; changes remain draft until explicit Save.
  Records use a keyboard-accessible scroll region and lighter detail actions.
- Actual local settings verified on desktop; at 390px all twelve fields fit
  within the viewport (document width and scroll width both 382px). Restored
  the viewport without changing protection settings. Populated record and
  dark-theme browser checks remain outstanding.
- Five view tests and frontend typecheck passed. The save test now operates
  the real switch and verifies no premature update and the unchanged payload.

### Operations notification and settings follow-up (2026-11-28)

- OpsEmailNotificationCard report schedules now use named shared switches
  and separate labeled schedule inputs; numeric controls and severity have
  accessible names. Saving locks the editor and prevents repeat submission.
  This component has no current production import, so it is not counted as
  a visually verified live surface.
- The actual OpsSettingsDialog now associates collection, recipient and
  threshold labels with their inputs and names the severity selector.
  Four metric thresholds use two desktop columns rather than four full-width
  rows. Actual desktop modal verified and cancelled without saving or sending
  mail. Narrow/dark and advanced-settings browser checks remain outstanding.
- Targeted editor/loading tests and frontend typecheck passed. Tests verify
  report changes stay local until Save and controls lock during the request.

### Alert event filters (2026-11-28)

- Actual alert-event filters now show named time, severity, status and email
  fields, with a compact shared refresh icon. The layout uses four desktop
  fields and two mobile columns. The event scroller is keyboard accessible;
  silence/history selectors have names and silence selection locks during
  its pending action.
- Actual empty alert section inspected in light theme and its filter row in
  dark theme. At 390px document/scroll widths were both 382px and the time
  selector fit its column. Restored original light theme and viewport.
  Populated rows/detail actions remain unverified in the live empty dataset.
- Pagination/keyboard tests and frontend typecheck passed; no alert was
  resolved or silenced during browser review.

### Full frontend regression and populated audit review (2026-11-28)

- Full frontend Vitest run passed: 514 files, 4103 tests, in 48.25 seconds.
  Vite production build succeeded in 37.63 seconds to /tmp/aivoza-style-build.
  Existing large-chunk and outdated Browserslist warnings remain. These
  results establish regression/build evidence, not all-route visual approval.
- Inspected the actual populated audit list (91 records) and its first detail
  on desktop. At 390px the detail dialog and document had equal scroll/client
  widths of 390px; no record was deleted or modified. Viewport restored.
  Added accessible names to the four audit filter selectors after this review.
  Dark audit and other populated detail variants remain outstanding.

### Sidebar edge alignment correction (2026-11-28)

- Replaced the bottom floating text tab with a compact icon handle centered
  on the sidebar edge, eight pixels below the actual header height token.
  It follows both expanded and collapsed widths, keeps its accessible name,
  tooltip, focus ring and reduced-motion behavior, and gives coarse pointers
  a 44px target. Footer no longer reserves 72px for the old control.
- Actual expanded/collapsed desktop screenshots verified. At 1100px the
  header bottom was 141px and handle top 149px; its center aligned with the
  sidebar edge at 256px. Original expanded state and viewport restored.
  Sidebar component checks passed; no navigation or feature visibility logic
  was changed. Mobile keeps its existing menu control.

### Backup settings follow-up (2026-11-28)

- Storage and schedule switches now use shared controls, with separate names
  for backup/image path style and state-dependent enabled labels. Storage,
  retention and manual expiry inputs have accessible names. Retention preview
  uses a small accent line instead of a gray card; record actions stay on one
  line and the table scroll region accepts keyboard focus.
- Actual local backup settings inspected; corrected a wrapping header that
  separated the image-storage switch from its title. At 390px document and
  scroll width were both 382px with zero overflowing fields/buttons. Restored
  viewport. No storage test, backup, restore, deletion or save executed.
- Eleven backup tests and frontend typecheck passed. Populated backup records,
  archive preview and dark visual states remain outstanding.

### Ticket workspace follow-up (2026-11-28)

- Removed duplicate create actions from both empty panels, leaving the shared
  toolbar as the single primary entry. Creation cancel uses the ghost style.
- Actual user empty state and creation form inspected; at 390px document and
  scroll widths both measured 390px. Actual admin empty queue inspected in
  dark theme. Restored desktop viewport and light theme, cancelled the blank
  form without submission. Browser confirmed one create button after the edit.
- All 11 ticket component tests and diff check passed. Populated conversation
  browser coverage remains outstanding because the local ticket list is empty.

### Channel status toolbar follow-up (2026-11-28)

- Active V1 toolbar now separates period selection from refresh/status, using
  open underline buttons and shared refresh styling. Period controls expose
  their pressed state and a localized group name; removed perpetual dot pulse.
- Detail table has a named keyboard-accessible scroll region, readable minimum
  width, tabular numbers and wrapping model names; close uses ghost styling.
- Actual local V1 empty view verified at desktop and 390px, with mobile light
  and dark screenshots. Period changed to 15 days and restored to 7 days.
  Document and scroll width both 390px; restored desktop/light theme.
  Populated channel/detail visuals remain unverified; no monitors were added.
- Twelve request/detail/refresh tests and frontend typecheck passed.

### Admin monitor header and filters (2026-11-28)

- Removed the large title card, colored title tile and nested version capsules.
  Version choices now use named pressed buttons with the shared underline
  treatment. Filters form a responsive grid, with search above two selectors
  on mobile; selectors/search have names and refresh uses the shared icon size.
- Actual local V1 management view inspected on desktop and at 390px. Document
  and scroll width both 382px. Blank create dialog inspected then cancelled;
  no monitor was created, changed or run. Restored desktop viewport.
- Ten monitor management tests, typecheck and diff check passed. Populated
  rows and V2 configuration visual verification remain separate work.

### V2 monitor configuration follow-up (2026-11-28)

- Removed nested section cards and the colored title tile; mode information
  and model summary use accent lines. Frequency options use pressed underline
  buttons. Platform rows keep switch/name together on mobile and give the
  model field its own named full-width row. Group/error/threshold sections
  keep their controls and separators without outer frames.
- Actual populated configuration inspected on desktop and at 390px; platform
  rows fit and document/scroll widths both measured 382px. Fixed the master
  switch wrapping after this inspection. Restored viewport; no configuration
  saved, mode changed, or live monitor run. Dark and lower-section visual
  inspection remain outstanding.
- Four settings/platform tests and frontend typecheck passed; diff check clean.

### V2 lower configuration inspection (2026-11-28)

- Inspected actual groups, error categories and threshold fields on desktop
  and mobile. Error identifiers crowded mobile rows and native checkboxes
  retained browser blue. Names and identifiers now occupy separate wrapping
  lines; checkboxes use rose accent tokens in both themes. Group and category
  scrollers are named focusable regions with visible focus outlines.
- Verified mobile dark categories and lower threshold fields. Document and
  scroll widths both 382px; computed checkbox accent rgb(201, 130, 159).
  Restored desktop/light theme. No ignored category or threshold was changed.
- Four existing settings/platform tests and diff check passed for this edit.

### Help document editor follow-up (2026-11-28)

- Title now leads the editor; slug/category share a row and summary/selectors
  share a row without preview. Category uses the shared named Select. Selector
  help is a description rather than part of its accessible name. Preview uses
  the ghost action style; narrow and preview layouts retain stacked fields.
- Actual populated document list and first article editor inspected. Existing
  article preview rendered in desktop columns; at 390px fields fit and document
  and scroll widths both measured 390px. Closed without saving or publishing
  and restored viewport. Mobile preview body and dark editor remain unverified.
- Existing HelpDocumentsView test, frontend typecheck and diff check passed.

### Help reader dark-mode follow-up (2026-11-28)

- Markdown table-of-contents and inline links now use the rose dark-theme
  token, underline offsets and visible keyboard focus; the same component is
  shared by the user reader and admin preview.
- Actual populated admin preview was inspected in dark mode and at a narrow
  viewport. Link computed color is rgb(223, 174, 193); mobile preview text
  wraps without horizontal overflow. Theme restored to light. No document
  content or publishing state changed.
- Markdown and help-center tests passed; diff check clean.

### Help center navigation flattening (2026-11-28)

- Removed the setup panel card and individual tutorial-entry frames. Directory
  uses divided two-column desktop rows and single-column mobile rows. Selection
  hints wrap at readable size; group/model fields no longer nest inside tinted
  cards. Focus outlines remain visible; entry arrows align at the row end.
- Actual quick-start directory inspected on desktop and 390px mobile; document
  and scroll widths both 382px. Restored viewport. No API probe, key reveal or
  configuration download performed. Client-specific and dark variants remain
  separate visual coverage.
- Seventeen help-center tests passed; diff check clean.

### Client tutorial code and notices (2026-11-28)

- Shared code block chrome now uses the application surface/text tokens and
  shared ghost copy button without an enclosing border. Syntax colors retain
  their existing code theme. Code scrollers have names, keyboard focus and
  visible outlines. Instruction, warning and success notices use accent lines.
- Actual Claude Code article reviewed on desktop and mobile dark mode. Its
  settings code accepts keyboard horizontal scrolling; mobile document and
  scroll widths both 382px. Restored light theme and desktop viewport. No
  commands executed, credentials revealed, clipboard changed or API probe run.
- Help-center, client-scene and Markdown regression suites passed; diff clean.

### Subscription toolbar and assignment follow-up (2026-11-28)

- Filter controls now share a four-column desktop / two-column mobile grid;
  refresh, columns and guide actions use ghost controls with accessible names.
  Assignment uses the shared batch switch and labelled validity/group fields.
- Fixed shared mobile filter toolbar flex-basis: the desktop width basis was
  becoming vertical blank space after the toolbar changed to column direction.
- Actual empty subscription list inspected on desktop and mobile light/dark;
  mobile assignment and batch mode inspected without submitting. Document and
  scroll width both 382px. Restored desktop and light theme. Populated rows and
  successful assignment were not exercised against live accounts.
- Nine subscription/layout tests passed; TypeScript and diff checks passed.

### Subscription guide and broadcast groups (2026-11-28)

- Subscription guide uses responsive definition rows rather than a nested
  framed table; its hint uses an accent line. Adjustment summary is an open
  section with a labelled days field. Actual guide reviewed desktop/mobile;
  populated adjustment dialog remains unverified because there are no subscriptions.
- Broadcast group audience uses directly selectable checkbox rows instead of
  the native multiple select. Recipient count notice uses an accent line and
  polite live status. Existing audience arrays and estimate handler preserved.
- Actual broadcast draft inspected with the existing default group: click selects,
  keyboard Space deselects, mobile width/scroll width both 390px. Draft cancelled;
  no task created or email sent. Desktop viewport restored. TypeScript passed.

### QQ setup notice and control follow-up (2026-11-28)

- Setup notices and callback address use open accent-line treatments. Checkbox
  labels have 44px targets, theme accent and visible keyboard focus. Manual
  group entry has an accessible name; diagnostic status text supports dark mode
  without light badge backgrounds. Step persistence and probe logic unchanged.
- Actual setup route inspected on desktop light and 390px mobile dark. Current
  backend returns 404 for the QQ bot setup API, so only navigation, steps and
  error state were visually verified; form/diagnostic states remain pending.
  Mobile document and scroll widths both 390px; theme and viewport restored.
- Ten existing QQ setup/diagnostic tests passed. No credentials saved, probes
  started, bot enabled or group messages sent. Diff check clean.

### Populated audit log layout follow-up (2026-11-28)

- Audit filters use aligned four-column desktop and two-column mobile grids.
  Redacted body and extra data have named keyboard-focusable scroll regions;
  custom date range inputs are associated with their labels.
- Actual 101-record list inspected desktop and 390px mobile. Opened the existing
  email audience estimate record and checked its mobile detail and request-body
  focus outline. Mobile page width/scroll width both 382px. No logs cleared or
  exports made; restored desktop viewport. `vue-tsc -b` passed.
- Legacy SafetyPromptAuditView is not routed and imports a missing legacy
  navigation component; it was not changed or counted as live UI coverage.

### Login protection policy layout (2026-11-28)

- Automatic-ban policies now use aligned open definition lists, replacing
  dense tinted chips. Search and status have accessible labels; the record
  table is named. Long IP values wrap, row actions can wrap, and user-agent
  details use an accent line rather than another background panel.
- Actual five policies inspected desktop/light and 390px mobile/light/dark.
  Status changed from active to all and reset; both datasets were empty.
  Mobile document/scroll widths both 382px. No login failures generated or bans
  released. Populated IPv6 rows and release dialog remain unverified live.
- Restored light theme and desktop viewport. `vue-tsc -b` and diff checks passed.

### Email blacklist editor follow-up (2026-11-28)

- Removed enclosing list frames; list scrollers have focus outlines and the
  draft list has a named region. Search is labelled. Removal uses shared icon
  buttons named for each email; long emails and matched usernames wrap instead
  of truncating. Header actions wrap on narrow screens.
- Actual empty editor inspected desktop and 390px mobile, including keyboard
  focus on the list. Mobile document/scroll widths both 390px. No email added,
  blacklist saved or user disabled. Populated/matched lists remain unverified
  in the live dataset. Restored desktop viewport.
- Eight existing blacklist tests and `vue-tsc -b` passed; diff check clean.

### Coupon settings layout follow-up (2026-11-28)

- Coupon template list and editor now use open sections without enclosing
  card/table borders. Template table is a named keyboard-focusable scroller,
  edit actions use shared buttons and boolean fields use shared switches.
- Mobile two-column labels stretch to align numeric fields when labels wrap.
  Actual empty template list and form inspected desktop/mobile/light/dark;
  aligned max-issue/per-user fields both measured at y=441.5 in the mobile
  viewport. Document/scroll width both 382px. Restored light/desktop.
- Six coupon/payment tests and `vue-tsc -b` passed. No template saved, coupon
  issued or payment enabled. Populated template rows remain unverified live.

### Support contacts and regression follow-up (2026-11-28)

- SupportContactList now uses open divided rows and plain line icons; copy and
  link actions use shared ghost buttons. URL validation and clipboard handling
  are unchanged. Five existing editor/utility tests passed.
- Actual settings preview opened and closed with the current empty contact
  list. Populated contact rows remain unverified visually; no contact was added,
  saved, copied or opened.
- Updated two obsolete monitor structure assertions to match the implemented
  open sections and flat controls, retaining pressed-state, focus and scroll
  checks. Focused nine tests passed, followed by the full frontend regression:
  514 files / 4103 tests passed. `vue-tsc -b` also passed.
- Actual user platform-quota dialog inspected desktop and 390px mobile with
  all 13 supported platform rows and unconfigured limits. Responsive labelled
  fields fit without document overflow (390px / 390px). Cancelled without
  changes and restored desktop viewport. Saved limits, reset confirmation and
  active-subscription warning were not exercised in this live dataset.
- User list search and dynamic filters now have explicit accessible names;
  the table has a localized caption and refresh uses the shared ghost icon
  button. Actual populated desktop list and accessible names verified. All 16
  UsersView tests passed after this change; targeted diff check passed.
- Production Vite build to `/tmp/aivoza-style-build` passed before the final
  user-list label/button adjustment, with the existing large-chunk warning.

### User attribute configuration follow-up (2026-11-28)

- Attribute rows use open dividers, wrapping metadata and shared edit/delete
  icon buttons named for their target. Removed the inactive drag affordance;
  no reordering handler existed. List scroller is named and keyboard focusable.
- Editor fields have explicit labels, including uniquely named option inputs
  and removals. Required/enabled controls use shared switches. Header wraps
  and option fields can shrink on narrow screens.
- Actual empty configuration and unsaved multi-select editor inspected at
  390px, including adding an empty option row; document/scroll width both
  390px. Desktop dark editor and corrected type-selector accessible name also
  verified. Drafts cancelled, no attributes saved/deleted, theme and viewport
  restored. Populated attribute rows remain unverified in the live dataset.
- Twelve attribute editor/form tests passed; Vue typecheck and targeted diff
  check passed. These checks do not imply live saved-data workflow coverage.

### Group authorization control follow-up (2026-11-28)

- Public restriction uses the shared named switch. Group selection targets are
  44px, public checkbox uses the theme accent, and rate labels target their
  corresponding input. Existing mobile row layout accommodates the wider target.
- Actual default public group inspected at 390px: restriction toggle exposes
  selection; keyboard Space changes the draft selection; disabling restriction
  returns to the default available state. Document/scroll width both 390px.
  Cancelled without saving permissions or rates and restored desktop viewport.
- Thirteen group/bulk-user tests passed. Exclusive and long populated group
  lists remain unverified visually in the current dataset. The final native
  checkbox accent adjustment follows the theme token, not a new screenshot.

### Global pricing editor follow-up (2026-11-28)

- Model entries use open divided sections, shared add/remove icons, target-named
  deletion and aligned price fields. Error notice uses an accent line and
  dark-mode text. Pricing conversion, validation and submission unchanged.
- Updated deletion test to select the named icon control; all five pricing
  tests passed, including conversion, invalid input, deletion and retaining
  a draft on failed save. Typecheck and targeted diff check passed.
- Actual dialog opened from channel pricing. Current local API returns a
  read error; only error notice and disabled-save state visually verified.
  Populated editor desktop/mobile checks remain pending. Closed without saving
  prices or creating channels; no mock live data was inserted.

### Monitor selection and result follow-up (2026-11-28)

- Key picker and template application lists use open dividers and named
  keyboard-focusable scroll areas. Key names are native buttons; search is
  named. Template rows use labelled checkbox targets and shared bulk actions.
- Run results use divided responsive rows; long model names/messages wrap and
  statuses move below the content at narrow widths.
- Actual existing masked-key row checked at 390px; Enter selected it into an
  unsaved monitor draft. Draft cancelled, no monitor saved or probe started;
  desktop viewport restored. Populated template and run-result visuals remain
  unverified in this dataset.
- Fifteen existing monitor tests, Vue typecheck and targeted diff check passed.

### Monitor form selection follow-up (2026-11-28)

- Check modes use an accent edge, while platform choices use a shared rose
  selected background/underline instead of individual enclosing cards.
  Existing pressed/disabled state and provider selection logic preserved.
- Named/associated monitor fields include name, endpoint, key, model, group,
  intervals and selectors. ModelTagInput now forwards its optional accessible
  name to the actual text input, with placeholder fallback.
- Actual desktop form and ten platform choices visually checked in a fresh
  authenticated local tab after the previous debugger attachment was lost.
  Draft cancelled and temporary tab closed; no monitor created or probe run.
  Mobile visual validation of this specific form revision remains pending.
- Twenty-one form/tag-input tests, Vue typecheck and targeted diff check passed.

### Monitor template editor follow-up (2026-11-28)

- Platform filtering uses a named pressed-button group and visible keyboard
  focus. New-template platforms share the monitor form's flat rose selection.
- Actual desktop populated template list and unsaved new-template form checked.
  The inspection exposed duplicate list-filter and form-provider controls;
  list filter is now hidden during editing and restored on returning to list.
  This last visibility refinement has test coverage but no new screenshot.
- Draft closed without saving/applying/deleting templates; temporary browser
  tab closed. Five request/template tests and targeted diff check passed;
  typecheck passed before the final visibility-only refinement. Mobile visual
  coverage of this revision remains pending.

### Bulk subscription confirmation follow-up (2026-11-28)

- Target and failure lists use open dividers and named focusable scrollers.
  Warnings/errors use accent edges, result summary uses a top separator, and
  quota checkboxes have 44px labels and theme accent/focus cues.
- Submission, retry identity, frozen payload and dismissal safeguards are
  unchanged. Twenty existing bulk-action tests, Vue typecheck and targeted
  diff check passed. Populated live browser coverage remains pending; no
  subscription was created, extended, revoked or reset for this styling pass.

### Payment order actions follow-up (2026-11-28)

- Admin order row actions use shared compact horizontal ghost buttons rather
  than stacked icon/text controls. Search and refresh have explicit names.
- Refund notices use accent edges, checkbox labels have larger targets and
  theme accents, and final confirmation uses the shared danger button.
  Monetary calculations, event handlers and transaction conditions unchanged.
- Twenty payment component tests, Vue typecheck and targeted diff check passed.
  Live populated orders/refund visuals remain unverified; no payment setting
  was enabled and no order was cancelled, retried or refunded.

### Supplier pricing and channel linking follow-up (2026-11-28)

- Pricing reports use divided issue rows, a named keyboard-focusable scroller,
  shared expansion button and accent-line status. Secondary/error text supports
  the shared light/dark colors. Pricing comparison logic unchanged.
- Channel linking uses an open fieldset, wrapping provider/channel text,
  flexible ID input and a theme-accent confirmation checkbox with a larger
  label target. Verification/revision checks and submission logic unchanged.
- Fifty provider/pricing/profit tests, Vue typecheck and targeted diff check
  passed. Populated browser visuals remain unverified; no supplier check was
  invoked and no channel association or price was changed in the live system.

### Administrative notices follow-up (2026-11-28)

- First-use compliance content uses an open document/sidebar layout and accent
  notices instead of nested framed panels. Document scroller is named and
  keyboard focusable; confirmation phrase wraps. Required acknowledgement,
  document content and submission/close restrictions remain unchanged.
- Announcement targeting validation uses an accent-line alert.
- Vue typecheck, production build to `/tmp/aivoza-style-build` and targeted
  diff check passed. Build retains the existing large-chunk warning. These
  revisions have not been visually verified live; no acknowledgement state
  was reset and no agreement accepted or announcement published.

### Token statistics and full regression follow-up (2026-11-28)

- Token stats table uses open horizontal separators, named table/scroll region,
  keyboard focus cue and wrapping desktop model names. Errors use accent-line
  alerts. Existing mobile data layout and statistics requests remain unchanged.
- Full regression found a Grok test requiring the old zinc provider color;
  replaced that obsolete assertion with pressed-state and shared selected
  background checks, retaining endpoint/model behavior assertions.
- Ten targeted tests, Vue typecheck and diff check passed. Full rerun passed
  all 514 files / 4103 tests in 46.33s. This proves regression assertions, not
  complete visual coverage; populated token-statistics visuals remain pending.

### Profile notification and request error details (2026-11-28)

- Balance notification emails use open separators, wrapping verification actions,
  shared inputs/buttons and mobile column layout. Pending entries use a left
  accent line; long email addresses wrap. Added input and switch accessible names.
- Updated pending-email regression selectors from the removed yellow background
  to named list semantics. Concurrent verification and timer cleanup assertions
  are retained. All nine targeted tests and Vue typecheck pass; diff check passes.
- Request error detail uses one-column mobile metadata and a keyboard-focusable,
  named response body region with horizontal separators. API behavior unchanged.
- Populated live visual review remains pending; no notification settings were
  saved and no verification email was sent during this batch.

### Payment provider configuration and rows (2026-11-28)

- Provider rows use horizontal separators, wrapping metadata, shared horizontal
  actions and named payment-type controls. Disabled rows use native disabled
  fieldsets rather than pointer-only blocking, including keyboard interactions.
- Provider dialog uses shared selected buttons, mobile single-column identity,
  custom-method and limit fields; nested boxes are replaced by separators.
  Webhook guidance uses a left accent line. Callback input and suffix now stack
  on mobile without squeezing the editable URL. Payment switch labels are inline.
- Updated style-coupled selectors while preserving validation and serialization
  assertions. Added two provider control regression tests. All 127 tests in 15
  payment test files pass; Vue typecheck and scoped diff check pass.
- Live populated visual review is pending. No payment credentials, provider
  state or financial transactions were changed during this batch.

### Payment dialog live responsive review (2026-11-28)

- Reviewed the real logged-in settings page at localhost:13001 in Chrome.
  Opened an unsaved EasyPay provider draft and added one unsaved custom-method
  row. Desktop and 390x844 screenshots verify wrapping controls, single-column
  mobile fields, visible footer and unclipped callback input/path descriptions.
- Cancelled the provider draft, reset viewport and closed the temporary tab.
  Settings were never saved; no provider or credentials were created.
- Live AX inspection exposed unnamed credential fields and visibility actions.
  Added linked input labels, named custom-method and limit fields, named selects
  and localized password visibility controls with pressed state.
- All 130 tests across payment and locale completeness suites pass, along with
  Vue typecheck and diff check. The final accessible-name additions were checked
  by source/type validation; populated provider rows still need live review.

### Experiment source and operations overlays (2026-11-28)

- Legacy ControlledExperimentsView: open task separators, lightweight history
  selection, shared buttons and mobile route fields replace boxed layouts.
  No execution, budgeting or polling logic changed. The local route returned
  404, and router/index.ts confirms this view is not registered. This is source
  cleanup only, not a verified live feature; no route was added.
- Current OpsDashboardHeader job details use divided rows, wrapping names and
  error text. Its custom time range uses shared inputs/buttons with linked labels.
- Seven existing header/timezone tests, Vue typecheck and diff check pass.
  Production Vite build succeeds in 16.21s with existing chunk-size warnings.
  Populated job-details visuals and legacy experiment rendering remain unverified.

### Group model rule editors (2026-11-28)

- Both create/edit model allowlists now use divided rows and named scroll regions
  instead of nested boxes. Shared selection, ordering and custom-entry controls
  include model-specific accessible names; selection/order logic is unchanged.
- Both routing-rule editors use horizontal separators. Composite routes use an
  open table region and an accent-line preview result instead of another box.
- All 27 tests across five GroupsView suites and Vue typecheck pass; scoped diff
  check passes. Tests log unmocked request errors despite passing assertions, so
  these results do not establish live API coverage. Live editor review pending.

### Group allowlist live review and test isolation (2026-11-28)

- Opened the existing default group in the actual local admin page; enabled
  allowlist only in its unsaved draft. Sixteen real candidates rendered with
  named ordering controls. At 390x844 the list scrolls within the dialog without
  clipping the footer. Moved the first item down, then restored it using Enter
  on its up button; DOM order confirmed restoration. Cancelled, reset viewport,
  closed the temporary tab; no group settings were saved.
- Group view tests accidentally mounted the separately tested anti-distillation
  panel, causing real XHR errors. Stubbed that unrelated panel in four focused
  suites and removed a duplicate Pinia import. All 28 tests across six suites,
  including the panel's own test, pass with no XHR/aggregate error logs. Scoped
  diff check passes; existing Browserslist age warning remains.
- This verifies the populated edit allowlist, not every group editor section.

### Risk moderation input cleanup (2026-11-28)

- Moderation input uses shared clear/upload actions and an open dashed divider
  region. File selection exposes a name and keyboard focus cue; the prompt has
  an accessible name. Keyword notices retain tone and icon with a left accent
  instead of a full border/background panel. Moderation behavior is unchanged.
- Eleven risk-view tests, Vue typecheck and scoped diff check pass. Actual local
  navigation redirects to settings; router guard confirms this happens when
  risk_control_enabled is false. No feature switch was changed, files uploaded,
  moderation API called or configuration saved. Live risk visuals remain pending.

- Full regression initially found one stale allowlist test requiring the removed
  rounded frame. Replaced it with structural assertions for both create/edit
  forms: selection toolbar precedes and stays outside the bounded, focusable
  scrolling region. Both layout tests pass. Full rerun passes all 515 files /
  4105 tests in 49.46s; this does not resolve pending live visual coverage.

### Profile live inspection and upload control (2026-11-28)

- Inspected actual profile desktop layout: open profile/avatar sections, identity
  bindings and security sections render. Balance notification is not exposed in
  this local configuration. No account settings or credentials were modified.
- At 390px, stable DOM inspection reports main width 382px, no horizontal overflow
  and no main descendants beyond the viewport. Screenshots suffered a scaling
  anomaly after viewport transition, so mobile visual acceptance is not claimed.
  Restored viewport and closed temporary tab.
- Avatar upload used display:none, making the file input unreachable by keyboard.
  Changed to sr-only with an accessible name and visible parent focus cue; upload
  and deletion use shared ghost styling. All 79 profile tests across 11 files,
  Vue typecheck and diff check pass. No image upload or deletion was performed.

### Operations notification layout follow-up (2026-11-28)

- Notification card actions use shared ghost buttons/icons; recipient errors are
  linked to their inputs with invalid state and alert announcements. Validation
  summaries use left accent lines. Recipient and save logic is unchanged.
- Actual OpsSettingsDialog desktop inspection showed over-wide short fields and
  vertically stacked alert/report sections. Bounded evaluation interval width;
  paired alert/report sections at large widths, retaining single-column mobile.
  Each scheduled report now owns its switch and optional named cron field,
  preventing disabled schedules from shifting the other row's input placement.
- Reopened actual local settings and inspected desktop with report draft both
  closed and expanded. Cancelled without saving or sending notifications. Six
  related tests, Vue typecheck and scoped diff check pass. Mobile visuals and
  populated notification-card recipients remain pending.

### User subscription layout follow-up (2026-11-28)

- Removed the empty-state outer card, retaining a quiet icon and explanatory text.
  Renewal uses the shared ghost action. Expiration and daily/weekly/monthly usage
  rows wrap with explicit gaps; monetary values use tabular numerals.
- Inspected the actual logged-in subscriptions page on local 13001: empty state
  renders without a framed container. This account has no subscriptions, so
  populated subscription cards and their mobile appearance remain unverified.
  No subscription was purchased or assigned for this inspection.
- Four related quota/store/plan-card test files pass (30 tests), Vue typecheck
  and scoped diff check pass. Closed the temporary browser tab.

### Administrative subscription controls (2026-11-28)

- Unlimited quota is now a compact icon/text indicator without a green framed
  box. User search clear controls use shared 44px ghost icon buttons with input
  padding reserved for their width. Long result emails wrap without widening
  dropdowns. Selected batch users have a named keyboard-focusable scroll list.
- Inspected actual local subscription management and its assignment dialog on
  desktop; canceled without assigning subscriptions. Empty table and dialog
  render correctly. Populated row and batch-list mobile visuals remain pending.
- Eleven view tests across bulk actions and user usage links pass, as does Vue
  typecheck. These results do not establish full-project visual completion.

### Announcement toolbar and targeting controls (2026-11-28)

- Search/status and actions now share the responsive filter toolbar rather than
  forcing the actions onto another row. Refresh uses the named ghost icon action.
  Editor status/notification/date controls have accessible names and date labels.
- Targeting radios use rose accents and larger label hit areas; add-condition
  actions are ghost buttons. Condition fields are named by group/row. Changed
  condition columns to top alignment after actual desktop inspection showed a
  tall package selector pushing the type field downward.
- Checked the live empty list, create dialog and expanded custom targeting;
  canceled without publishing. Final top-alignment change and mobile rendering
  still need visual verification. Seventeen related announcement tests pass;
  Vue typecheck passed before the final CSS-class-only alignment adjustment.

### Announcement responsive verification and regression (2026-11-28)

- Reopened actual local create dialog with custom targeting. Desktop screenshot
  confirms type and package fields align at the top. At 390x844, inspected both
  subscription and balance conditions: controls fit, the body scrolls, and the
  fixed preview/cancel/save footer stays reachable. Cancelled draft, restored
  viewport and closed temporary tab without publishing any announcement.
- Latest full frontend run passes all 515 files and 4105 tests in 50.00s
  (/tmp/aivoza-ui-regression-nov28-latest.log). Current Vue typecheck passes.
  This closes the previous announcement editor alignment/mobile check; populated
  announcement rows and other outstanding visual states are not covered by it.
- Production Vite build also succeeds in 15.27s to /tmp/aivoza-style-build;
  existing large-chunk warnings remain. No deployment was performed.

### Ticket workspace live coverage (2026-11-28)

- Confirmed the actual /admin/tickets route renders the shared ticket workspace:
  desktop queue tabs, search/category sidebar and conversation empty state use
  the rose shell with open divided panels. No additional cosmetic edits needed.
- Followed the user ticket link and opened creation at 390x844. Subject/category,
  body, character counts and footer fit the viewport. Cancel returns to the
  single-column mobile list. Restored viewport and closed the temporary tab.
  No ticket was submitted, replied to or closed.
- All 11 TicketsPage tests pass. Local account has no tickets, so populated
  conversation, administrator status editing and reply visuals remain pending.

### Broadcast management visual follow-up (2026-11-28)

- Compact themed tabular statistics and a ghost template link replace oversized
  metrics/secondary framing. Task progress uses the primary theme, numeric
  progressbar semantics and reduced-motion support. Failure columns can shrink
  independently and long error strings wrap within their cell.
- Actual desktop empty list and mobile 390px create dialog fields inspected.
  Scroll attempt landed inside the body textarea, so lower delivery settings
  were not visually verified in this pass. Cancelled without creating or sending
  anything, reset viewport and closed temporary tab. Populated task/failure
  records still require live visual verification. Vue typecheck and existing
  broadcast API tests pass; API tests do not verify this layout.

### Delivery settings and document management review (2026-11-28)

- Rechecked broadcast dialog at 390px, scrolling the body outside the textarea.
  Recipient selection, test controls and footer fit; changed draft to group
  targeting and scheduled delivery to inspect conditional fields. No selection
  was saved or mail sent. Cancelled and restored viewport.
- Document management has real published rows. Desktop list metadata and actions
  inspected; first document editor fits 390px with content scrolling and visible
  footer. Closed without saving, publishing, rolling back or deleting documents.
- Mobile document list briefly rendered with sidebar transition, then screenshot
  scaling became anomalous. Its mobile visual acceptance remains unresolved;
  editor screenshot itself was normal. Restored viewport and closed review tab.

### QQ transfer styling and responsive entry (2026-11-28)

- Unified text/dividers with semantic theme tokens, grouped binding/review
  actions as ghost controls, and made binding instructions wrap. Confirmation
  metadata uses shrinkable columns and tabular values; long recipient emails,
  receipt text and footer actions wrap. Transfer behavior is unchanged.
- Actual desktop and stable 390px entry form inspected; both render correctly.
  Initial viewport screenshot caught the sidebar transition; subsequent stable
  screenshot confirms normal full-width content. No binding, pending transfer,
  confirmation or financial operation was initiated. Restored viewport/closed tab.
- Existing transfer component test and Vue typecheck pass. Confirmation and
  completed receipt visuals remain unverified with real data.

### Redemption form and activity simplification (2026-11-28)

- Normalized redemption input/button sizing; desktop submit no longer spans the
  entire form, while mobile retains full-width action. Success/error use left
  accents and status/alert semantics. Code guidance is an open divided section.
- History entries use wrapping divided rows instead of individual filled cards;
  icons do not shrink and values use tabular numerals. Pagination controls use
  ghost actions with an inline page-size label.
- Actual local desktop and 390px entry, guidance, empty history and pagination
  inspected. No redemption submitted. Restored viewport and closed temporary
  tab. Twelve existing redemption/check-in-history tests and Vue typecheck pass;
  populated records and live success/error visual states remain unverified.

### Affiliate record filter unification (2026-11-28)

- Shared administrator invite/rebate/transfer record filters now use the common
  toolbar and ghost refresh action. Search is named and date fields have visible
  start/end labels. Mobile search spans its own row with dates paired below.
- Inspected actual invite empty table on desktop and 390px. First mobile review
  exposed ambiguous unlabeled dates and squeezed search; revised and rechecked
  the final arrangement successfully. Reset viewport and closed temporary tabs.
- Four related user/admin tests and Vue typecheck passed before the final label
  and mobile arrangement refinement. No withdrawals or records were changed.
  Populated records, rebate/transfer variants and user invite visuals remain
  outside this live check.

### Affiliate live theme and metric review (2026-11-28)

- Actual user affiliate detail renders at desktop in light/dark themes and at
  390px in dark theme. Invitation URL wraps next to its copy action. Read-only
  DOM measurement shows main client/scroll width both 382px, no horizontal spill.
- Investigated apparent three-row mobile metrics: the component intentionally
  spans both monetary metrics across the grid below 640px, preserving long
  amounts. Computed grid columns/child bounds match that rule; retained it rather
  than forcing compact columns that could squeeze amounts.
- Actual admin rebate empty list checked with labeled date filters. No quota
  transfer or clipboard operation executed. Restored initial light theme and
  normal viewport, then closed temporary review tabs. Populated invite/rebate
  rows remain unverified. No code change was necessary for these checked states.

### QQ reward records: controls and failure state

- Unified help text, alerts, pagination and secondary actions with the shared
  theme. Added a named, keyboard-focusable scroll region for the records table.
- Actual local rewards page returned HTTP 404. Frontend and backend source
  routes agree on `/admin/qqbot/reward-codes`; running QA process is the existing
  `/tmp/aivoza-qqbot-qa-server`. Runtime availability remains unresolved.
- Fixed misleading simultaneous error and empty-list presentation: a failed
  request now hides empty results and pagination, while retaining search/retry.
- Nine component tests passed, including failed load followed by successful
  retry. Typecheck passed for the preceding theme changes. No reward was issued
  or disabled. Populated desktop/mobile reward records remain unverified.

### Plugin mobile review and consolidated regression

- Inspected actual local `/admin/plugins` at 390x844 after responsive layout
  settled. Installation/refresh actions, information text and empty state fit
  the viewport. No plugin was installed and no runtime settings were changed.
  Reset viewport and closed temporary tab. Populated plugin states are pending.
- Consolidated frontend regression after broadcast, transfer, redemption,
  affiliate and reward changes: 515 test files / 4106 tests passed in 62.16s
  (`/tmp/aivoza-style-final-regression.log`). Typecheck passed
  (`/tmp/aivoza-style-final-type.log`). Vite build passed in 43.70s to
  `/tmp/aivoza-style-build`; existing chunk-size warning remains
  (`/tmp/aivoza-style-final-build.log`). These results do not establish visual
  coverage for every route/state. Full UI objective remains in progress.

### Check-in filters and local backend attribution

- Check-in records use the shared flat filter toolbar; date/email controls
  remain labeled. Refresh uses a ghost action with reduced-motion support.
  Error alerts use a left accent; summary values are tabular and wrap safely.
- Actual `/admin/checkin` checked at desktop and 390x844: paired mobile query
  fields, wrapping actions and summary metrics fit. No configuration saved.
  Viewport restored and temporary tab closed. Populated records remain pending.
- Corrected the local environment assumption: PID 26216 on 13001 has
  VITE_DEV_PROXY_TARGET=http://127.0.0.1:8081, not 18082. Unauthenticated
  reward-codes requests return 404 through 13001 and directly on 8081, but 401
  on 18082. QA logs also contain an earlier successful reward-codes request.
  Thus the observed 404 is attributable to the current proxy/backend pairing.
  Existing logged-in frontend was not restarted or redirected to another DB.

### Profit operations query density

- Applied shared flat query-control styling to all ten profit filters. At
  1536px and above, five columns place these fields in two rows; smaller
  breakpoints retain four/two columns with full-width mobile date fields.
  All filters stay visible. Comparison table scroll region is named and
  keyboard-focusable. No request, accounting or refresh logic changed.
- Actual browser verified 1600x900 and 390x844 layouts. Native date values and
  selectors fit, actions wrap. The current 8081 backend reports query failure,
  so populated profit/quality tables are not newly visually verified.
  Restored viewport and closed the temporary tab; no wallet refresh performed.

### Channel account responsive layout

- Actual local channel operations entry has no available channels. Reviewed
  the empty selector/search entry; no channel or account assignments created.
- Account table now becomes a divided per-account grid below 768px, with
  translated field labels, full-width performance/upstream/assignment fields,
  wrapping long values, and directly visible actions. Desktop comparison table
  is retained. Same DOM and event handlers serve both layouts.
- Three existing catalog/create/assignment tests passed, including expected
  revision/membership safeguards. Scoped diff check passed. Populated mobile
  visual coverage is pending because this local data set has no channels.

### Supplier cost report responsive details

- Supplier report uses shared flat date query styling and a ghost refresh
  action. Currency discrepancy remains a status message, now with a left amber
  accent instead of a framed warning card.
- Below 768px the report becomes divided supplier groups with translated labels
  for billed amount, estimate, wallet spend, discrepancy and observation time.
  Wide screens retain right-aligned tabular amounts for comparison. Same data
  and query logic are retained; no external supplier refresh was executed.
- Updated existing discrepancy test to locate the semantic status/content
  instead of a particular border color. Related supplier/channel tests and
  type checking passed. Populated browser review remains pending with no local
  channel data; this is source/test coverage, not visual completion.

### Managed supplier selection layout

- Separated refresh buttons from provider/key labels so each field has one
  label without unrelated action text. Selection rows stack on mobile and use
  a flexible selector plus action on larger screens. Secondary actions and
  dialog cancellation use shared ghost styling; footer actions wrap.
- Two mounted dialog tests passed, covering named dialog, Escape dismissal,
  required confirmation and pending-create guard. Added label association and
  independent-action assertions to the exercised selection flow. Scoped diff
  check passed. No real supplier key was created or refreshed.
- This component is only exposed through channel onboarding. Current local
  environment has no channels, so browser validation remains pending.

### Provider management editor live review

- Provider management filters now use shared flat query controls. Search,
  pagination and editor cancellation use ghost actions; errors use accessible
  left-accent feedback with dark colors. Editor separates identity, credentials
  and cost settings with light dividers and gives the alert checkbox a proper
  touch target and theme accent. Business logic is unchanged.
- Actual local channel page provider management is empty. Opened Add Provider
  and reviewed its upper/lower content at 390x844: fields fit, section divisions
  are visible, checkbox text wraps, and fixed save/cancel controls stay visible.
  Cancelled without saving credentials or refreshing a supplier. Restored
  viewport and closed temporary tab. Typecheck and scoped diff check passed.
- Populated provider cards and alternate authentication modes remain pending.

### Prompt audit workspace and save surface

- Removed the nested main/card shell from the live prompt-audit component.
  Configuration failure now uses a left accent. The save surface is inside
  the page flow with bottom sticky positioning, without hard-coded sidebar
  offset or heavy shadow; switches use a responsive grid and actions wrap.
  Configuration/event switching, confirmations and write handlers are unchanged.
- Eighteen view/component tests and type checking passed. Replaced a legacy
  fixed-position class assertion with save-area switch/disabled-action checks.
  The feature is gated off in the current local configuration; populated and
  sticky-scroll visual behavior is still pending live validation. No security
  configuration was enabled or saved for this review.

### Prompt event filters and detail readability

- Event queries now use shared flat controls and two mobile columns, with
  full-width date/time fields. Removed the results outer frame, unified copy
  and secondary deletion actions, added theme checkbox accents and visible
  keyboard focus to the horizontally scrollable comparison table.
- Detail tabs use the shared tab style. Summary metadata uses shrinkable
  columns and anywhere wrapping; prompt and guard-response panes are named,
  keyboard-focusable scroll regions with a visible focus outline.
- All 30 prompt-audit tests passed after updating the old breakpoint-class
  assertion. Type checking passed for event-list changes; scoped diff check
  passed. This remains component coverage: the locally disabled feature was
  not enabled, no audit records deleted, and live populated layouts are pending.

### Audit runtime and endpoint structure

- Runtime status uses open divided metrics instead of nested bordered cards.
  Status values wrap, queue counts retain tabular text, probe status retains
  success/error colors, and the loading skeleton honors reduced motion.
- Endpoint pool removes its outer frame and dashed empty container. Header and
  rows share shrinkable desktop grid tracks instead of fixed minimum widths;
  probe uses the shared ghost action. Existing switches, editor and handlers
  remain unchanged.
- All 30 prompt-audit tests, type checking and scoped diff checks passed.
  No live probes or security-setting changes occurred. Browser coverage is
  still pending because this feature is disabled in the current local setup.

### Audit policy layout

- Replaced policy/scheduling outer cards with open columns and responsive
  separators. Group list uses divided rows and a named keyboard scroll region.
  Group names/status can wrap; missing-group warning retains amber emphasis.
  Scope radios and scanner checkboxes now have consistent theme accents,
  nonshrinking controls and 44px labels. Scheduling note is a divided section.
- All 30 audit tests and type checking passed, including policy coverage for
  missing groups and scanner updates. Scoped diff check passed. No security
  settings saved; live responsive/dark visual validation is still pending.

### Audit bulk deletion dialog styling

- Time presets use flat selected underlines with 44px targets and keyboard
  focus. Additional criteria use a simple divider. Preview retains a red
  quantity/accent and warning; removed nested amber panel and dashed empty box.
  Preview definition columns can shrink and hashes wrap. Cancel uses shared
  ghost styling. Existing preview/confirmation guards and handlers unchanged.
- All 30 audit tests passed, including preview confirmation, zero matches,
  and explicit custom ranges. Typecheck and scoped diff check passed. No real
  records deleted. Browser visual verification remains pending for the gated
  audit feature; these checks do not establish end-to-end visual completion.

### Audit pass regression and proxy picker consistency

- Full frontend regression after the audit changes: 515 files / 4106 tests
  passed in 62.24s. Vite production build passed in 54.49s; existing large
  chunk warnings remain. Output is /tmp/aivoza-style-build, not deployed.
- Actual admin dashboard at 1440x900 shows compact metrics, upper quick action
  and divided chart sections. Current dataset has no chart activity. Viewport
  restored and temporary tab closed; this does not verify populated charts.
- Mihomo listener selection now uses the shared Select border and focus states
  without the extra composite wrapper. Latency action is a separate 44px ghost
  icon target with keyboard focus. Removed overrides that suppressed Select
  focus. Existing click/select/disabled handlers unchanged.
- Proxy regression: 3 files / 24 tests passed; scoped diff check passed.
  A final Vite build after the picker change passed in 17.08s. Existing chunk
  size warnings remain. Populated listener browser review is pending. No proxy
  configuration or network probes were submitted.
- User dashboard recent-usage panel now presents entries as a divided list,
  removes the heavy amber date badge and no-op border hover, and renders the
  usage destination as a flat text action. Data and navigation are unchanged.
- Dashboard component tests: 5 passed; typecheck passed; full frontend
  regression: 515 files / 4106 tests passed in 52.80s. This is source and test
  evidence; populated recent-usage browser rendering remains pending. Final
  Vite build after the dashboard style change passed; existing chunk warnings
  remain.
- Admin order action groups now wrap on compact DataTable rows rather than
  forcing a single-line row wider than its viewport. Desktop actions keep the
  same order and status-gated handlers. Shared DataTable (21) and order view
  (8) tests passed; narrow-screen rendering still needs browser confirmation.
- Grok model diagnostics now uses an open panel surface; failure/fallback and
  missing-mapping notices retain amber semantics through left accents instead of
  nested filled warning cards. Expand/collapse and sync behavior are unchanged.
  Its 56 component tests passed; typecheck remains clean.
- Account statistics modal now uses open metric groups and section dividers
  instead of repeated filled cards. Semantic icon colors, statistics fields,
  loading behavior and chart logic are preserved.
- Regression after these changes: 515 files / 4106 tests passed in 49.78s.
  Production build including locale completeness and vue-tsc passed; Vite
  completed in 16.08s with existing large-chunk warnings.
- Verified the existing local Chrome session at port 13001 is authenticated.
  Its dashboard reports zero upstream accounts, so populated account statistics
  modal visual verification remains pending. No example page or data was created.
- Ops Token statistics: removed the outer card, retained a section divider and
  table boundaries, moved pagination and page size to a wrapping footer, and
  kept time range/view mode/Top N controls beside the heading. Page size now
  has a visible localized label and accessible name; navigation uses ghost
  actions with 44px targets. Queries and pagination state are unchanged.
- Token statistics and responsive table contract: 12 tests passed; vue-tsc and
  scoped diff checks passed. Populated browser verification remains pending.
- Import audit confirms AccountsView uses components/admin/account/AccountStatsModal.vue;
  the similarly named components/account version was not treated as a live
  route omission. The earlier admin statistics changes target the active view.
- Channel pricing tiers now use open divided rows, with responsive grids for
  request/image/video fields instead of fixed-width flex fields. Empty-price
  rows retain red accents and required markers. Remove actions have localized
  accessible names and 44px targets; add actions use wrapping shared ghost
  controls. The no-tiers state uses plain divided text rather than a dashed box.
- Channel component regression: 8 files / 88 tests passed, including defaults,
  time pricing, multipliers and numeric range parsing. Typecheck and scoped
  diff checks passed. Live narrow-screen tier rendering remains unverified;
  no pricing configuration was submitted.
- Pricing browser follow-up: opened the real local channel creation form,
  selected OpenAI in the unsaved draft, and inspected a Token interval at
  390x844. Fields wrap into two readable columns with the fixed footer visible.
  Switched the draft to image billing and added a tier: all four fields fit
  into two columns at 390px and one row at 1440x900, with a separate removal
  target. Cancelled the draft, confirmed the empty channel list, and restored
  the viewport. Dark theme and persisted multi-tier data remain unverified.
- Tier field labels are now associated using per-instance Vue IDs. Four
  mounted multi-tier cases cover Token, per-request, image and video inputs,
  including OpenAI cache/multiplier fields; all rendered inputs have distinct
  labels across two rows. Eight interval tests, typecheck and diff checks
  passed. This does not add further browser visual coverage.
- Model plaza filters now use an open bottom-divided surface and consistent
  theme selection instead of per-platform bordered chips and offset shadows.
  Platform icons remain. Long group names can wrap, all choices expose pressed
  state and keyboard focus, and search/clear controls have accessible labels.
  Filtering predicates and emitted values are unchanged.
- Existing plaza group/pricing tests: 48 passed; type and diff checks passed.
  Those tests cover adjacent pricing/group behavior, not visual acceptance of
  the filter toolbar. Populated filter visual verification remains pending.
- Payment status presentation now uses open sections and simple countdown
  dividers instead of repeated outer cards. Receipt details use a flat divider
  layout and allow long order identifiers to wrap. QR frames, provider buttons,
  polling, cancellation and payment amounts are unchanged.
- Added two filter toolbar tests covering selected state, dependent option
  availability, emitted choices, search labeling and clearing. These and nine
  payment status regression cases passed (11 total); vue-tsc and diff checks
  passed. Payment state visual verification in the browser remains pending.
- Active-route audit: SupportTicketDetailView, RequestCaptureView,
  ControlledExperimentsView and HarvestFlowView have no import references in
  the current frontend routing tree. Their residual card classes are not
  evidence of visible route regressions. Current ticket management uses
  TicketsView; old files were not modified or removed.
- Browser verification in the existing authenticated Chrome session:
  /admin/tickets renders its queue/search column and conversation empty state
  without nested outer cards. No populated tickets exist in the visible queue,
  so populated conversation verification remains pending.
- /admin/email-broadcasts: opened the existing new-task form without submitting.
  Verified desktop editing/preview columns, 390x844 single-column fields,
  scrolling to audience/schedule/test-email settings, and visible fixed footer
  controls. Desktop dark mode also inspected. Cancelled the draft, confirmed
  the empty task list, restored the original light theme and viewport. No
  message or test email was sent and no task was created.
- Payment method selection now shares theme-selected surfaces and checkmarks
  instead of provider-specific double outlines; brand icons remain. Category
  controls use wrapping underline tabs with 44px targets. Names wrap, option
  heights grow with content, and decorative icons no longer repeat the name.
  Availability, ordering, fees and regular/USDT filtering are unchanged.
- Payment component regression: 15 files / 128 tests passed, including new
  selection/disabled checks; vue-tsc and diff checks passed. The authenticated
  local /purchase route redirects to /admin/dashboard, so live selector visual
  verification remains pending. No payment settings were enabled or changed.
- Recharge amount presets now use a responsive grid instead of a hidden
  horizontal scroller. Bonus labels stay inside each option; selected states
  follow the shared theme. The custom amount input has an associated label,
  and preset accessible names include bonus and credited amount information.
- Latest payment regression: 15 files / 130 tests passed, including amount
  selection and accessible-label checks. Typecheck and diff checks passed.
  Live amount-selector visual verification remains pending for the same
  authenticated purchase-route redirect noted above.
