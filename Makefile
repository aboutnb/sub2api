.PHONY: build build-backend build-frontend test test-backend test-frontend test-frontend-critical check-aivoza-contract check-aivoza-contract-strict review-aivoza-upstream

FRONTEND_CRITICAL_VITEST := \
	src/i18n/__tests__/localeKeyCompleteness.spec.ts \
	src/api/__tests__/client.spec.ts \
	src/api/__tests__/tokenRefresh.spec.ts \
	src/api/__tests__/keys.bulkUpdate.spec.ts \
	src/composables/__tests__/useModelWhitelist.spec.ts \
	src/components/account/__tests__/OpenAIReferralCell.spec.ts \
	src/components/account/__tests__/OpenAIReferralCell.transport.spec.ts \
	src/components/account/__tests__/OpenAIQuotaResetCell.spark_shadow.spec.ts \
	src/constants/__tests__/platforms.spec.ts \
	src/components/account/__tests__/credentialsBuilder.platformCatalog.spec.ts \
	src/components/account/__tests__/CNProviderQuotaCell.spec.ts \
	src/components/account/__tests__/CreateAccountModal.spec.ts \
	src/components/account/__tests__/EditAccountModal.spec.ts \
	src/components/account/__tests__/credentialsBuilder.spec.ts \
	src/components/account/__tests__/OpenCodeGoProtocolRulesEditor.spec.ts \
	src/components/keys/__tests__/BulkEditKeysModal.spec.ts \
	src/components/admin/user/__tests__/UserPlatformQuotaModal.spec.ts \
	src/views/user/__tests__/KeysView.spec.ts \
	src/api/__tests__/channelMonitorV2.spec.ts \
	src/views/auth/__tests__/LinuxDoCallbackView.spec.ts \
	src/views/auth/__tests__/WechatCallbackView.spec.ts \
	src/views/user/__tests__/PaymentView.spec.ts \
	src/views/user/__tests__/PaymentResultView.spec.ts \
	src/views/user/__tests__/ChannelStatusView.mode.spec.ts \
	src/components/user/profile/__tests__/ProfileInfoCard.spec.ts \
	src/components/user/profile/__tests__/ProfileIdentityBindingsSection.spec.ts \
	src/views/admin/__tests__/SettingsView.spec.ts \
	src/features/channel-monitor-v2/__tests__/designSystem.structure.spec.ts \
	src/features/channel-monitor-v2/__tests__/monitorFormat.spec.ts \
	src/features/channel-monitor-v2/__tests__/monitorZoom.spec.ts \
	src/components/admin/channel/__tests__/PricingEntryCard.modelDefaultPrice.spec.ts

# 一键编译前后端
build: build-backend build-frontend

# 编译后端（复用 backend/Makefile）
build-backend:
	@$(MAKE) -C backend build

# 编译前端（需要已安装依赖）
build-frontend:
	@pnpm --dir frontend run build
	@npm --prefix image-studio run build
	@cd infinite-canvas && pnpm build:web

# 运行测试（后端 + 前端）
test: test-backend test-frontend

test-backend:
	@$(MAKE) -C backend test

test-frontend:
	@pnpm --dir frontend run lint:check
	@pnpm --dir frontend run typecheck
	@$(MAKE) test-frontend-critical

test-frontend-critical:
	@pnpm --dir frontend exec vitest run $(FRONTEND_CRITICAL_VITEST)

# Check Aivoza-only behavior before merging upstream or publishing an image.
check-aivoza-contract:
	@bash tools/check_aivoza_branch_contract.sh

# Use this gate for a release candidate or CI-equivalent local verification.
check-aivoza-contract-strict:
	@AIVOZA_REQUIRE_CLEAN=1 bash tools/check_aivoza_branch_contract.sh

# Review upstream-only changes and simulate the merge without touching the worktree.
review-aivoza-upstream:
	@bash tools/review_aivoza_upstream.sh

.PHONY: upstream-plan release-preflight release-local release-plan release-51 release-51-official release-51-termius
upstream-plan:
	@python3 tools/release_51.py --upstream-plan

release-local:
	@bash -n deploy/release-51.sh
	@bash -n tools/aivoza_release_tree.sh
	@bash tools/test_aivoza_snapshot.sh
	@python3 -m unittest discover -s .github/release-tools -p 'test_release_matrix.py'
	@python3 -m unittest discover -s deploy/tests -p 'test_aivoza*.py'
	@go -C backend test -tags=unit ./cmd/server ./internal/web
	@go -C backend build -trimpath -o /dev/null ./cmd/server
	@$(MAKE) test-frontend-critical

release-preflight: check-aivoza-contract-strict
	@$(MAKE) release-local

.PHONY: release-record
release-record:
	@python3 tools/aivoza_ledger.py record

release-plan:
	@python3 tools/release_51.py

release-51:
	@python3 tools/release_51.py --publish

release-51-official:
	@python3 tools/release_51.py --publish --official

release-51-termius:
	@python3 tools/release_51.py --publish --termius

.PHONY: release-51-check
release-51-check:
	@python3 tools/release_51.py --server-check

.PHONY: release-51-status release-51-verify release-51-cleanup release-51-rollback
release-51-status release-51-verify release-51-cleanup release-51-rollback:
	@python3 tools/release_51.py --operate $(@:release-51-%=%) --sha "$$SHA"
