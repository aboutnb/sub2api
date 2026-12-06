# Community payments and channel protection

> Historical integration record. The embedded BEpusdt implementation was removed on 2026-12-06 at the user's request. GM/EasyPay remains supported; the original scope below is not the current feature inventory.

## Baseline and status

- Requested on 2026-11-21; branch: `feature/community-payments-channel-guard`.
- Base: `7ee4b9131ae3c1b8601a70b2311fbcd00d4a5c2f` from local `main`.
- `work/ranxi2001-preview` is an untracked source snapshot, not an independent Git checkout. Its provenance must be verified before attributing a commit or importing code.
- The feature branch includes independent embedded USDT checkout, recharge coupons and lottery, QQ bindings, group check-in and activity rewards, confirmed member transfers, channel operations, Mihomo provider-file recovery and group probe protection.
- Preserve existing migration files, GM payments, recharge bonuses, check-in, priority ordering, and negative-concurrency denial.

## Requested scope

1. Embedded BEpusdt: an in-process payment scanner, configuration and health UI, supported chain settings, payment order reconciliation and fulfillment. External blockchain RPC access remains necessary even without a separate payment service.
2. Incentives: recharge lottery, coupons, QQ group activity rewards and member transfers.
3. QQ group operations and channel operations: management UI, account binding, operator controls, delivery records and channel health visibility.
4. System settings: integrate the embedded payment configuration and improve existing Mihomo integration, including subscription updates, node health and account bindings.
5. Probe protection: configurable detection of repeated short requests and low-token probing, with audit evidence and channel protection.

## Confirmed decisions

- Embedded BEpusdt coexists with the existing GM integration. GM remains an external provider; BEpusdt runs its collection scanner inside the backend. Neither provider replaces the other.
- Protection covers both synchronous (non-streaming) and streaming requests. Request transport alone is not a risk signal.
- Initial enforcement thresholds and rollout mode remain to be selected after inspecting existing traffic and accounting semantics. No production blocking is authorized by this design document.
- Group low-flow protection counts a request as low when either input or output usage is below the configured threshold (default 100). The rolling recent-request window must reach its configured low-flow count before new requests are paused for that user/group. The default cooldown is 120 minutes and expires automatically. During cooldown the gateway returns a normal protocol-compatible rate-limit response, never fabricated token usage. A configured dedicated probe API key ID bypasses an active pause and is excluded from evidence; never trust a caller-supplied header as a probe exemption.
- Low token counts alone do not establish distillation. Combine repeated activity and configurable rate/window thresholds; preserve legitimate short responses and tool calls.

## Protection accounting constraints

- Distinguish observed zero usage from unavailable usage. Missing usage, canceled streams and provider errors must not silently become zero-token abuse events.
- Evaluate final usage once per logical request, not once per stream chunk or upstream retry.
- Record non-streaming and streaming requests under the same policy semantics, while retaining transport in diagnostic metadata.
- Scope evidence and enforcement to the responsible user/API key and group; do not pause a shared channel merely because a single client triggers a policy.
- Keep token thresholds, observation window, minimum sample count, action and cooldown configurable. Audit decisions without storing raw prompts or secrets by default.

## Payment inspection findings

- Current provider creation is centralized in `backend/internal/payment/provider/factory.go`; GM uses the existing EasyPay integration.
- The source snapshot's embedded engine uses a local SQLite database and an exclusive process lock, and resumes persisted scanning after restart.
- Integration must explicitly cover scanner ownership during blue-green handoff and reconciliation after restart, rather than assuming both app processes can scan simultaneously.
- Keep each order's provider identity and configuration snapshot stable so changing settings cannot reinterpret existing GM orders as embedded orders.

## Integration and acceptance requirements

- Port selected modules with explicit dependency review; do not merge the source snapshot wholesale.
- Append uniquely named migrations; do not modify historical checksums or transplant the other fork's migration sequence.
- Payment fulfillment must validate chain, asset, address, amount and confirmation state, deduplicate transaction identities, and recover safely after restart. Refund and recharge-bonus behavior require regression coverage.
- Rewards, coupon redemption and transfers require atomic accounting, idempotency, balance checks and audit records. Test concurrent redemption, retries, partial failures and refund effects.
- QQ account bindings must be verified; webhook authentication, replay handling and operator authorization must precede monetary actions.
- Mihomo updates must preserve existing bindings and working configuration on failure. Test subscription failures, unavailable nodes and rollback behavior.
- Protection must isolate user/key/group scope, distinguish legitimate small requests, preserve streaming behavior, and expose reasons and retry behavior when enforcement is enabled.
- UI changes require Chinese and English text, authorization checks and verification against existing design patterns.
- Complete targeted tests, builds and branch contract checks before presenting modules as ready. Production deployment is outside the current request.

## Local verification

- Embedded checkout uses `/purchase/usdt`. Its payment-method filter has regression coverage with embedded USDT, GM and WeChat configured together.
- The recharge wheel displays the server-selected result. Tests cover duplicate clicks, switching pools and showing the remaining tickets.
- Signed QQ event tests cover binding, replayed messages, delayed leave events, activity awards and concurrent transfer confirmation. Operators can review the 50 most recent group receipts and reward records.
- Channel operations reports 24-hour TTFT percentiles, sample counts, probe outcomes and account-cohort error counts. Model-path details show requested, recorded and upstream names.
- Mihomo subscription provider files use atomic replacement. The failure-path test verifies that a failed write preserves the previous file.
- Migration 269 records each protection pause with its policy snapshot, trigger reason, request digest and expiration. Notification text follows the triggered policy.
- Local tests use simulated chain and QQ events. Live-chain settlement, a live QQ bot and production rollout require separate verification.
