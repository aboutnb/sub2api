<template>
  <AppLayout>
    <TablePageLayout>
      <template #filters>
        <div class="space-y-4">
          <div class="border-b border-line pb-4">
            <div class="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
              <div class="min-w-0">
                <div class="flex items-center gap-2 text-sm font-medium text-ink-strong dark:text-white">
                  <Icon name="server" size="sm" />
                  <span>{{ t('admin.proxies.projectMihomo.title') }}</span>
                </div>
                <div class="mt-1 text-sm text-ink dark:text-ink-muted">
                  {{ t('admin.proxies.projectMihomo.summary') }}
                </div>
                <div class="mt-2 flex flex-wrap items-center gap-3 text-xs text-ink-muted dark:text-ink-muted">
                  <span>{{ t('admin.proxies.projectMihomo.summaryHint', { count: projectMihomoVisibleNodes.length }) }}</span>
                  <span>{{ t('admin.proxies.projectMihomo.listenerSummaryHint', { count: projectMihomoForm.listener_count || 0 }) }}</span>
                  <span>{{ t('admin.proxies.projectMihomo.protocolLabel', { protocol: projectMihomoForm.protocol.toUpperCase() }) }}</span>
                  <span v-if="projectMihomoConfigPath" class="truncate">{{ t('admin.proxies.projectMihomo.configPath', { path: projectMihomoConfigPath }) }}</span>
                </div>
              </div>
              <div class="filter-actions">
                <button type="button" @click="showProjectMihomoModal = true" class="btn btn-ghost">
                  <Icon name="cog" size="sm" />
                  {{ t('admin.proxies.projectMihomo.manage') }}
                </button>
                <button @click="syncProjectMihomoConfig" :disabled="projectMihomoSubmitting || !projectMihomoHasSubscriptionSources" class="btn btn-primary">
                  <Icon name="sync" size="sm" />
                  {{ t('admin.proxies.projectMihomo.sync') }}
                </button>
              </div>
            </div>
          </div>

          <div class="filter-grid proxy-filter-grid">
          <!-- Left: Search + Filters -->
          <div class="relative min-w-0">
            <Icon
              name="search"
              size="md"
              class="absolute left-3 top-1/2 -translate-y-1/2 text-ink-muted dark:text-ink-muted"
            />
            <input
              v-model="searchQuery"
              type="text"
              :placeholder="t('admin.proxies.searchProxies')"
              :aria-label="t('admin.proxies.searchProxies')"
              class="input pl-10"
              @input="handleSearch"
            />
          </div>

          <div class="min-w-0">
            <Select
              v-model="filters.protocol"
              :options="protocolOptions"
              :placeholder="t('admin.proxies.allProtocols')"
              :aria-label="t('admin.proxies.allProtocols')"
              @change="handleFilterChange"
            />
          </div>
          <div class="min-w-0">
            <Select
              v-model="filters.status"
              :options="statusOptions"
              :placeholder="t('admin.proxies.allStatus')"
              :aria-label="t('admin.proxies.allStatus')"
              @change="handleFilterChange"
            />
          </div>

          </div>
          <div class="proxy-list-actions table-page-actions">
            <div class="flex flex-wrap items-center gap-2">
            <button
              type="button"
              @click="loadProxies"
              :disabled="loading"
              class="btn btn-ghost btn-icon"
              :aria-label="t('common.refresh')"
              :title="t('common.refresh')"
            >
              <Icon name="refresh" size="sm" :class="loading ? 'animate-spin' : ''" />
            </button>
            <button
              @click="handleBatchTest"
              :disabled="batchTesting || loading"
              class="btn btn-ghost"
              :title="t('admin.proxies.testConnection')"
            >
              <Icon name="play" size="sm" />
              {{ t('admin.proxies.testConnection') }}
            </button>
            <button
              @click="handleBatchQualityCheck"
              :disabled="batchQualityChecking || loading"
              class="btn btn-ghost"
              :title="t('admin.proxies.batchQualityCheck')"
            >
              <Icon name="shield" size="sm" :class="batchQualityChecking ? 'animate-pulse' : ''" />
              {{ t('admin.proxies.batchQualityCheck') }}
            </button>
            </div>
            <div class="flex flex-wrap items-center gap-2">
            <button
              @click="openBatchDelete"
              :disabled="selectedCount === 0"
              class="btn btn-danger"
              :title="t('admin.proxies.batchDeleteAction')"
            >
              <Icon name="trash" size="sm" />
              {{ t('admin.proxies.batchDeleteAction') }}
            </button>
            <button @click="showImportData = true" class="btn btn-ghost">
              {{ t('admin.proxies.dataImport') }}
            </button>
            <button @click="showExportDataDialog = true" class="btn btn-ghost">
              {{ selectedCount > 0 ? t('admin.proxies.dataExportSelected') : t('admin.proxies.dataExport') }}
            </button>
            <button @click="showCreateModal = true" class="btn btn-primary">
              <Icon name="plus" size="sm" />
              {{ t('admin.proxies.createProxy') }}
            </button>
          </div>
        </div>
        </div>
      </template>

      <template #table>
        <div ref="proxyTableRef" class="flex min-h-0 flex-1 flex-col overflow-hidden">
        <DataTable
          :columns="columns"
          :data="proxies"
          :loading="loading"
          :server-side-sort="true"
          default-sort-key="id"
          default-sort-order="desc"
          @sort="handleSort"
        >
          <template #header-select>
            <input
              type="checkbox"
              class="h-4 w-4 cursor-pointer rounded border-line-strong text-primary-600 focus:ring-primary-500"
              :checked="allVisibleSelected"
              @click.stop
              @change="toggleSelectAllVisible($event)"
            />
          </template>

          <template #cell-select="{ row }">
            <input
              type="checkbox"
              class="h-4 w-4 cursor-pointer rounded border-line-strong text-primary-600 focus:ring-primary-500"
              :checked="selectedProxyIds.has(row.id)"
              @click.stop
              @change="toggleSelectRow(row.id, $event)"
            />
          </template>

          <template #cell-name="{ value }">
            <span class="font-medium text-ink-strong dark:text-white">{{ value }}</span>
          </template>

          <template #cell-protocol="{ value }">
            <span
              v-if="value"
              :class="['badge', value.startsWith('socks5') ? 'badge-primary' : 'badge-gray']"
            >
              {{ value.toUpperCase() }}
            </span>
            <span v-else class="text-sm text-ink-muted">-</span>
          </template>

          <template #cell-address="{ row }">
            <div class="flex items-center gap-1.5">
              <code class="code text-xs">{{ row.host }}:{{ row.port }}</code>
              <div class="relative">
                <button
                  type="button"
                  class="btn btn-ghost btn-icon"
                  :aria-label="t('admin.proxies.copyProxyUrl')"
                  :title="t('admin.proxies.copyProxyUrl')"
                  @click.stop="copyProxyUrl(row)"
                  @contextmenu.prevent="toggleCopyMenu(row.id, $event)"
                >
                  <Icon name="copy" size="sm" />
                </button>
                <button
                  type="button"
                  class="btn btn-ghost btn-icon"
                  :aria-label="t('admin.proxies.copyProxyUrl')"
                  aria-haspopup="dialog"
                  :aria-expanded="copyMenuProxyId === row.id"
                  :aria-controls="copyMenuProxyId === row.id ? copyMenuId : undefined"
                  @click.stop="toggleCopyMenu(row.id, $event)"
                >
                  <Icon name="chevronDown" size="sm" />
                </button>
                <Teleport to="body">
                <div
                  v-if="copyMenuProxyId === row.id"
                  :id="copyMenuId"
                  :ref="setCopyMenuElement"
                  role="dialog"
                  :aria-label="t('admin.proxies.copyProxyUrl')"
                  class="workspace-options fixed z-[9999] overflow-y-auto text-ink"
                  :style="copyMenuStyle"
                  @click.stop
                >
                  <button
                    v-for="fmt in getCopyFormats(row)"
                    :key="fmt.label"
                    type="button"
                    class="workspace-option flex w-full items-center text-left"
                    @click.stop="copyFormat(fmt.value)"
                  >
                    <span class="min-w-0 break-all font-mono">{{ fmt.label }}</span>
                  </button>
                </div>
                </Teleport>
              </div>
            </div>
          </template>

          <template #cell-auth="{ row }">
            <div v-if="row.username || row.password" class="flex items-center gap-1.5">
              <div class="flex flex-col text-xs">
                <span v-if="row.username" class="text-ink dark:text-gray-200">{{ row.username }}</span>
                <span v-if="row.password" class="font-mono text-ink-muted dark:text-ink-muted">
                  {{ visiblePasswordIds.has(row.id) ? row.password : '••••••' }}
                </span>
              </div>
              <button
                v-if="row.password"
                type="button"
                class="btn btn-ghost btn-icon ml-1"
                :aria-label="t(visiblePasswordIds.has(row.id) ? 'auth.hidePassword' : 'auth.showPassword')"
                :aria-pressed="visiblePasswordIds.has(row.id)"
                @click.stop="visiblePasswordIds.has(row.id) ? visiblePasswordIds.delete(row.id) : visiblePasswordIds.add(row.id)"
              >
                <Icon :name="visiblePasswordIds.has(row.id) ? 'eyeOff' : 'eye'" size="sm" />
              </button>
            </div>
            <span v-else class="text-sm text-ink-muted">-</span>
          </template>

          <template #cell-location="{ row }">
            <div class="flex flex-col">
              <div class="flex items-center gap-2">
                <img
                  v-if="row.country_code"
                  :src="flagUrl(row.country_code)"
                  :alt="row.country || row.country_code"
                  class="h-4 w-6 rounded-sm"
                />
                <span v-if="formatLocation(row)" class="text-sm text-gray-700 dark:text-gray-200">
                  {{ formatLocation(row) }}
                </span>
                <span v-else class="text-sm text-gray-400">-</span>
              </div>
              <span v-if="row.ip_address" class="font-mono text-xs text-gray-500 dark:text-gray-400">
                {{ row.ip_address }}
              </span>
            </div>
          </template>

          <template #cell-account_count="{ row, value }">
            <button
              v-if="(value || 0) > 0"
              type="button"
              class="btn btn-ghost"
              @click="openAccountsModal(row)"
            >
              {{ t('admin.groups.accountsCount', { count: value || 0 }) }}
            </button>
            <span
              v-else
              class="inline-flex items-center rounded bg-surface-muted px-2 py-0.5 text-xs font-medium text-ink-strong dark:bg-line-strong dark:text-ink-muted"
            >
              {{ t('admin.groups.accountsCount', { count: 0 }) }}
            </span>
          </template>

          <template #cell-latency="{ row }">
            <div class="flex flex-col gap-1">
              <span
                v-if="row.latency_status === 'failed'"
                class="badge badge-danger"
                :title="row.latency_message || undefined"
              >
                {{ t('admin.proxies.latencyFailed') }}
              </span>
              <span
                v-else-if="typeof row.latency_ms === 'number'"
                :class="['badge', row.latency_ms < 200 ? 'badge-success' : 'badge-warning']"
              >
                {{ row.latency_ms }}ms
              </span>
              <span v-else class="text-sm text-ink-muted">-</span>
              <div
                v-if="typeof row.quality_checked === 'number'"
                class="flex items-center gap-1 text-xs text-ink-muted dark:text-ink-muted"
                :title="row.quality_summary || undefined"
              >
                <span>{{ t('admin.proxies.qualityInline', { grade: row.quality_grade || '-', score: row.quality_score ?? '-' }) }}</span>
                <span class="badge" :class="qualityOverallClass(row.quality_status)">
                  {{ qualityOverallLabel(row.quality_status) }}
                </span>
              </div>
            </div>
          </template>

          <template #cell-expiry="{ row }">
            <span v-if="!row.expires_at" class="text-sm text-ink-muted">{{ t('admin.proxies.neverExpires') }}</span>
            <div v-else class="flex flex-col text-xs">
              <span class="text-ink dark:text-gray-200">{{ formatDateTime(row.expires_at) }}</span>
              <span :class="expiryBadgeClass(row)">{{ expiryLabel(row) }}</span>
            </div>
          </template>

          <template #cell-created_at="{ row }">
            <div class="flex flex-col text-xs">
              <span class="text-gray-600 dark:text-gray-300">{{ formatDateTime(row.created_at) }}</span>
              <span v-if="row.latency_checked_at" class="text-gray-500 dark:text-gray-400">
                {{ t('admin.proxies.lastCheckedAt', { time: formatDateTime(row.latency_checked_at) }) }}
              </span>
            </div>
          </template>

          <template #cell-status="{ value }">
            <span
              :class="[
                'badge',
                value === 'active' ? 'badge-success' : value === 'expired' ? 'badge-danger' : 'badge-danger'
              ]"
            >
              {{ t('admin.accounts.status.' + value) }}
            </span>
          </template>

          <template #cell-actions="{ row }">
            <div class="flex items-center gap-1">
              <button
                @click="handleTestConnection(row)"
                :disabled="testingProxyIds.has(row.id)"
                class="btn btn-ghost btn-sm"
              >
                <svg
                  v-if="testingProxyIds.has(row.id)"
                  class="h-4 w-4 animate-spin"
                  fill="none"
                  viewBox="0 0 24 24"
                >
                  <circle
                    class="opacity-25"
                    cx="12"
                    cy="12"
                    r="10"
                    stroke="currentColor"
                    stroke-width="4"
                  ></circle>
                  <path
                    class="opacity-75"
                    fill="currentColor"
                    d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
                  ></path>
                </svg>
                <Icon v-else name="checkCircle" size="sm" />
                <span class="text-xs">{{ t('admin.proxies.testConnection') }}</span>
              </button>
              <button
                @click="handleQualityCheck(row)"
                :disabled="qualityCheckingProxyIds.has(row.id)"
                class="btn btn-ghost btn-sm"
              >
                <svg
                  v-if="qualityCheckingProxyIds.has(row.id)"
                  class="h-4 w-4 animate-spin"
                  fill="none"
                  viewBox="0 0 24 24"
                >
                  <circle
                    class="opacity-25"
                    cx="12"
                    cy="12"
                    r="10"
                    stroke="currentColor"
                    stroke-width="4"
                  ></circle>
                  <path
                    class="opacity-75"
                    fill="currentColor"
                    d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
                  ></path>
                </svg>
                <Icon v-else name="shield" size="sm" />
                <span class="text-xs">{{ t('admin.proxies.qualityCheck') }}</span>
              </button>
              <button
                @click="handleEdit(row)"
                class="btn btn-ghost btn-sm"
              >
                <Icon name="edit" size="sm" />
                <span class="text-xs">{{ t('common.edit') }}</span>
              </button>
              <button
                @click="handleDelete(row)"
                class="btn btn-ghost text-danger"
              >
                <Icon name="trash" size="sm" />
                <span class="text-xs">{{ t('common.delete') }}</span>
              </button>
            </div>
          </template>

          <template #empty>
            <EmptyState
              :title="t('admin.proxies.noProxiesYet')"
              :description="t('admin.proxies.createFirstProxy')"
              :action-text="t('admin.proxies.createProxy')"
              @action="showCreateModal = true"
            />
          </template>
        </DataTable>
        </div>
      </template>

      <template #pagination>
        <Pagination
          v-if="pagination.total > 0"
          :page="pagination.page"
          :total="pagination.total"
          :page-size="pagination.page_size"
          @update:page="handlePageChange"
          @update:pageSize="handlePageSizeChange"
        />
      </template>
    </TablePageLayout>

    <!-- Create Proxy Modal -->
    <BaseDialog
      :show="showProjectMihomoModal"
      :title="t('admin.proxies.projectMihomo.title')"
      width="wide"
      @close="showProjectMihomoModal = false"
    >
      <div class="project-mihomo-modal space-y-5">
        <div class="grid gap-5 lg:grid-cols-[minmax(0,1.28fr)_minmax(340px,0.92fr)]">
          <div class="space-y-4">
            <div class="project-mihomo-panel">
              <div class="project-mihomo-panel-header">
                <div>
                  <div class="project-mihomo-section-title">
                    {{ t('admin.proxies.projectMihomo.proxySources') }}
                    <span class="project-mihomo-count-pill">{{ projectMihomoSubscriptionSources.length }}</span>
                  </div>
                  <div class="project-mihomo-section-hint">
                    {{ t('admin.proxies.projectMihomo.subscriptionUrlsHint') }}
                  </div>
                </div>
              </div>

              <div class="project-mihomo-add-source">
                <label class="project-mihomo-field">
                  <span>{{ t('admin.proxies.projectMihomo.proxySourceName') }}</span>
                  <input
                    v-model="projectMihomoNewSubscriptionName"
                    type="text"
                    class="input text-sm"
                    :placeholder="t('admin.proxies.projectMihomo.proxySourceNamePlaceholder')"
                    spellcheck="false"
                    @keydown.enter.prevent="addProjectMihomoSubscriptionUrl"
                  />
                </label>
                <label class="project-mihomo-field project-mihomo-field-url">
                  <span>{{ t('admin.proxies.projectMihomo.subscriptionUrls') }}</span>
                  <input
                    v-model="projectMihomoNewSubscriptionUrl"
                    type="text"
                    class="input font-mono text-sm"
                    :placeholder="t('admin.proxies.projectMihomo.proxySourcePlaceholder')"
                    spellcheck="false"
                    @keydown.enter.prevent="addProjectMihomoSubscriptionUrl"
                  />
                </label>
                <div class="project-mihomo-add-actions">
                  <button
                    type="button"
                    class="btn btn-primary"
                    :disabled="!projectMihomoNewSubscriptionUrl.trim() && !projectMihomoNewSubscriptionName.trim()"
                    :title="t('common.create')"
                    @click="addProjectMihomoSubscriptionUrl"
                  >
                    <Icon name="plus" size="xs" class="mr-1" />
                    {{ t('common.create') }}
                  </button>
                  <label class="btn btn-secondary cursor-pointer">
                    <input
                      type="file"
                      class="sr-only"
                      accept=".yaml,.yml,application/yaml,application/x-yaml,text/yaml,text/plain"
                      @change="uploadProjectMihomoStaticYaml"
                    />
                    {{ t('admin.proxies.projectMihomo.uploadYaml') }}
                  </label>
                </div>
              </div>

              <div class="project-mihomo-source-grid">
                <div
                  v-for="source in projectMihomoSubscriptionSources"
                  :key="source.provider"
                  class="project-mihomo-source-card"
                >
                  <button
                    type="button"
                    class="btn btn-ghost project-mihomo-source-main"
                    :aria-pressed="projectMihomoSelectedProvider === source.provider"
                    @click="selectProjectMihomoProvider(source.provider)"
                  >
                    <span class="flex min-w-0 flex-wrap items-center gap-2">
                      <span class="truncate">{{ source.label }}</span>
                      <span class="project-mihomo-mode-pill shrink-0">{{ source.fetchModeLabel }}</span>
                    </span>
                    <span class="flex min-w-0 max-w-full items-center gap-2 text-ink-muted">
                      <span class="project-mihomo-node-pill shrink-0">{{ source.nodeCount }}</span>
                      <span class="truncate font-mono">{{ source.provider }}</span>
                    </span>
                    <span class="block max-w-full truncate font-mono text-ink-muted">{{ source.url }}</span>
                  </button>
                  <div class="project-mihomo-source-actions">
                    <button
                      type="button"
                      class="btn btn-ghost btn-icon"
                      :disabled="projectMihomoSubmitting || !source.url.trim() || isProjectMihomoProviderTesting(source.provider)"
                      :title="isProjectMihomoProviderTesting(source.provider)
                        ? t('admin.proxies.projectMihomo.testingNodeLatency')
                        : t('admin.proxies.projectMihomo.testNodeLatency')"
                      @click="testProjectMihomoSourceNodes(source)"
                    >
                      <Icon
                        name="bolt"
                        size="sm"
                        :class="isProjectMihomoProviderTesting(source.provider) ? 'animate-pulse' : ''"
                      />
                    </button>
                    <button
                      type="button"
                      class="btn btn-ghost btn-icon text-danger"
                      :disabled="projectMihomoSubmitting"
                      :title="t('admin.proxies.projectMihomo.deleteSource')"
                      @click="removeProjectMihomoSubscriptionUrl(source.index)"
                    >
                      <Icon name="trash" size="sm" />
                    </button>
                  </div>
                </div>
              </div>
              <div
                v-if="projectMihomoActiveSubscriptionSource"
                class="project-mihomo-source-editor"
              >
                <label class="project-mihomo-field">
                  <span>{{ t('admin.proxies.projectMihomo.proxySourceName') }}</span>
                  <input
                    v-model="projectMihomoForm.subscription_names[projectMihomoActiveSubscriptionSource.index]"
                    type="text"
                    class="input text-sm"
                    :placeholder="t('admin.proxies.projectMihomo.proxySourceName')"
                    spellcheck="false"
                    @blur="normalizeProjectMihomoSubscriptionUrls"
                  />
                </label>
                <label class="project-mihomo-field">
                  <span>{{ t('admin.proxies.projectMihomo.fetchMode') }}</span>
                  <Select
                    v-model="projectMihomoForm.subscription_fetch_modes[projectMihomoActiveSubscriptionSource.index]"
                    :options="projectMihomoSubscriptionFetchModeOptions"
                    :placeholder="t('admin.proxies.projectMihomo.fetchMode')"
                    :searchable="false"
                    @change="normalizeProjectMihomoSubscriptionFetchModes"
                  />
                </label>
                <button
                  type="button"
                  class="btn btn-ghost btn-icon self-end text-danger"
                  :title="t('common.delete')"
                  @click="removeProjectMihomoSubscriptionUrl(projectMihomoActiveSubscriptionSource.index)"
                >
                  <Icon name="trash" size="sm" />
                </button>
                <label class="project-mihomo-field project-mihomo-editor-url">
                  <span>{{ t('admin.proxies.projectMihomo.subscriptionUrls') }}</span>
                  <input
                    v-model="projectMihomoForm.subscription_urls[projectMihomoActiveSubscriptionSource.index]"
                    type="text"
                    class="input font-mono text-sm"
                    spellcheck="false"
                    @blur="normalizeProjectMihomoSubscriptionUrls"
                  />
                </label>
                <div class="project-mihomo-editor-hint">
                  {{ projectMihomoSubscriptionFetchModeHint(projectMihomoForm.subscription_fetch_modes[projectMihomoActiveSubscriptionSource.index]) }}
                </div>
                <div class="project-mihomo-provider-key">
                  {{ t('admin.proxies.projectMihomo.providerKey') }}: {{ projectMihomoActiveSubscriptionSource.provider }}
                </div>
                <div
                  v-if="normalizeProjectMihomoSubscriptionFetchMode(projectMihomoForm.subscription_fetch_modes[projectMihomoActiveSubscriptionSource.index]) === 'static'"
                  class="project-mihomo-static-yaml"
                >
                  <div class="mb-1 flex items-center justify-between gap-2">
                    <label class="input-label mb-0">{{ t('admin.proxies.projectMihomo.staticYaml') }}</label>
                    <label class="btn btn-secondary cursor-pointer whitespace-nowrap px-3 py-1 text-xs">
                      <input
                        type="file"
                        class="sr-only"
                        accept=".yaml,.yml,application/yaml,application/x-yaml,text/yaml,text/plain"
                        @change="uploadProjectMihomoStaticYaml($event, projectMihomoActiveSubscriptionSource.index)"
                      />
                      {{ t('admin.proxies.projectMihomo.uploadYaml') }}
                    </label>
                  </div>
                  <textarea
                    v-model="projectMihomoForm.subscription_contents[projectMihomoActiveSubscriptionSource.index]"
                    class="input min-h-48 font-mono text-xs leading-5"
                    :placeholder="t('admin.proxies.projectMihomo.staticYamlPlaceholder')"
                    spellcheck="false"
                  />
                </div>
              </div>
            </div>

            <div class="grid gap-4 md:grid-cols-2">
              <div>
                <label class="input-label">{{ t('admin.proxies.projectMihomo.targetHost') }}</label>
                <input v-model="projectMihomoForm.target_host" type="text" class="input" />
              </div>
              <div>
                <label class="input-label">{{ t('admin.proxies.projectMihomo.controllerUrl') }}</label>
                <input v-model="projectMihomoForm.controller_url" type="text" class="input" />
              </div>
              <div>
                <label class="input-label">{{ t('admin.proxies.projectMihomo.startPort') }}</label>
                <input v-model.number="projectMihomoForm.start_port" type="number" min="1" max="65535" class="input" />
              </div>
              <div>
                <label class="input-label">{{ t('admin.proxies.projectMihomo.listenerCount') }}</label>
                <input v-model.number="projectMihomoForm.listener_count" type="number" min="0" max="32" class="input" />
              </div>
            </div>
            <div class="border-t border-line pt-4">
              <div class="flex items-start justify-between gap-4">
                <div>
                  <div class="text-sm font-medium text-ink-strong dark:text-white">
                    {{ t('admin.proxies.projectMihomo.autoRoute') }}
                  </div>
                  <div class="mt-1 text-xs text-ink-muted dark:text-ink-muted">
                    {{ t('admin.proxies.projectMihomo.autoRouteHint') }}
                  </div>
                </div>
                <Toggle
                  v-model="projectMihomoForm.auto_route_enabled"
                  :aria-label="t('admin.proxies.projectMihomo.autoRoute')"
                />
              </div>
              <div
                v-if="projectMihomoForm.auto_route_enabled"
                class="mt-3 grid gap-4 md:grid-cols-2"
              >
                <div>
                  <label class="input-label">{{ t('admin.proxies.projectMihomo.autoRouteTolerance') }}</label>
                  <input v-model.number="projectMihomoForm.auto_route_tolerance" type="number" min="1" class="input" />
                </div>
                <div>
                  <label class="input-label">{{ t('admin.proxies.projectMihomo.autoRouteInterval') }}</label>
                  <input v-model.number="projectMihomoForm.auto_route_interval" type="number" min="1" class="input" />
                </div>
              </div>
            </div>
            <div class="border-t border-line pt-4">
              <div class="flex items-start justify-between gap-4">
                <div>
                  <div class="text-sm font-medium text-ink-strong dark:text-white">
                    {{ t('admin.proxies.projectMihomo.nodeExclude') }}
                  </div>
                  <div class="mt-1 text-xs text-ink-muted dark:text-ink-muted">
                    {{ t('admin.proxies.projectMihomo.nodeExcludeHint') }}
                  </div>
                </div>
                <Toggle
                  v-model="projectMihomoForm.node_exclude_enabled"
                  :aria-label="t('admin.proxies.projectMihomo.nodeExclude')"
                />
              </div>
              <textarea
                v-if="projectMihomoForm.node_exclude_enabled"
                v-model="projectMihomoNodeExcludeKeywordsText"
                class="input mt-3 min-h-[112px] resize-y font-mono text-sm"
                :placeholder="t('admin.proxies.projectMihomo.nodeExcludePlaceholder')"
                spellcheck="false"
                @blur="normalizeProjectMihomoNodeExcludeKeywords"
              />
            </div>
          </div>

          <div>
            <div class="project-mihomo-panel project-mihomo-listener-panel">
              <div class="project-mihomo-panel-header mb-4">
                <div>
                  <div class="project-mihomo-section-title">
                    {{ t('admin.proxies.projectMihomo.listenerPorts') }}
                  </div>
                  <div class="project-mihomo-section-hint">
                    {{ projectMihomoActiveSubscriptionSource?.label || projectMihomoSubscriptionSources[0]?.label || '-' }}
                  </div>
                </div>
                <button
                  type="button"
                  class="btn btn-ghost btn-icon"
                  :disabled="projectMihomoSubmitting || projectMihomoForm.listener_count >= 32"
                  :title="t('admin.proxies.projectMihomo.addListener')"
                  @click="appendProjectMihomoListener"
                >
                  <Icon name="plus" size="sm" />
                </button>
              </div>
              <div class="project-mihomo-listener-list">
                <div v-for="listener in projectMihomoListenerRows" :key="listener.name" class="project-mihomo-listener-card">
                  <div class="project-mihomo-listener-card-head">
                    <div class="min-w-0">
                      <div class="project-mihomo-listener-title">
                        {{
                          t(
                            projectMihomoForm.auto_route_enabled
                              ? 'admin.proxies.projectMihomo.listenerRoute'
                              : 'admin.proxies.projectMihomo.listenerNode',
                            { port: listener.port }
                          )
                        }}
                      </div>
                      <div class="project-mihomo-listener-name">{{ listener.name }}</div>
                    </div>
                      <button
                        type="button"
                        class="btn btn-ghost btn-icon text-danger"
                        :title="t('admin.proxies.projectMihomo.removeListener')"
                        @click="removeProjectMihomoListener(listener.index)"
                      >
                        <Icon name="trash" size="xs" />
                      </button>
                  </div>
                  <div class="mt-2">
                    <div class="project-mihomo-listener-picker">
                      <div class="project-mihomo-listener-select">
                        <Select
                          v-model="projectMihomoForm.listener_regions[listener.index]"
                          :options="projectMihomoNodeOptionsForListener(listener.index)"
                          :placeholder="projectMihomoForm.auto_route_enabled
                            ? t('admin.proxies.projectMihomo.routePlaceholder')
                            : t('admin.proxies.projectMihomo.nodePlaceholder')"
                          searchable
                        >
                          <template #selected="{ option }">
                            <div v-if="option" class="flex min-w-0 items-center justify-between gap-3">
                              <div class="min-w-0 flex-1">
                                <div class="truncate text-sm text-ink-strong dark:text-white">{{ option.label }}</div>
                                <div v-if="option.meta" class="truncate text-xs text-ink-muted dark:text-ink-muted">{{ option.meta }}</div>
                              </div>
                              <span v-if="option.latencyLabel" :class="['badge shrink-0', option.latencyClass]">
                                {{ option.latencyLabel }}
                              </span>
                            </div>
                            <span v-else>{{
                              projectMihomoForm.auto_route_enabled
                                ? t('admin.proxies.projectMihomo.routePlaceholder')
                                : t('admin.proxies.projectMihomo.nodePlaceholder')
                            }}</span>
                          </template>
                          <template #option="{ option }">
                            <div class="flex min-w-0 flex-1 items-center justify-between gap-3">
                              <div class="min-w-0">
                                <div class="truncate text-sm text-ink-strong dark:text-white">{{ option.label }}</div>
                                <div v-if="option.meta" class="truncate text-xs text-ink-muted dark:text-ink-muted">{{ option.meta }}</div>
                              </div>
                              <span v-if="option.latencyLabel" :class="['badge shrink-0', option.latencyClass]">
                                {{ option.latencyLabel }}
                              </span>
                            </div>
                          </template>
                        </Select>
                      </div>
                      <button
                        type="button"
                        class="btn btn-ghost btn-icon self-center"
                        :title="isProjectMihomoNodeTestingByKey(findProjectMihomoSelectedNode(listener.index)?.key || '')
                          ? t('admin.proxies.projectMihomo.testingSingleNodeLatency')
                          : t('admin.proxies.projectMihomo.testSingleNodeLatency')"
                        :disabled="projectMihomoSubmitting || !canTestProjectMihomoListener(listener.index) || isProjectMihomoNodeTestingByKey(findProjectMihomoSelectedNode(listener.index)?.key || '')"
                        @click="testProjectMihomoSingleNode(findProjectMihomoSelectedNode(listener.index))"
                      >
                        <Icon
                          name="bolt"
                          size="sm"
                          :class="isProjectMihomoNodeTestingByKey(findProjectMihomoSelectedNode(listener.index)?.key || '') ? 'animate-pulse' : ''"
                        />
                      </button>
                    </div>
                  </div>
                </div>
              </div>
            </div>
      </div>
      </div>
    </div>
      <template #footer>
        <button @click="showProjectMihomoModal = false" class="btn btn-secondary">
          {{ t('common.cancel') }}
        </button>
        <button @click="saveProjectMihomo" :disabled="projectMihomoSubmitting" class="btn btn-secondary">
          {{ t('admin.proxies.projectMihomo.save') }}
        </button>
        <button @click="saveAndSyncProjectMihomo" :disabled="projectMihomoSubmitting || !projectMihomoHasSubscriptionSources" class="btn btn-primary">
          {{ t('admin.proxies.projectMihomo.saveAndSync') }}
        </button>
      </template>
    </BaseDialog>

    <BaseDialog
      :show="showCreateModal"
      :title="t('admin.proxies.createProxy')"
      width="normal"
      @close="closeCreateModal"
    >
      <!-- Tab Switch -->
      <div
        class="mb-5 flex flex-wrap items-center justify-between gap-3 border-b border-line dark:border-line-strong"
      >
        <div class="flex min-w-0 flex-wrap gap-2">
          <button
            type="button"
            @click="createMode = 'standard'"
            :aria-pressed="createMode === 'standard'"
            class="btn btn-ghost"
          >
            <Icon name="plus" size="sm" class="mr-1.5 inline" />
            {{ t('admin.proxies.standardAdd') }}
          </button>
          <button
            type="button"
            @click="createMode = 'batch'"
            :aria-pressed="createMode === 'batch'"
            class="btn btn-ghost"
          >
            <Icon name="copy" size="sm" class="mr-1.5 inline" />
            {{ t('admin.proxies.batchAdd') }}
          </button>
        </div>
        <ProxyAdBanner />
      </div>

      <!-- Standard Add Form -->
      <form
        v-if="createMode === 'standard'"
        id="create-proxy-form"
        @submit.prevent="handleCreateProxy"
        class="space-y-5"
      >
        <div>
          <label for="create-proxy-name" class="input-label">{{ t('admin.proxies.name') }}</label>
          <input
            id="create-proxy-name"
            v-model="createForm.name"
            type="text"
            required
            class="input"
            :placeholder="t('admin.proxies.enterProxyName')"
          />
        </div>
        <div>
          <label class="input-label">{{ t('admin.proxies.protocol') }}</label>
          <Select v-model="createForm.protocol" :aria-label="t('admin.proxies.protocol')" :options="protocolSelectOptions" />
        </div>
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-[minmax(0,1fr)_8rem]">
          <div>
            <label for="create-proxy-host" class="input-label">{{ t('admin.proxies.host') }}</label>
            <input
              id="create-proxy-host"
              v-model="createForm.host"
              type="text"
              required
              :placeholder="t('admin.proxies.form.hostPlaceholder')"
              class="input"
            />
          </div>
          <div>
            <label for="create-proxy-port" class="input-label">{{ t('admin.proxies.port') }}</label>
            <input
              id="create-proxy-port"
              v-model.number="createForm.port"
              type="number"
              required
              min="1"
              max="65535"
              :placeholder="t('admin.proxies.form.portPlaceholder')"
              class="input"
            />
          </div>
        </div>
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
        <div>
          <label for="create-proxy-username" class="input-label">{{ t('admin.proxies.username') }}</label>
          <input
            id="create-proxy-username"
            v-model="createForm.username"
            type="text"
            class="input"
            :placeholder="t('admin.proxies.optionalAuth')"
          />
        </div>
        <div>
          <label for="create-proxy-password" class="input-label">{{ t('admin.proxies.password') }}</label>
          <div class="relative">
            <input
              v-model="createForm.password"
              id="create-proxy-password"
              :type="createPasswordVisible ? 'text' : 'password'"
              class="input pr-11"
              :placeholder="t('admin.proxies.optionalAuth')"
            />
            <div class="absolute inset-y-0 right-0 flex items-center">
            <button
              type="button"
              class="btn btn-ghost btn-icon"
              :aria-label="t(createPasswordVisible ? 'auth.hidePassword' : 'auth.showPassword')"
              :aria-pressed="createPasswordVisible"
              @click="createPasswordVisible = !createPasswordVisible"
            >
              <Icon :name="createPasswordVisible ? 'eyeOff' : 'eye'" size="md" />
            </button>
            </div>
          </div>
        </div>
        </div>
        <div>
          <label class="input-label">{{ t('admin.proxies.expiresAt') }}</label>
          <div class="mb-2 flex flex-wrap gap-2">
            <button
              v-for="d in EXPIRY_PRESETS"
              :key="d"
              type="button"
              class="btn btn-ghost"
              :aria-pressed="createForm.expires_at === addDaysToBase('', d)"
              @click="createExpiresDays = d"
            >
              {{ t('admin.proxies.nDays', { days: d }) }}
            </button>
          </div>
          <input
            v-model.number="createExpiresDays"
            :aria-label="t('admin.proxies.expiryDaysPlaceholder')"
            type="number"
            min="0"
            class="input mb-2"
            :placeholder="t('admin.proxies.expiryDaysPlaceholder')"
          />
          <input v-model="createForm.expires_at" :aria-label="t('admin.proxies.expiresAt')" type="date" max="9999-12-31" class="input" />
        </div>
        <div>
          <label class="input-label">{{ t('admin.proxies.fallbackMode') }}</label>
          <Select v-model="createForm.fallback_mode" :aria-label="t('admin.proxies.fallbackMode')" :options="[
            { label: t('admin.proxies.fallbackNone'), value: 'none' },
            { label: t('admin.proxies.fallbackProxy'), value: 'proxy' },
            { label: t('admin.proxies.fallbackDirect'), value: 'direct' },
          ]" />
        </div>
        <div v-if="createForm.fallback_mode === 'proxy'">
          <label class="input-label">{{ t('admin.proxies.backupProxy') }}</label>
          <Select v-model="createForm.backup_proxy_id" :aria-label="t('admin.proxies.backupProxy')" :options="backupProxyOptions()" />
        </div>

      </form>

      <!-- Batch Add Form -->
      <div v-else class="space-y-5">
        <div>
          <label for="proxy-batch-input" class="input-label">{{ t('admin.proxies.batchInput') }}</label>
          <textarea
            id="proxy-batch-input"
            v-model="batchInput"
            rows="10"
            class="input font-mono text-sm"
            :placeholder="t('admin.proxies.batchInputPlaceholder')"
            @input="parseBatchInput"
          ></textarea>
          <p class="input-hint mt-2">
            {{ t('admin.proxies.batchInputHint') }}
          </p>
        </div>

        <!-- Parse Result -->
        <div v-if="batchParseResult.total > 0" role="status" class="border-t border-line pt-4">
            <div class="flex flex-wrap items-center gap-x-4 gap-y-2 text-sm tabular-nums">
              <div class="flex items-center gap-1.5">
              <Icon name="checkCircle" size="sm" :stroke-width="2" class="text-primary-500" />
              <span class="text-ink dark:text-ink-muted">
                {{ t('admin.proxies.parsedCount', { count: batchParseResult.valid }) }}
              </span>
            </div>
            <div v-if="batchParseResult.invalid > 0" class="flex items-center gap-1.5">
              <Icon
                name="exclamationCircle"
                size="sm"
                :stroke-width="2"
                class="text-amber-500"
              />
              <span class="text-amber-600 dark:text-amber-400">
                {{ t('admin.proxies.invalidCount', { count: batchParseResult.invalid }) }}
              </span>
            </div>
            <div v-if="batchParseResult.duplicate > 0" class="flex items-center gap-1.5">
              <Icon name="copy" size="sm" class="text-ink-muted" />
              <span class="text-ink-muted dark:text-ink-muted">
                {{ t('admin.proxies.duplicateCount', { count: batchParseResult.duplicate }) }}
              </span>
            </div>
          </div>
        </div>

      </div>

      <template #footer>
        <div class="flex flex-wrap justify-end gap-3">
          <button @click="closeCreateModal" type="button" class="btn btn-ghost">
            {{ t('common.cancel') }}
          </button>
          <button
            v-if="createMode === 'standard'"
            type="submit"
            form="create-proxy-form"
            :disabled="submitting"
            class="btn btn-primary"
          >
            <svg
              v-if="submitting"
              class="-ml-1 mr-2 h-4 w-4 animate-spin"
              fill="none"
              viewBox="0 0 24 24"
            >
              <circle
                class="opacity-25"
                cx="12"
                cy="12"
                r="10"
                stroke="currentColor"
                stroke-width="4"
              ></circle>
              <path
                class="opacity-75"
                fill="currentColor"
                d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
              ></path>
            </svg>
            {{ submitting ? t('admin.proxies.creating') : t('common.create') }}
          </button>
          <button
            v-else
            @click="handleBatchCreate"
            type="button"
            :disabled="submitting || batchParseResult.valid === 0"
            class="btn btn-primary"
          >
            <svg
              v-if="submitting"
              class="-ml-1 mr-2 h-4 w-4 animate-spin"
              fill="none"
              viewBox="0 0 24 24"
            >
              <circle
                class="opacity-25"
                cx="12"
                cy="12"
                r="10"
                stroke="currentColor"
                stroke-width="4"
              ></circle>
              <path
                class="opacity-75"
                fill="currentColor"
                d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
              ></path>
            </svg>
            {{
              submitting
                ? t('admin.proxies.importing')
                : t('admin.proxies.importProxies', { count: batchParseResult.valid })
            }}
          </button>
        </div>
      </template>
    </BaseDialog>

    <!-- Edit Proxy Modal -->
    <BaseDialog
      :show="showEditModal"
      :title="t('admin.proxies.editProxy')"
      width="normal"
      @close="closeEditModal"
    >
      <form
        v-if="editingProxy"
        id="edit-proxy-form"
        @submit.prevent="handleUpdateProxy"
        class="space-y-5"
      >
        <div>
          <label for="edit-proxy-name" class="input-label">{{ t('admin.proxies.name') }}</label>
          <input id="edit-proxy-name" v-model="editForm.name" type="text" required class="input" />
        </div>
        <div>
          <label class="input-label">{{ t('admin.proxies.protocol') }}</label>
          <Select v-model="editForm.protocol" :aria-label="t('admin.proxies.protocol')" :options="protocolSelectOptions" />
        </div>
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-[minmax(0,1fr)_8rem]">
          <div>
            <label for="edit-proxy-host" class="input-label">{{ t('admin.proxies.host') }}</label>
            <input id="edit-proxy-host" v-model="editForm.host" type="text" required class="input" />
          </div>
          <div>
            <label for="edit-proxy-port" class="input-label">{{ t('admin.proxies.port') }}</label>
            <input
              id="edit-proxy-port"
              v-model.number="editForm.port"
              type="number"
              required
              min="1"
              max="65535"
              class="input"
            />
          </div>
        </div>
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
        <div>
          <label for="edit-proxy-username" class="input-label">{{ t('admin.proxies.username') }}</label>
          <input id="edit-proxy-username" v-model="editForm.username" type="text" class="input" />
        </div>
        <div>
          <label for="edit-proxy-password" class="input-label">{{ t('admin.proxies.password') }}</label>
          <div class="relative">
            <input
              v-model="editForm.password"
              id="edit-proxy-password"
              :type="editPasswordVisible ? 'text' : 'password'"
              :placeholder="t('admin.proxies.leaveEmptyToKeep')"
              class="input pr-11"
              @input="editPasswordDirty = true"
            />
            <div class="absolute inset-y-0 right-0 flex items-center">
            <button
              type="button"
              class="btn btn-ghost btn-icon"
              :aria-label="t(editPasswordVisible ? 'auth.hidePassword' : 'auth.showPassword')"
              :aria-pressed="editPasswordVisible"
              @click="editPasswordVisible = !editPasswordVisible"
            >
              <Icon :name="editPasswordVisible ? 'eyeOff' : 'eye'" size="md" />
            </button>
            </div>
          </div>
        </div>
        </div>
        <div>
          <label class="input-label">{{ t('admin.proxies.status') }}</label>
          <Select v-model="editForm.status" :aria-label="t('admin.proxies.status')" :options="editStatusOptions" />
        </div>
        <div>
          <label class="input-label">{{ t('admin.proxies.expiresAt') }}</label>
          <div class="mb-2 flex flex-wrap gap-2">
            <button
              v-for="d in EXPIRY_PRESETS"
              :key="d"
              type="button"
              class="btn btn-ghost"
              :aria-pressed="editForm.expires_at === addDaysToBase(editBaseDate, d)"
              @click="editExpiresDays = d"
            >
              {{ t('admin.proxies.nDays', { days: d }) }}
            </button>
          </div>
          <input
            v-model.number="editExpiresDays"
            :aria-label="t('admin.proxies.expiryDaysPlaceholder')"
            type="number"
            min="0"
            class="input mb-2"
            :placeholder="t('admin.proxies.expiryDaysPlaceholder')"
          />
          <input v-model="editForm.expires_at" :aria-label="t('admin.proxies.expiresAt')" type="date" max="9999-12-31" class="input" />
        </div>
        <div>
          <label class="input-label">{{ t('admin.proxies.fallbackMode') }}</label>
          <Select v-model="editForm.fallback_mode" :aria-label="t('admin.proxies.fallbackMode')" :options="[
            { label: t('admin.proxies.fallbackNone'), value: 'none' },
            { label: t('admin.proxies.fallbackProxy'), value: 'proxy' },
            { label: t('admin.proxies.fallbackDirect'), value: 'direct' },
          ]" />
        </div>
        <div v-if="editForm.fallback_mode === 'proxy'">
          <label class="input-label">{{ t('admin.proxies.backupProxy') }}</label>
          <Select v-model="editForm.backup_proxy_id" :aria-label="t('admin.proxies.backupProxy')" :options="backupProxyOptions(editingProxy?.id)" />
        </div>

      </form>

      <template #footer>
        <div class="flex flex-wrap justify-end gap-3">
          <button @click="closeEditModal" type="button" class="btn btn-ghost">
            {{ t('common.cancel') }}
          </button>
          <button
            v-if="editingProxy"
            type="submit"
            form="edit-proxy-form"
            :disabled="submitting"
            class="btn btn-primary"
          >
            <svg
              v-if="submitting"
              class="-ml-1 mr-2 h-4 w-4 animate-spin"
              fill="none"
              viewBox="0 0 24 24"
            >
              <circle
                class="opacity-25"
                cx="12"
                cy="12"
                r="10"
                stroke="currentColor"
                stroke-width="4"
              ></circle>
              <path
                class="opacity-75"
                fill="currentColor"
                d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
              ></path>
            </svg>
            {{ submitting ? t('admin.proxies.updating') : t('common.update') }}
          </button>
        </div>
      </template>
    </BaseDialog>

    <!-- Delete Confirmation Dialog -->
    <ConfirmDialog
      :show="showDeleteDialog"
      :title="t('admin.proxies.deleteProxy')"
      :message="t('admin.proxies.deleteConfirm', { name: deletingProxy?.name })"
      :confirm-text="t('common.delete')"
      :cancel-text="t('common.cancel')"
      :danger="true"
      @confirm="confirmDelete"
      @cancel="showDeleteDialog = false"
    />

    <!-- Batch Delete Confirmation Dialog -->
    <ConfirmDialog
      :show="showBatchDeleteDialog"
      :title="t('admin.proxies.batchDelete')"
      :message="t('admin.proxies.batchDeleteConfirm', { count: selectedCount })"
      :confirm-text="t('common.delete')"
      :cancel-text="t('common.cancel')"
      :danger="true"
      @confirm="confirmBatchDelete"
      @cancel="showBatchDeleteDialog = false"
    />
    <ConfirmDialog
      :show="showExportDataDialog"
      :title="t('admin.proxies.dataExport')"
      :message="t('admin.proxies.dataExportConfirmMessage')"
      :confirm-text="t('admin.proxies.dataExportConfirm')"
      :cancel-text="t('common.cancel')"
      @confirm="handleExportData"
      @cancel="showExportDataDialog = false"
    />

    <ImportDataModal
      :show="showImportData"
      @close="showImportData = false"
      @imported="handleDataImported"
    />

    <BaseDialog
      :show="showQualityReportDialog"
      :title="t('admin.proxies.qualityReportTitle')"
      width="normal"
      @close="closeQualityReportDialog"
    >
      <div v-if="qualityReport" class="space-y-4">
        <section class="border-b border-line pb-4">
          <div class="flex items-start justify-between gap-4">
            <div class="min-w-0 break-words">
              <div class="text-sm font-medium text-ink-strong">
                {{ qualityReportProxy?.name || '-' }}
              </div>
              <div class="mt-1 text-sm leading-6 text-ink-muted">
                {{ qualityReport.summary }}
              </div>
            </div>
            <div class="shrink-0 text-right">
              <div class="text-xl font-semibold tabular-nums text-ink-strong">
                {{ qualityReport.score }}
              </div>
              <div class="text-xs text-ink-muted dark:text-ink-muted">
                {{ t('admin.proxies.qualityGrade', { grade: qualityReport.grade }) }}
              </div>
            </div>
          </div>
          <div class="mt-4 grid grid-cols-1 gap-x-4 gap-y-2 break-words text-xs leading-5 text-ink-muted sm:grid-cols-2">
            <div>{{ t('admin.proxies.qualityExitIP') }}: {{ qualityReport.exit_ip || '-' }}</div>
            <div>{{ t('admin.proxies.qualityCountry') }}: {{ qualityReport.country || '-' }}</div>
            <div>
              {{ t('admin.proxies.qualityBaseLatency') }}:
              {{ typeof qualityReport.base_latency_ms === 'number' ? `${qualityReport.base_latency_ms}ms` : '-' }}
            </div>
            <div>{{ t('admin.proxies.qualityCheckedAt') }}: {{ new Date(qualityReport.checked_at * 1000).toLocaleString() }}</div>
          </div>
        </section>

        <div class="max-h-80 overflow-auto focus-visible:outline focus-visible:outline-2 focus-visible:outline-primary-500" tabindex="0" role="region" :aria-label="t('admin.proxies.qualityReportTitle')">
          <table class="min-w-full divide-y divide-line text-sm dark:divide-line">
            <thead class="bg-surface-muted text-xs uppercase text-ink-muted dark:bg-surface dark:text-ink-muted">
              <tr>
                <th class="whitespace-nowrap px-3 py-2 text-left">{{ t('admin.proxies.qualityTableTarget') }}</th>
                <th class="whitespace-nowrap px-3 py-2 text-left">{{ t('admin.proxies.qualityTableStatus') }}</th>
                <th class="whitespace-nowrap px-3 py-2 text-left">HTTP</th>
                <th class="whitespace-nowrap px-3 py-2 text-left">{{ t('admin.proxies.qualityTableLatency') }}</th>
                <th class="px-3 py-2 text-left">{{ t('admin.proxies.qualityTableMessage') }}</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-line bg-transparent">
              <tr v-for="item in qualityReport.items" :key="item.target">
                <td class="whitespace-nowrap px-3 py-2 text-ink-strong dark:text-white">{{ qualityTargetLabel(item.target) }}</td>
                <td class="whitespace-nowrap px-3 py-2">
                  <span class="badge whitespace-nowrap" :class="qualityStatusClass(item.status)">{{ qualityStatusLabel(item.status) }}</span>
                </td>
                <td class="whitespace-nowrap px-3 py-2 text-ink dark:text-ink-muted">{{ item.http_status ?? '-' }}</td>
                <td class="whitespace-nowrap px-3 py-2 text-ink dark:text-ink-muted">
                  {{ typeof item.latency_ms === 'number' ? `${item.latency_ms}ms` : '-' }}
                </td>
                <td class="px-3 py-2 text-ink dark:text-ink-muted">
                  <span>{{ item.message || '-' }}</span>
                  <span v-if="item.cf_ray" class="ml-1 text-xs text-ink-muted">(cf-ray: {{ item.cf_ray }})</span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
      <template #footer>
        <div class="flex justify-end">
          <button type="button" @click="closeQualityReportDialog" class="btn btn-ghost">
            {{ t('common.close') }}
          </button>
        </div>
      </template>
    </BaseDialog>

    <!-- Proxy Accounts Dialog -->
    <BaseDialog
      :show="showAccountsModal"
      :title="t('admin.proxies.accountsTitle', { name: accountsProxy?.name || '' })"
      width="normal"
      @close="closeAccountsModal"
    >
      <div v-if="accountsLoading" class="flex items-center justify-center py-8 text-sm text-ink-muted">
        <Icon name="refresh" size="md" class="mr-2 animate-spin" />
        {{ t('common.loading') }}
      </div>
      <div v-else-if="proxyAccounts.length === 0" class="py-6 text-center text-sm text-ink-muted">
        {{ t('admin.proxies.accountsEmpty') }}
      </div>
      <div v-else class="max-h-80 overflow-auto focus-visible:outline focus-visible:outline-2 focus-visible:outline-primary-500" tabindex="0" role="region" :aria-label="t('admin.proxies.accountsTitle', { name: accountsProxy?.name || '' })">
        <table class="min-w-full divide-y divide-line text-sm dark:divide-line">
          <thead class="bg-surface-muted text-xs uppercase text-ink-muted dark:bg-surface dark:text-ink-muted">
            <tr>
              <th class="px-4 py-2 text-left">{{ t('admin.proxies.accountName') }}</th>
              <th class="px-4 py-2 text-left">{{ t('admin.accounts.columns.platformType') }}</th>
              <th class="px-4 py-2 text-left">{{ t('admin.proxies.accountNotes') }}</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-line bg-transparent">
            <tr v-for="account in proxyAccounts" :key="account.id">
              <td class="px-4 py-2 font-medium text-ink-strong dark:text-white">{{ account.name }}</td>
              <td class="px-4 py-2">
                <PlatformTypeBadge :platform="account.platform" :type="account.type" />
              </td>
              <td class="px-4 py-2 text-ink dark:text-ink-muted">
                {{ account.notes || '-' }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <template #footer>
        <div class="flex justify-end">
          <button type="button" @click="closeAccountsModal" class="btn btn-ghost">
            {{ t('common.close') }}
          </button>
        </div>
      </template>
    </BaseDialog>
  </AppLayout>
</template>

<script setup lang="ts">
import { ref, reactive, computed, nextTick, useId, onMounted, onUnmounted, watch } from 'vue'
import { getFloatingPanelPosition } from '@/utils/floatingPanel'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { adminAPI } from '@/api/admin'
import type {
  Proxy,
  ProxyAccountSummary,
  ProxyProtocol,
  ProxyQualityCheckResult,
  ProjectMihomoNode,
  ProjectMihomoSubscriptionFetchMode,
  ProjectMihomoSettings
} from '@/types'
import type { Column } from '@/components/common/types'
import AppLayout from '@/components/layout/AppLayout.vue'
import TablePageLayout from '@/components/layout/TablePageLayout.vue'
import DataTable from '@/components/common/DataTable.vue'
import Pagination from '@/components/common/Pagination.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import ImportDataModal from '@/components/admin/proxy/ImportDataModal.vue'
import Select, { type SelectOption } from '@/components/common/Select.vue'
import ProxyAdBanner from '@/components/common/ProxyAdBanner.vue'
import Toggle from '@/components/common/Toggle.vue'
import Icon from '@/components/icons/Icon.vue'
import PlatformTypeBadge from '@/components/common/PlatformTypeBadge.vue'
import { useClipboard } from '@/composables/useClipboard'
import { useSwipeSelect } from '@/composables/useSwipeSelect'
import { useTableSelection } from '@/composables/useTableSelection'
import { getPersistedPageSize } from '@/composables/usePersistedPageSize'
import { formatDateTime } from '@/utils/format'
import { proxyExpiryBadgeClass, proxyExpiryLabelKey } from '@/utils/proxyExpiry'

const { t } = useI18n()
const appStore = useAppStore()
const { copyToClipboard } = useClipboard()

const columns = computed<Column[]>(() => [
  { key: 'select', label: '', sortable: false },
  { key: 'name', label: t('admin.proxies.columns.name'), sortable: true },
  { key: 'protocol', label: t('admin.proxies.columns.protocol'), sortable: true },
  { key: 'address', label: t('admin.proxies.columns.address'), sortable: false },
  { key: 'auth', label: t('admin.proxies.columns.auth'), sortable: false },
  { key: 'location', label: t('admin.proxies.columns.location'), sortable: false },
  { key: 'account_count', label: t('admin.proxies.columns.accounts'), sortable: true },
  { key: 'latency', label: t('admin.proxies.columns.latency'), sortable: false },
  { key: 'expiry', label: t('admin.proxies.columns.expiry'), sortable: true },
  { key: 'created_at', label: t('admin.proxies.columns.createdAt'), sortable: true },
  { key: 'status', label: t('admin.proxies.columns.status'), sortable: true },
  { key: 'actions', label: t('admin.proxies.columns.actions'), sortable: false }
])

// Filter options
const protocolOptions = computed(() => [
  { value: '', label: t('admin.proxies.allProtocols') },
  { value: 'http', label: 'HTTP' },
  { value: 'https', label: 'HTTPS' },
  { value: 'socks5', label: 'SOCKS5' },
  { value: 'socks5h', label: 'SOCKS5H' }
])

const statusOptions = computed(() => [
  { value: '', label: t('admin.proxies.allStatus') },
  { value: 'active', label: t('admin.accounts.status.active') },
  { value: 'inactive', label: t('admin.accounts.status.inactive') },
  { value: 'expired', label: t('admin.proxies.expired') }
])

// Form options
const protocolSelectOptions = computed(() => [
  { value: 'http', label: t('admin.proxies.protocols.http') },
  { value: 'https', label: t('admin.proxies.protocols.https') },
  { value: 'socks5', label: t('admin.proxies.protocols.socks5') },
  { value: 'socks5h', label: t('admin.proxies.protocols.socks5h') }
])

const editStatusOptions = computed(() => [
  { value: 'active', label: t('admin.accounts.status.active') },
  { value: 'inactive', label: t('admin.accounts.status.inactive') }
])

const projectMihomoAvailableNodes = ref<ProjectMihomoNode[]>([])

const formatProjectMihomoNodeLatency = (node: ProjectMihomoNode) => {
  if (typeof node.latency_ms === 'number') {
    return `${node.latency_ms}ms`
  }
  if (node.latency_status === 'failed') {
    return t('admin.proxies.projectMihomo.latencyFailed')
  }
  return t('admin.proxies.projectMihomo.latencyUnknown')
}

const projectMihomoLatencyClass = (node: ProjectMihomoNode) => {
  if (node.latency_status === 'failed') return 'badge-danger'
  if (typeof node.latency_ms !== 'number') return 'badge-gray'
  if (node.latency_ms < 300) return 'badge-success'
  if (node.latency_ms < 800) return 'badge-warning'
  return 'badge-danger'
}

const normalizeProjectMihomoFilterText = (value: string) =>
  value.trim().toLowerCase().replace(/[\s\-_[\]().]/g, '')

const projectMihomoActiveNodeExcludeKeywords = computed(() => {
  const source = projectMihomoNodeExcludeKeywordsText.value.trim()
    ? projectMihomoNodeExcludeKeywordsText.value.split(/\r?\n/)
    : projectMihomoForm.node_exclude_keywords
  return Array.from(new Set((source || [])
    .map((item) => normalizeProjectMihomoFilterText(item))
    .filter(Boolean)))
})

const isProjectMihomoNodeExcludedByForm = (node: ProjectMihomoNode) => {
  if (!projectMihomoForm.node_exclude_enabled) return false
  const name = normalizeProjectMihomoFilterText(node.name)
  if (!name) return false
  return projectMihomoActiveNodeExcludeKeywords.value.some((keyword) => name.includes(keyword))
}

const projectMihomoVisibleNodes = computed(() =>
  projectMihomoAvailableNodes.value.filter((node) => !isProjectMihomoNodeExcludedByForm(node))
)

const projectMihomoNodeValueSet = computed(() => new Set(projectMihomoVisibleNodes.value.map((node) => node.key)))

const projectMihomoFilteredNodes = computed(() => {
  const provider = projectMihomoSelectedProvider.value.trim()
  if (!provider) return []
  return projectMihomoVisibleNodes.value.filter((node) => node.provider === provider)
})

const projectMihomoSubscriptionSources = computed(() => {
  const urls = projectMihomoForm.subscription_urls || []
  const keys = projectMihomoForm.subscription_keys || []
  const names = projectMihomoForm.subscription_names || []
  const fetchModes = projectMihomoForm.subscription_fetch_modes || []
  const contents = projectMihomoForm.subscription_contents || []
  return urls.map((url, index) => {
    const provider = projectMihomoSubscriptionProviderKey(keys[index], index, urls.length)
    const sampleNode = projectMihomoVisibleNodes.value.find((node) => node.provider === provider)
    const customName = names[index]?.trim() || ''
    const fetchMode = normalizeProjectMihomoSubscriptionFetchMode(fetchModes[index])
    return {
      index,
      url,
      provider,
      name: customName,
      fetchMode,
      content: contents[index] || '',
      fetchModeLabel: projectMihomoSubscriptionFetchModeLabel(fetchMode),
      label: customName || sampleNode?.provider_label || projectMihomoSourceLabel(url, index, urls.length),
      nodeCount: projectMihomoVisibleNodes.value.filter((node) => node.provider === provider).length
    }
  })
})

const projectMihomoHasSubscriptionSources = computed(() => projectMihomoSubscriptionSources.value.length > 0)

const projectMihomoSourceLabels = computed(() =>
  new Map(projectMihomoSubscriptionSources.value.map((source) => [source.provider, source.label]))
)

const projectMihomoActiveSubscriptionSource = computed(() => {
  const provider = projectMihomoSelectedProvider.value.trim()
  if (!provider) return null
  return projectMihomoSubscriptionSources.value.find((source) => source.provider === provider) || null
})

const ensureProjectMihomoSelectedProvider = () => {
  const sources = projectMihomoSubscriptionSources.value
  if (!sources.length) {
    projectMihomoSelectedProvider.value = ''
    return
  }

  if (sources.some((source) => source.provider === projectMihomoSelectedProvider.value)) {
    return
  }

  projectMihomoSelectedProvider.value = sources[0].provider
}

const proxies = ref<Proxy[]>([])
const visiblePasswordIds = reactive(new Set<number>())
const copyMenuProxyId = ref<number | null>(null)
const copyMenuId = useId()
let copyMenuElement: HTMLElement | null = null
let copyMenuTrigger: HTMLElement | null = null
const copyMenuStyle = ref<Record<string, string>>({})

function setCopyMenuElement(element: unknown) {
  copyMenuElement = element instanceof HTMLElement ? element : null
}

function positionCopyMenu(event?: Event) {
  if (copyMenuProxyId.value === null) return
  if (event?.target instanceof Node && copyMenuElement?.contains(event.target)) return
  if (!copyMenuTrigger?.isConnected) return closeCopyMenu()
  const position = getFloatingPanelPosition(copyMenuTrigger.getBoundingClientRect(), window.innerWidth, window.innerHeight)
  copyMenuStyle.value = {
    top: position.top === null ? 'auto' : `${position.top}px`,
    bottom: position.bottom === null ? 'auto' : `${position.bottom}px`,
    left: `${position.left}px`,
    width: `${position.width}px`,
    maxHeight: `${position.maxHeight}px`,
  }
}

function outsideCopyMenu(event: Event) {
  if (!(event.target instanceof Node)) return
  if (!copyMenuElement?.contains(event.target) && !copyMenuTrigger?.contains(event.target)) closeCopyMenu()
}

function copyMenuKeydown(event: KeyboardEvent) {
  if (copyMenuProxyId.value !== null && event.key === 'Escape') {
    event.preventDefault()
    closeCopyMenu()
    copyMenuTrigger?.focus()
  }
}
const loading = ref(false)
const searchQuery = ref('')
const filters = reactive({
  protocol: '',
  status: ''
})
const pagination = reactive({
  page: 1,
  page_size: getPersistedPageSize(),
  total: 0,
  pages: 0
})
const sortState = reactive({
  sort_by: 'id',
  sort_order: 'desc' as 'asc' | 'desc'
})

const showCreateModal = ref(false)
const createPasswordVisible = ref(false)
const showEditModal = ref(false)
const editPasswordVisible = ref(false)
const editPasswordDirty = ref(false)
const showImportData = ref(false)
const showDeleteDialog = ref(false)
const showBatchDeleteDialog = ref(false)
const showExportDataDialog = ref(false)
const showAccountsModal = ref(false)
const showProjectMihomoModal = ref(false)
const submitting = ref(false)
const exportingData = ref(false)
const testingProxyIds = ref<Set<number>>(new Set())
const qualityCheckingProxyIds = ref<Set<number>>(new Set())
const batchTesting = ref(false)
const batchQualityChecking = ref(false)
const proxyTableRef = ref<HTMLElement | null>(null)
const {
  selectedSet: selectedProxyIds,
  selectedCount,
  allVisibleSelected,
  isSelected,
  select,
  deselect,
  clear: clearSelectedProxies,
  removeMany: removeSelectedProxies,
  toggleVisible,
  batchUpdate
} = useTableSelection<Proxy>({
  rows: proxies,
  getId: (proxy) => proxy.id
})
useSwipeSelect(proxyTableRef, {
  isSelected,
  select,
  deselect,
  batchUpdate
})
const accountsProxy = ref<Proxy | null>(null)
const proxyAccounts = ref<ProxyAccountSummary[]>([])
const accountsLoading = ref(false)
const editingProxy = ref<Proxy | null>(null)
const deletingProxy = ref<Proxy | null>(null)
const showQualityReportDialog = ref(false)
const qualityReportProxy = ref<Proxy | null>(null)
const qualityReport = ref<ProxyQualityCheckResult | null>(null)
const projectMihomoSubmitting = ref(false)
const projectMihomoProviderTesting = ref<Set<string>>(new Set())
const projectMihomoSingleNodeTesting = ref<Set<string>>(new Set())
const projectMihomoConfigPath = ref('')
const projectMihomoNewSubscriptionName = ref('')
const projectMihomoNewSubscriptionUrl = ref('')
const projectMihomoSelectedProvider = ref('')
const defaultProjectMihomoNodeExcludeKeywords = [
  '香港',
  'Hong Kong',
  'HK',
  'HKG',
  '台湾',
  '台灣',
  'Taiwan',
  'Taipei',
  '台北',
  'TW'
]
const projectMihomoNodeExcludeKeywordsText = ref(defaultProjectMihomoNodeExcludeKeywords.join('\n'))
const defaultProjectMihomoSubscriptionUserAgent = 'clash.meta'
const defaultProjectMihomoSubscriptionFetchMode: ProjectMihomoSubscriptionFetchMode = 'backend'
const projectMihomoProviderMaxSize = 16 * 1024 * 1024
const projectMihomoProviderName = 'project-subscription'

const normalizeProjectMihomoSubscriptionFetchMode = (mode?: string | null): ProjectMihomoSubscriptionFetchMode => {
  if (mode === 'static') return 'static'
  if (mode === 'mihomo') return 'backend'
  return defaultProjectMihomoSubscriptionFetchMode
}

const projectMihomoSubscriptionFetchModeLabel = (mode?: string | null) => {
  switch (normalizeProjectMihomoSubscriptionFetchMode(mode)) {
    case 'backend':
      return t('admin.proxies.projectMihomo.fetchModeBackend')
    case 'static':
      return t('admin.proxies.projectMihomo.fetchModeStatic')
    default:
      return t('admin.proxies.projectMihomo.fetchModeMihomo')
  }
}

const projectMihomoSubscriptionFetchModeHint = (mode?: string | null) => {
  switch (normalizeProjectMihomoSubscriptionFetchMode(mode)) {
    case 'backend':
      return t('admin.proxies.projectMihomo.fetchModeBackendHint')
    case 'static':
      return t('admin.proxies.projectMihomo.fetchModeStaticHint')
    default:
      return t('admin.proxies.projectMihomo.fetchModeMihomoHint')
  }
}

const projectMihomoSubscriptionFetchModeOptions = computed<SelectOption[]>(() => [
  { value: 'backend', label: t('admin.proxies.projectMihomo.fetchModeBackend') },
  { value: 'static', label: t('admin.proxies.projectMihomo.fetchModeStatic') }
])

const projectMihomoForm = reactive<ProjectMihomoSettings>({
  subscription_url: '',
  subscription_urls: [],
  subscription_keys: [],
  subscription_names: [],
  subscription_fetch_modes: [],
  subscription_contents: [],
  subscription_user_agent: defaultProjectMihomoSubscriptionUserAgent,
  update_interval: 3600,
  protocol: 'socks5h',
  target_host: 'mihomo-sub2api',
  start_port: 61000,
  listener_count: 4,
  listener_ports: [61000, 61001, 61002, 61003],
  listener_names: ['project-mihomo-01', 'project-mihomo-02', 'project-mihomo-03', 'project-mihomo-04'],
  controller_url: 'http://mihomo-sub2api:9097',
  controller_secret: '',
  proxy_name_prefix: 'project-mihomo',
  listener_regions: ['', '', '', ''],
  auto_route_enabled: false,
  auto_route_tolerance: 150,
  auto_route_interval: 300,
  node_exclude_enabled: false,
  node_exclude_keywords: defaultProjectMihomoNodeExcludeKeywords.slice()
})

const projectMihomoListenerRows = computed(() =>
  Array.from({ length: Math.max(0, projectMihomoForm.listener_count || 0) }, (_, index) => ({
    index,
    port: projectMihomoForm.listener_ports?.[index] || projectMihomoForm.start_port + index,
    name: projectMihomoForm.listener_names?.[index] || `${projectMihomoForm.proxy_name_prefix || 'project-mihomo'}-${String(index + 1).padStart(2, '0')}`
  }))
)

const projectMihomoSourceLabel = (rawUrl: string, index: number, total: number) => {
  let host = ''
  try {
    host = new URL(rawUrl.trim()).hostname
  } catch {
    host = ''
  }
  const prefix = total > 1 ? `#${index + 1} ` : ''
  return `${prefix}${host || t('admin.proxies.projectMihomo.proxySourceFallback', { index: index + 1 })}`
}

const selectProjectMihomoProvider = (provider: string) => {
  projectMihomoSelectedProvider.value = provider
}

const projectMihomoNodeMeta = (node: ProjectMihomoNode) =>
  [
    node.region || t('admin.proxies.projectMihomo.regionUnknown'),
    projectMihomoSourceLabels.value.get(node.provider || '') || node.provider_label
  ].filter(Boolean).join(' · ')

const projectMihomoQueryDecode = (value: string) => {
  try {
    return decodeURIComponent(value.replace(/\+/g, '%20'))
  } catch {
    return value
  }
}

const projectMihomoLegacyValueLabel = (value: string) => {
  const target = value.trim()
  if (!target) return target
  if (target.includes('::')) {
    const parts = target.split('::', 2)
    const rawName = parts[1] || target
    return projectMihomoQueryDecode(rawName).trim() || target
  }
  return target
}

const findProjectMihomoNodeByValue = (value: string, provider?: string) => {
  const target = value.trim()
  if (!target) return null

  const preferredProvider = (provider || '').trim()
  const candidates = projectMihomoVisibleNodes.value.filter((node) => {
    if (node.key === target || node.name === target || node.region === target) {
      return preferredProvider ? node.provider === preferredProvider : true
    }
    return false
  })
  if (candidates.length > 0) {
    return candidates[0]
  }

  return projectMihomoVisibleNodes.value.find((node) =>
    node.key === target || node.name === target || node.region === target
  ) || null
}

const projectMihomoNodeOption = (node: ProjectMihomoNode): SelectOption => ({
  value: node.key,
  label: node.name,
  key: node.key,
  kind: 'node',
  meta: projectMihomoNodeMeta(node),
  latencyLabel: formatProjectMihomoNodeLatency(node),
  latencyClass: projectMihomoLatencyClass(node),
  providerLabel: node.provider_label
})

const projectMihomoNodeOptionsForListener = (listenerIndex: number): SelectOption[] => {
  const options: SelectOption[] = [
    {
      value: '',
      label: t('admin.proxies.projectMihomo.regionAuto'),
      kind: 'auto',
      meta: projectMihomoForm.auto_route_enabled
        ? t('admin.proxies.projectMihomo.autoRouteAnywhere')
        : ''
    },
    ...(projectMihomoForm.listener_regions || [])
      .map((value, index) => (index === listenerIndex ? value.trim() : ''))
      .filter((value) => value && !projectMihomoNodeValueSet.value.has(value))
      .map((value) => ({
        value,
        label: projectMihomoLegacyValueLabel(value),
        kind: 'legacy',
        meta: t('admin.proxies.projectMihomo.legacyRegion'),
        latencyLabel: '',
        latencyClass: 'badge-gray'
      }))
  ]

  if (projectMihomoForm.auto_route_enabled) {
    const selectedValue = projectMihomoForm.listener_regions?.[listenerIndex]?.trim() || ''
    const regionMap = new Map<string, { value: string; label: string; count: number }>()
    for (const node of projectMihomoFilteredNodes.value) {
      const region = (node.region || '').trim()
      if (!region) continue
      const key = region.toLowerCase()
      const current = regionMap.get(key)
      if (current) {
        current.count += 1
        continue
      }
      regionMap.set(key, {
        value: region,
        label: region,
        count: 1
      })
    }
    if (selectedValue && !selectedValue.includes('::') && selectedValue !== '' && !regionMap.has(selectedValue.toLowerCase())) {
      regionMap.set(selectedValue.toLowerCase(), {
        value: selectedValue,
        label: projectMihomoLegacyValueLabel(selectedValue),
        count: 0
      })
    }
    for (const item of regionMap.values()) {
      options.push({
        value: item.value,
        label: item.label,
        kind: 'region',
        meta: item.count > 0
          ? t('admin.proxies.projectMihomo.autoRouteRegionMeta', { count: item.count })
          : t('admin.proxies.projectMihomo.legacyRegion'),
        latencyLabel: '',
        latencyClass: 'badge-gray'
      })
    }
  }

  const filtered = projectMihomoFilteredNodes.value.slice()
  const selectedNode = findProjectMihomoSelectedNode(listenerIndex)
  if (selectedNode && !filtered.some((node) => node.key === selectedNode.key)) {
    filtered.unshift(selectedNode)
  }

  const seen = new Set<string>()
  for (const node of filtered) {
    if (seen.has(node.key)) continue
    seen.add(node.key)
    options.push(projectMihomoNodeOption(node))
  }
  return options
}

const nextProjectMihomoListenerPort = (ports: number[]) => {
  const used = new Set(ports.filter((port) => Number.isInteger(port) && port > 0 && port <= 65535))
  let port = Number(projectMihomoForm.start_port) || 61000
  if (port < 1 || port > 65535) port = 61000
  while (used.has(port) && port < 65535) port++
  return port
}

const nextProjectMihomoListenerName = (names: string[]) => {
  const prefix = projectMihomoForm.proxy_name_prefix?.trim() || 'project-mihomo'
  const used = new Set(names.map((name) => name.trim()).filter(Boolean))
  let maxIndex = 0
  for (const name of used) {
    if (!name.startsWith(`${prefix}-`)) continue
    const value = Number.parseInt(name.slice(prefix.length + 1), 10)
    if (Number.isFinite(value) && value > maxIndex) maxIndex = value
  }
  let next = Math.max(1, maxIndex + 1)
  let name = `${prefix}-${String(next).padStart(2, '0')}`
  while (used.has(name)) {
    next++
    name = `${prefix}-${String(next).padStart(2, '0')}`
  }
  return name
}

const normalizeProjectMihomoListeners = () => {
  const rawCount = Number(projectMihomoForm.listener_count)
  const count = Math.max(0, Math.min(32, Number.isFinite(rawCount) ? rawCount : 0))
  const ports = (projectMihomoForm.listener_ports || [])
    .map((port) => Number(port))
    .filter((port) => Number.isInteger(port) && port > 0 && port <= 65535)
    .slice(0, count)
  const names = (projectMihomoForm.listener_names || [])
    .map((name) => name.trim())
    .filter(Boolean)
    .slice(0, count)
  const regions = (projectMihomoForm.listener_regions || [])
    .map((region) => region.trim())
    .slice(0, count)

  while (ports.length < count) ports.push(nextProjectMihomoListenerPort(ports))
  while (names.length < count) names.push(nextProjectMihomoListenerName(names))
  while (regions.length < count) regions.push('')

  projectMihomoForm.listener_count = count
  projectMihomoForm.listener_ports = ports
  projectMihomoForm.listener_names = names
  projectMihomoForm.listener_regions = regions
}

const appendProjectMihomoListener = () => {
  normalizeProjectMihomoListeners()
  if ((projectMihomoForm.listener_count || 0) >= 32) return
  const ports = [...(projectMihomoForm.listener_ports || [])]
  const names = [...(projectMihomoForm.listener_names || [])]
  const regions = [...(projectMihomoForm.listener_regions || [])]
  ports.push(nextProjectMihomoListenerPort(ports))
  names.push(nextProjectMihomoListenerName(names))
  regions.push('')
  projectMihomoForm.listener_ports = ports
  projectMihomoForm.listener_names = names
  projectMihomoForm.listener_regions = regions
  projectMihomoForm.listener_count = ports.length
}

const removeProjectMihomoListener = (index: number) => {
  if (index < 0 || index >= projectMihomoForm.listener_count) return
  projectMihomoForm.listener_ports = (projectMihomoForm.listener_ports || []).filter((_, current) => current !== index)
  projectMihomoForm.listener_names = (projectMihomoForm.listener_names || []).filter((_, current) => current !== index)
  projectMihomoForm.listener_regions = (projectMihomoForm.listener_regions || []).filter((_, current) => current !== index)
  projectMihomoForm.listener_count = projectMihomoForm.listener_ports.length
  normalizeProjectMihomoListeners()
}

const normalizeProjectMihomoNodeExcludeKeywords = () => {
  const keywords = projectMihomoNodeExcludeKeywordsText.value
    .split(/\r?\n/)
    .map((item) => item.trim())
    .filter(Boolean)
  projectMihomoForm.node_exclude_keywords = keywords.length
    ? Array.from(new Set(keywords))
    : defaultProjectMihomoNodeExcludeKeywords.slice()
  projectMihomoNodeExcludeKeywordsText.value = projectMihomoForm.node_exclude_keywords.join('\n')
}

const normalizeProjectMihomoSubscriptionFetchModes = () => {
  const count = projectMihomoForm.subscription_urls?.length || 0
  projectMihomoForm.subscription_fetch_modes = Array.from({ length: count }, (_, index) =>
    normalizeProjectMihomoSubscriptionFetchMode(projectMihomoForm.subscription_fetch_modes?.[index])
  )
  normalizeProjectMihomoSubscriptionKeys()
  normalizeProjectMihomoSubscriptionContents()
}

const normalizeProjectMihomoSubscriptionKey = (key?: string | null) => {
  const normalized = (key || '')
    .trim()
    .toLowerCase()
    .replace(/[^a-z0-9_-]+/g, '-')
    .replace(/^[-_]+|[-_]+$/g, '')
  if (!normalized) return ''
  if (normalized === projectMihomoProviderName || normalized.startsWith(`${projectMihomoProviderName}-`)) {
    return normalized
  }
  return `${projectMihomoProviderName}-${normalized}`
}

const projectMihomoProviderNameForIndex = (index: number, total: number) =>
  total > 1
    ? `${projectMihomoProviderName}-${String(index + 1).padStart(2, '0')}`
    : projectMihomoProviderName

const uniqueProjectMihomoSubscriptionKey = (key: string, seen: Set<string>) => {
  const base = normalizeProjectMihomoSubscriptionKey(key) || projectMihomoProviderName
  let current = base
  let suffix = 2
  while (seen.has(current)) {
    current = `${base}-${String(suffix).padStart(2, '0')}`
    suffix += 1
  }
  seen.add(current)
  return current
}

const projectMihomoSubscriptionProviderKey = (key: string | undefined, index: number, total: number) =>
  normalizeProjectMihomoSubscriptionKey(key) || projectMihomoProviderNameForIndex(index, total)

const normalizeProjectMihomoSubscriptionKeys = () => {
  const count = projectMihomoForm.subscription_urls?.length || 0
  const seen = new Set<string>()
  projectMihomoForm.subscription_keys = Array.from({ length: count }, (_, index) =>
    uniqueProjectMihomoSubscriptionKey(
      projectMihomoForm.subscription_keys?.[index] || projectMihomoProviderNameForIndex(index, count),
      seen
    )
  )
}

const createProjectMihomoSubscriptionKey = (name: string, url: string) => {
  const host = (() => {
    try {
      return new URL(url.trim()).hostname
    } catch {
      return ''
    }
  })()
  const seed = name.trim() || host || 'source'
  const suffix = `${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 7)}`
  const seen = new Set((projectMihomoForm.subscription_keys || []).map((item) => normalizeProjectMihomoSubscriptionKey(item)))
  return uniqueProjectMihomoSubscriptionKey(`${seed}-${suffix}`, seen)
}

const normalizeProjectMihomoSubscriptionContents = () => {
  const count = projectMihomoForm.subscription_urls?.length || 0
  projectMihomoForm.subscription_contents = Array.from({ length: count }, (_, index) =>
    projectMihomoForm.subscription_contents?.[index] || ''
  )
}

const normalizeProjectMihomoSubscriptionUrls = () => {
  const urls = projectMihomoForm.subscription_urls || []
  const pairs = urls
    .map((item, index) => ({
      url: item.trim(),
      key: projectMihomoSubscriptionProviderKey(projectMihomoForm.subscription_keys?.[index], index, urls.length),
      name: projectMihomoForm.subscription_names?.[index]?.trim() || '',
      fetchMode: normalizeProjectMihomoSubscriptionFetchMode(projectMihomoForm.subscription_fetch_modes?.[index]),
      content: projectMihomoForm.subscription_contents?.[index] || ''
    }))
    .filter((item) => item.url)

  const deduped: Array<{ url: string; key: string; name: string; fetchMode: ProjectMihomoSubscriptionFetchMode; content: string }> = []
  const seen = new Set<string>()
  const seenKeys = new Set<string>()
  for (const item of pairs) {
    if (seen.has(item.url)) continue
    seen.add(item.url)
    deduped.push({
      ...item,
      key: uniqueProjectMihomoSubscriptionKey(item.key, seenKeys)
    })
  }

  projectMihomoForm.subscription_urls = deduped.map((item) => item.url)
  projectMihomoForm.subscription_keys = deduped.map((item) => item.key)
  projectMihomoForm.subscription_names = deduped.map((item) => item.name)
  projectMihomoForm.subscription_fetch_modes = deduped.map((item) => item.fetchMode)
  projectMihomoForm.subscription_contents = deduped.map((item) => item.content)
  projectMihomoForm.subscription_url = projectMihomoForm.subscription_urls[0] || ''
  ensureProjectMihomoSelectedProvider()
}

const syncProjectMihomoSubscriptionUrlsFromForm = () => {
  const sourceUrls = projectMihomoForm.subscription_urls?.length
    ? projectMihomoForm.subscription_urls
    : [projectMihomoForm.subscription_url]
  projectMihomoForm.subscription_urls = sourceUrls
  normalizeProjectMihomoSubscriptionUrls()
  ensureProjectMihomoSelectedProvider()
}

const createProjectMihomoStaticSourceId = (name: string) => {
  const slug = encodeURIComponent((name || 'manual').trim().replace(/\s+/g, '-'))
  return `static://project-mihomo/${slug}-${Date.now()}`
}

const projectMihomoYamlFileName = (file: File) =>
  file.name.replace(/\.(ya?ml|txt)$/i, '').trim() || 'YAML'

const selectProjectMihomoSourceByIndex = (index: number) => {
  const source = projectMihomoSubscriptionSources.value[index]
  if (!source) {
    projectMihomoSelectedProvider.value = ''
    return
  }
  projectMihomoSelectedProvider.value = source.provider
}

const applyProjectMihomoStaticYamlContent = (name: string, content: string, targetIndex?: number) => {
  const urls = projectMihomoForm.subscription_urls || []
  if (typeof targetIndex === 'number' && targetIndex >= 0 && targetIndex < urls.length) {
    if (!projectMihomoForm.subscription_keys[targetIndex]) {
      projectMihomoForm.subscription_keys[targetIndex] = createProjectMihomoSubscriptionKey(name, urls[targetIndex])
    }
    projectMihomoForm.subscription_names[targetIndex] = projectMihomoForm.subscription_names[targetIndex]?.trim() || name
    projectMihomoForm.subscription_urls[targetIndex] = projectMihomoForm.subscription_urls[targetIndex]?.trim() || createProjectMihomoStaticSourceId(name)
    projectMihomoForm.subscription_fetch_modes[targetIndex] = 'static'
    normalizeProjectMihomoSubscriptionContents()
    projectMihomoForm.subscription_contents[targetIndex] = content
    normalizeProjectMihomoSubscriptionUrls()
    selectProjectMihomoSourceByIndex(Math.min(targetIndex, projectMihomoForm.subscription_urls.length - 1))
    return
  }

  const value = createProjectMihomoStaticSourceId(name)
  projectMihomoForm.subscription_urls = [...(projectMihomoForm.subscription_urls || []), value]
  projectMihomoForm.subscription_keys = [...(projectMihomoForm.subscription_keys || []), createProjectMihomoSubscriptionKey(name, value)]
  projectMihomoForm.subscription_names = [...(projectMihomoForm.subscription_names || []), name]
  projectMihomoForm.subscription_fetch_modes = [...(projectMihomoForm.subscription_fetch_modes || []), 'static']
  projectMihomoForm.subscription_contents = [...(projectMihomoForm.subscription_contents || []), content]
  normalizeProjectMihomoSubscriptionUrls()
  const addedIndex = Math.max(0, projectMihomoForm.subscription_urls.findIndex((item) => item === value))
  selectProjectMihomoSourceByIndex(addedIndex)
}

const uploadProjectMihomoStaticYaml = async (event: Event, targetIndex?: number) => {
  const input = event.target as HTMLInputElement | null
  const file = input?.files?.[0]
  if (!file) return

  try {
    if (file.size > projectMihomoProviderMaxSize) {
      appStore.showError(t('admin.proxies.projectMihomo.yamlFileTooLarge'))
      return
    }
    const content = await file.text()
    if (!content.trim()) {
      appStore.showError(t('admin.proxies.projectMihomo.yamlFileEmpty'))
      return
    }
    const name = projectMihomoYamlFileName(file)
    applyProjectMihomoStaticYamlContent(name, content, targetIndex)
    appStore.showSuccess(t('admin.proxies.projectMihomo.yamlFileLoaded', { name: file.name }))
  } catch (error: any) {
    appStore.showError(error?.message || t('admin.proxies.projectMihomo.yamlFileLoadFailed'))
  } finally {
    if (input) {
      input.value = ''
    }
  }
}

const addProjectMihomoSubscriptionUrl = () => {
  const inputUrl = projectMihomoNewSubscriptionUrl.value.trim()
  const name = projectMihomoNewSubscriptionName.value.trim()
  if (!inputUrl && !name) return
  const fetchMode: ProjectMihomoSubscriptionFetchMode = inputUrl
    ? defaultProjectMihomoSubscriptionFetchMode
    : 'static'
  const value = inputUrl || createProjectMihomoStaticSourceId(name)
  projectMihomoForm.subscription_urls = [...(projectMihomoForm.subscription_urls || []), value]
  projectMihomoForm.subscription_keys = [...(projectMihomoForm.subscription_keys || []), createProjectMihomoSubscriptionKey(name, value)]
  projectMihomoForm.subscription_names = [...(projectMihomoForm.subscription_names || []), name]
  projectMihomoForm.subscription_fetch_modes = [
    ...(projectMihomoForm.subscription_fetch_modes || []),
    fetchMode
  ]
  projectMihomoForm.subscription_contents = [...(projectMihomoForm.subscription_contents || []), '']
  normalizeProjectMihomoSubscriptionUrls()
  const addedIndex = Math.max(0, projectMihomoForm.subscription_urls.findIndex((item) => item === value))
  selectProjectMihomoSourceByIndex(addedIndex)
  projectMihomoNewSubscriptionName.value = ''
  projectMihomoNewSubscriptionUrl.value = ''
}

const removeProjectMihomoSubscriptionUrl = (index: number) => {
  const remainingSources = projectMihomoSubscriptionSources.value.filter((source) => source.index !== index)
  projectMihomoSelectedProvider.value = remainingSources[Math.min(index, remainingSources.length - 1)]?.provider || ''
  projectMihomoForm.subscription_urls = (projectMihomoForm.subscription_urls || []).filter((_, current) => current !== index)
  projectMihomoForm.subscription_keys = (projectMihomoForm.subscription_keys || []).filter((_, current) => current !== index)
  projectMihomoForm.subscription_names = (projectMihomoForm.subscription_names || []).filter((_, current) => current !== index)
  projectMihomoForm.subscription_fetch_modes = (projectMihomoForm.subscription_fetch_modes || []).filter((_, current) => current !== index)
  projectMihomoForm.subscription_contents = (projectMihomoForm.subscription_contents || []).filter((_, current) => current !== index)
  normalizeProjectMihomoSubscriptionUrls()
}

const buildProjectMihomoPayload = (forceRemoveInUse = false): ProjectMihomoSettings => ({
  ...projectMihomoForm,
  subscription_urls: [...(projectMihomoForm.subscription_urls || [])],
  subscription_keys: [...(projectMihomoForm.subscription_keys || [])],
  subscription_names: [...(projectMihomoForm.subscription_names || [])],
  subscription_fetch_modes: [...(projectMihomoForm.subscription_fetch_modes || [])],
  subscription_contents: [...(projectMihomoForm.subscription_contents || [])],
  listener_ports: [...(projectMihomoForm.listener_ports || [])],
  listener_names: [...(projectMihomoForm.listener_names || [])],
  listener_regions: [...(projectMihomoForm.listener_regions || [])],
  node_exclude_keywords: [...(projectMihomoForm.node_exclude_keywords || [])],
  force_remove_in_use: forceRemoveInUse
})

const confirmProjectMihomoProxyInUse = (error: any) => {
  if (error?.reason !== 'PROJECT_MIHOMO_PROXY_IN_USE') return false
  const metadata = error.metadata || {}
  return window.confirm(t('admin.proxies.projectMihomo.proxyInUseConfirm', {
    count: metadata.account_count || 0,
    proxies: metadata.proxies || '-',
    accounts: metadata.accounts || '-'
  }))
}

const projectMihomoErrorMessage = (error: any, fallback: string) =>
  error?.metadata?.detail || error?.message || fallback

const findProjectMihomoSelectedNode = (listenerIndex: number) => {
  const key = projectMihomoForm.listener_regions?.[listenerIndex]?.trim()
  if (!key) return null
  if (projectMihomoForm.auto_route_enabled && !key.includes('::')) return null

  const providerFromKey = key.includes('::')
    ? projectMihomoQueryDecode(key.split('::', 1)[0])
    : projectMihomoSelectedProvider.value.trim() || projectMihomoSubscriptionSources.value[0]?.provider || ''
  return findProjectMihomoNodeByValue(key, providerFromKey)
}

const canTestProjectMihomoListener = (listenerIndex: number) => {
  if (!projectMihomoForm.auto_route_enabled) return !!findProjectMihomoSelectedNode(listenerIndex)
  const value = projectMihomoForm.listener_regions?.[listenerIndex]?.trim() || ''
  return value.includes('::')
}

const isProjectMihomoNodeTestingByKey = (nodeKey: string) => projectMihomoSingleNodeTesting.value.has(nodeKey)

const isProjectMihomoProviderTesting = (provider: string) => projectMihomoProviderTesting.value.has(provider)

const projectMihomoSelectedListenerNodes = () => {
  const selected = new Map<string, ProjectMihomoNode>()
  for (let index = 0; index < projectMihomoForm.listener_count; index++) {
    const node = findProjectMihomoSelectedNode(index)
    if (!node?.key) continue
    selected.set(node.key, node)
  }
  return Array.from(selected.values())
}

const upsertProjectMihomoNodeResult = (result: ProjectMihomoNode) => {
  const current = projectMihomoAvailableNodes.value.slice()
  const index = current.findIndex((node) => node.key === result.key)
  if (index >= 0) {
    current[index] = result
  } else {
    current.unshift(result)
  }
  projectMihomoAvailableNodes.value = current
}

const applyProjectMihomoCurrentSelections = (currentSelections?: string[]) => {
  if (projectMihomoForm.auto_route_enabled || !currentSelections?.length) return
  const regions = [...(projectMihomoForm.listener_regions || [])]
  let changed = false

  for (let index = 0; index < projectMihomoForm.listener_count; index++) {
    const value = currentSelections[index]?.trim()
    if (!value) continue
    const matched = findProjectMihomoNodeByValue(value)
    regions[index] = matched?.key || value
    changed = true
  }

  if (changed) {
    projectMihomoForm.listener_regions = regions
    normalizeProjectMihomoListeners()
  }
}

const normalizeProjectMihomoTestNodesForSource = (
  nodes: ProjectMihomoNode[],
  source: { provider: string; name?: string }
) => nodes.map((node) => ({
  ...node,
  key: node.provider === source.provider
    ? node.key
    : `${encodeURIComponent(source.provider)}::${encodeURIComponent(node.name)}`,
  provider: source.provider,
  provider_label: source.name?.trim() || node.provider_label
}))

const setProjectMihomoSelectedNodesTesting = (nodes: ProjectMihomoNode[], testing: boolean) => {
  const next = new Set(projectMihomoSingleNodeTesting.value)
  for (const node of nodes) {
    if (!node.key) continue
    if (testing) {
      next.add(node.key)
    } else {
      next.delete(node.key)
    }
  }
  projectMihomoSingleNodeTesting.value = next
}

const testProjectMihomoSelectedListenerNodes = async () => {
  const nodes = projectMihomoSelectedListenerNodes()
  if (!nodes.length) {
    return { selected: 0, tested: 0, failed: 0, requestFailed: false }
  }

  setProjectMihomoSelectedNodesTesting(nodes, true)
  try {
    const result = await adminAPI.proxies.testProjectMihomoSelectedNodes(buildProjectMihomoPayload(), nodes)
    const testedNodes = result.nodes || []
    for (const node of testedNodes) {
      upsertProjectMihomoNodeResult(node)
    }
    return {
      selected: nodes.length,
      tested: testedNodes.length,
      failed: testedNodes.filter((node) => node.latency_status === 'failed').length,
      requestFailed: false
    }
  } catch (error) {
    console.error('Error testing selected project mihomo nodes:', error)
    return { selected: nodes.length, tested: 0, failed: nodes.length, requestFailed: true }
  } finally {
    setProjectMihomoSelectedNodesTesting(nodes, false)
  }
}

const testProjectMihomoSingleNode = async (node: ProjectMihomoNode | null) => {
  if (!node?.key) return
  const next = new Set(projectMihomoSingleNodeTesting.value)
  next.add(node.key)
  projectMihomoSingleNodeTesting.value = next
  try {
    normalizeProjectMihomoListeners()
    normalizeProjectMihomoSubscriptionUrls()
    normalizeProjectMihomoNodeExcludeKeywords()
    const result = await adminAPI.proxies.testProjectMihomoNode(buildProjectMihomoPayload(), node)
    upsertProjectMihomoNodeResult(result)
    appStore.showSuccess(t('admin.proxies.projectMihomo.testSingleNodeLatencyDone', { name: result.name }))
  } catch (error: any) {
    appStore.showError(projectMihomoErrorMessage(error, t('admin.proxies.projectMihomo.testSingleNodeLatencyFailed')))
  } finally {
    const done = new Set(projectMihomoSingleNodeTesting.value)
    done.delete(node.key)
    projectMihomoSingleNodeTesting.value = done
  }
}

watch(
  () => projectMihomoForm.listener_count,
  () => {
    normalizeProjectMihomoListeners()
  },
  { immediate: true }
)

// Batch import state
const createMode = ref<'standard' | 'batch'>('standard')
const batchInput = ref('')
const batchParseResult = reactive({
  total: 0,
  valid: 0,
  invalid: 0,
  duplicate: 0,
  proxies: [] as Array<{
    protocol: ProxyProtocol
    host: string
    port: number
    username: string
    password: string
  }>
})

const createForm = reactive({
  name: '',
  protocol: 'http' as ProxyProtocol,
  host: '',
  port: 8080,
  username: '',
  password: '',
  expires_at: '' as string,
  fallback_mode: 'none' as 'none' | 'proxy' | 'direct',
  backup_proxy_id: null as number | null,
  expiry_warn_days: 7 as number,
})

const editForm = reactive({
  name: '',
  protocol: 'http' as ProxyProtocol,
  host: '',
  port: 8080,
  username: '',
  password: '',
  status: 'active' as 'active' | 'inactive' | 'expired',
  expires_at: '' as string,
  fallback_mode: 'none' as 'none' | 'proxy' | 'direct',
  backup_proxy_id: null as number | null,
  expiry_warn_days: 7 as number,
})

const allProxiesForBackup = ref<Proxy[]>([])
const loadBackupProxyOptions = async () => {
  allProxiesForBackup.value = await adminAPI.proxies.getAllWithCount()
}
const backupProxyOptions = (excludeId?: number) =>
  allProxiesForBackup.value
    .filter(p => p.id !== excludeId)
    .map(p => ({ label: `${p.name} (${p.host}:${p.port})`, value: p.id }))

let abortController: AbortController | null = null

const isAbortError = (error: unknown) => {
  if (!error || typeof error !== 'object') return false
  const maybeError = error as { name?: string; code?: string }
  return maybeError.name === 'AbortError' || maybeError.code === 'ERR_CANCELED'
}

const toggleSelectRow = (id: number, event: Event) => {
  const target = event.target as HTMLInputElement
  if (target.checked) {
    select(id)
    return
  }
  deselect(id)
}

const toggleSelectAllVisible = (event: Event) => {
  const target = event.target as HTMLInputElement
  toggleVisible(target.checked)
}

const buildProxyQueryFilters = () => ({
  protocol: filters.protocol || undefined,
  status: (filters.status || undefined) as 'active' | 'inactive' | 'expired' | undefined,
  search: searchQuery.value.trim() || undefined,
  sort_by: sortState.sort_by,
  sort_order: sortState.sort_order
})

const loadProxies = async () => {
  if (abortController) {
    abortController.abort()
  }
  const currentAbortController = new AbortController()
  abortController = currentAbortController
  loading.value = true
  try {
    const response = await adminAPI.proxies.list(
      pagination.page,
      pagination.page_size,
      buildProxyQueryFilters(),
      { signal: currentAbortController.signal }
    )
    if (currentAbortController.signal.aborted || abortController !== currentAbortController) {
      return
    }
    proxies.value = response.items
    pagination.total = response.total
    pagination.pages = response.pages
  } catch (error) {
    if (isAbortError(error)) {
      return
    }
    appStore.showError(t('admin.proxies.failedToLoad'))
    console.error('Error loading proxies:', error)
  } finally {
    if (abortController === currentAbortController) {
      loading.value = false
      abortController = null
    }
  }
}

const handleFilterChange = () => {
  pagination.page = 1
  loadProxies()
}

let searchTimeout: ReturnType<typeof setTimeout>
const handleSearch = () => {
  clearTimeout(searchTimeout)
  searchTimeout = setTimeout(() => {
    pagination.page = 1
    loadProxies()
  }, 300)
}

const handlePageChange = (page: number) => {
  pagination.page = page
  loadProxies()
}

const handlePageSizeChange = (pageSize: number) => {
  pagination.page_size = pageSize
  pagination.page = 1
  loadProxies()
}

const handleSort = (key: string, order: 'asc' | 'desc') => {
  sortState.sort_by = key
  sortState.sort_order = order
  pagination.page = 1
  loadProxies()
}

const closeCreateModal = () => {
  showCreateModal.value = false
  createMode.value = 'standard'
  createForm.name = ''
  createForm.protocol = 'http'
  createForm.host = ''
  createForm.port = 8080
  createForm.username = ''
  createForm.password = ''
  createForm.expires_at = ''
  createForm.fallback_mode = 'none'
  createForm.backup_proxy_id = null
  createForm.expiry_warn_days = 7
  createPasswordVisible.value = false
  batchInput.value = ''
  batchParseResult.total = 0
  batchParseResult.valid = 0
  batchParseResult.invalid = 0
  batchParseResult.duplicate = 0
  batchParseResult.proxies = []
}

const handleDataImported = () => {
  showImportData.value = false
  loadProxies()
}

const loadProjectMihomo = async () => {
  try {
    const result = await adminAPI.proxies.getProjectMihomo()
    Object.assign(projectMihomoForm, result.settings)
    normalizeProjectMihomoListeners()
    projectMihomoNodeExcludeKeywordsText.value = (projectMihomoForm.node_exclude_keywords?.length
      ? projectMihomoForm.node_exclude_keywords
      : defaultProjectMihomoNodeExcludeKeywords
    ).join('\n')
    syncProjectMihomoSubscriptionUrlsFromForm()
    projectMihomoConfigPath.value = result.config_path
    projectMihomoAvailableNodes.value = result.available_nodes || []
    applyProjectMihomoCurrentSelections(result.current_selections)
  } catch (error) {
    console.error('Error loading project mihomo:', error)
  }
}

const saveProjectMihomo = async () => {
  projectMihomoSubmitting.value = true
  try {
    normalizeProjectMihomoListeners()
    normalizeProjectMihomoSubscriptionUrls()
    normalizeProjectMihomoNodeExcludeKeywords()
    const result = await adminAPI.proxies.updateProjectMihomo(buildProjectMihomoPayload())
    Object.assign(projectMihomoForm, result)
    normalizeProjectMihomoListeners()
    projectMihomoNodeExcludeKeywordsText.value = projectMihomoForm.node_exclude_keywords.join('\n')
    syncProjectMihomoSubscriptionUrlsFromForm()
    appStore.showSuccess(t('admin.proxies.projectMihomo.saved'))
  } catch (error: any) {
    if (confirmProjectMihomoProxyInUse(error)) {
      try {
        const result = await adminAPI.proxies.updateProjectMihomo(buildProjectMihomoPayload(true))
        Object.assign(projectMihomoForm, result)
        normalizeProjectMihomoListeners()
        projectMihomoNodeExcludeKeywordsText.value = projectMihomoForm.node_exclude_keywords.join('\n')
        syncProjectMihomoSubscriptionUrlsFromForm()
        await loadProxies()
        appStore.showSuccess(t('admin.proxies.projectMihomo.saved'))
        return
      } catch (retryError: any) {
        appStore.showError(projectMihomoErrorMessage(retryError, t('admin.proxies.projectMihomo.saveFailed')))
        return
      }
    }
    appStore.showError(projectMihomoErrorMessage(error, t('admin.proxies.projectMihomo.saveFailed')))
  } finally {
    projectMihomoSubmitting.value = false
  }
}

const syncProjectMihomoConfig = async () => {
  projectMihomoSubmitting.value = true
  try {
    normalizeProjectMihomoListeners()
    normalizeProjectMihomoSubscriptionUrls()
    normalizeProjectMihomoNodeExcludeKeywords()
    const result = await adminAPI.proxies.syncProjectMihomo(buildProjectMihomoPayload())
    projectMihomoConfigPath.value = result.config_path
    appStore.showSuccess(t('admin.proxies.projectMihomo.syncDone', { created: result.created, reused: result.reused, assigned: result.assigned }))
    await Promise.all([loadProjectMihomo(), loadProxies()])
    return true
  } catch (error: any) {
    if (confirmProjectMihomoProxyInUse(error)) {
      try {
        const result = await adminAPI.proxies.syncProjectMihomo(buildProjectMihomoPayload(true))
        projectMihomoConfigPath.value = result.config_path
        appStore.showSuccess(t('admin.proxies.projectMihomo.syncDone', { created: result.created, reused: result.reused, assigned: result.assigned }))
        await Promise.all([loadProjectMihomo(), loadProxies()])
        return true
      } catch (retryError: any) {
        appStore.showError(projectMihomoErrorMessage(retryError, t('admin.proxies.projectMihomo.syncFailed')))
        return false
      }
    }
    appStore.showError(projectMihomoErrorMessage(error, t('admin.proxies.projectMihomo.syncFailed')))
  } finally {
    projectMihomoSubmitting.value = false
  }
  return false
}

const testProjectMihomoSourceNodes = async (source: {
  index: number
  provider: string
  url: string
  name?: string
  fetchMode?: ProjectMihomoSubscriptionFetchMode
  content?: string
}) => {
  const url = source.url.trim()
  if (!url) return

  const next = new Set(projectMihomoProviderTesting.value)
  next.add(source.provider)
  projectMihomoProviderTesting.value = next
  try {
    normalizeProjectMihomoListeners()
    normalizeProjectMihomoSubscriptionUrls()
    normalizeProjectMihomoNodeExcludeKeywords()
    const payload: ProjectMihomoSettings = {
      ...buildProjectMihomoPayload(),
      subscription_url: url,
      subscription_urls: [url],
      subscription_keys: [source.provider],
      subscription_names: [source.name || ''],
      subscription_fetch_modes: [normalizeProjectMihomoSubscriptionFetchMode(source.fetchMode)],
      subscription_contents: [source.content || '']
    }
    const result = await adminAPI.proxies.testProjectMihomoNodes(payload)
    const otherNodes = projectMihomoAvailableNodes.value.filter((node) => node.provider !== source.provider)
    const sourceNodes = normalizeProjectMihomoTestNodesForSource(result.nodes || [], source)
    projectMihomoAvailableNodes.value = [...otherNodes, ...sourceNodes]
    const selectedResult = await testProjectMihomoSelectedListenerNodes()
    if (selectedResult.requestFailed) {
      appStore.showWarning(t('admin.proxies.projectMihomo.testLatencyDoneSelectedFailed', { count: (result.nodes || []).length }))
    } else if (selectedResult.selected > 0 && selectedResult.failed > 0) {
      appStore.showWarning(t('admin.proxies.projectMihomo.testLatencyDoneWithSelectedPartial', {
        count: (result.nodes || []).length,
        selected: selectedResult.tested,
        failed: selectedResult.failed
      }))
    } else if (selectedResult.selected > 0) {
      appStore.showSuccess(t('admin.proxies.projectMihomo.testLatencyDoneWithSelected', {
        count: (result.nodes || []).length,
        selected: selectedResult.tested
      }))
    } else {
      appStore.showSuccess(t('admin.proxies.projectMihomo.testLatencyDone', { count: (result.nodes || []).length }))
    }
  } catch (error: any) {
    appStore.showError(projectMihomoErrorMessage(error, t('admin.proxies.projectMihomo.testLatencyFailed')))
  } finally {
    const done = new Set(projectMihomoProviderTesting.value)
    done.delete(source.provider)
    projectMihomoProviderTesting.value = done
  }
}

const saveAndSyncProjectMihomo = async () => {
  const ok = await syncProjectMihomoConfig()
  if (ok) {
    showProjectMihomoModal.value = false
  }
}

// Parse proxy URL: protocol://user:pass@host:port or protocol://host:port
// Host may be a domain, IPv4, or bracketed IPv6 ([2001:db8::1]).
const parseProxyUrl = (
  line: string
): {
  protocol: ProxyProtocol
  host: string
  port: number
  username: string
  password: string
} | null => {
  const trimmed = line.trim()
  if (!trimmed) return null

  // Regex to parse proxy URL (supports http, https, socks5, socks5h).
  // Host alternatives: [bracketed-IPv6] | hostname/IPv4 (colon-free, so the
  // match stops before the final :port).
  const regex =
    /^(https?|socks5h?):\/\/(?:([^:@\[\]]+):([^@\[\]]+)@)?(\[[0-9a-f:.]+\]|[^:\[\]]+):(\d+)$/i
  const match = trimmed.match(regex)

  if (!match) return null

  const [, protocol, username, password, rawHost, port] = match
  const portNum = parseInt(port, 10)

  if (portNum < 1 || portNum > 65535) return null

  // Strip brackets from IPv6 literals; the backend re-brackets via net.JoinHostPort.
  const host = rawHost.replace(/^\[|\]$/g, '').trim()

  return {
    protocol: protocol.toLowerCase() as ProxyProtocol,
    host,
    port: portNum,
    username: username?.trim() || '',
    password: password?.trim() || ''
  }
}

const parseBatchInput = () => {
  const lines = batchInput.value.split('\n').filter((l) => l.trim())
  const seen = new Set<string>()
  const proxies: typeof batchParseResult.proxies = []
  let invalid = 0
  let duplicate = 0

  for (const line of lines) {
    const parsed = parseProxyUrl(line)
    if (!parsed) {
      invalid++
      continue
    }

    // Check for duplicates (same host:port:username:password)
    const key = `${parsed.host}:${parsed.port}:${parsed.username}:${parsed.password}`
    if (seen.has(key)) {
      duplicate++
      continue
    }
    seen.add(key)
    proxies.push(parsed)
  }

  batchParseResult.total = lines.length
  batchParseResult.valid = proxies.length
  batchParseResult.invalid = invalid
  batchParseResult.duplicate = duplicate
  batchParseResult.proxies = proxies
}

const handleBatchCreate = async () => {
  if (batchParseResult.valid === 0) return

  submitting.value = true
  try {
    const result = await adminAPI.proxies.batchCreate(batchParseResult.proxies)
    const created = result.created || 0
    const skipped = result.skipped || 0

    if (created > 0) {
      appStore.showSuccess(t('admin.proxies.batchImportSuccess', { created, skipped }))
    } else {
      appStore.showInfo(t('admin.proxies.batchImportAllSkipped', { skipped }))
    }

    closeCreateModal()
    loadProxies()
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('admin.proxies.failedToImport'))
    console.error('Error batch creating proxies:', error)
  } finally {
    submitting.value = false
  }
}

const handleCreateProxy = async () => {
  if (!createForm.name.trim()) {
    appStore.showError(t('admin.proxies.nameRequired'))
    return
  }
  if (!createForm.host.trim()) {
    appStore.showError(t('admin.proxies.hostRequired'))
    return
  }
  if (createForm.port < 1 || createForm.port > 65535) {
    appStore.showError(t('admin.proxies.portInvalid'))
    return
  }
  submitting.value = true
  try {
    await adminAPI.proxies.create({
      name: createForm.name.trim(),
      protocol: createForm.protocol,
      host: createForm.host.trim(),
      port: createForm.port,
      username: createForm.username.trim() || null,
      password: createForm.password.trim() || null,
      expires_at: createForm.expires_at ? Math.floor(new Date(createForm.expires_at).getTime() / 1000) : null,
      fallback_mode: createForm.fallback_mode,
      backup_proxy_id: createForm.fallback_mode === 'proxy' ? createForm.backup_proxy_id : null,
      expiry_warn_days: createForm.expiry_warn_days,
    })
    appStore.showSuccess(t('admin.proxies.proxyCreated'))
    closeCreateModal()
    loadProxies()
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('admin.proxies.failedToCreate'))
    console.error('Error creating proxy:', error)
  } finally {
    submitting.value = false
  }
}

const handleEdit = (proxy: Proxy) => {
  editingProxy.value = proxy
  editForm.name = proxy.name
  editForm.protocol = proxy.protocol
  editForm.host = proxy.host
  editForm.port = proxy.port
  editForm.username = proxy.username || ''
  editForm.password = proxy.password || ''
  editForm.status = proxy.status === 'expired' ? 'inactive' : proxy.status
  editForm.expires_at = proxy.expires_at ? proxy.expires_at.slice(0, 10) : ''
  editForm.fallback_mode = proxy.fallback_mode || 'none'
  editForm.backup_proxy_id = proxy.backup_proxy_id ?? null
  editForm.expiry_warn_days = proxy.expiry_warn_days ?? 7
  editPasswordVisible.value = false
  editPasswordDirty.value = false
  showEditModal.value = true
}

const closeEditModal = () => {
  showEditModal.value = false
  editingProxy.value = null
  editPasswordVisible.value = false
  editPasswordDirty.value = false
}

const handleUpdateProxy = async () => {
  if (!editingProxy.value) return
  if (!editForm.name.trim()) {
    appStore.showError(t('admin.proxies.nameRequired'))
    return
  }
  if (!editForm.host.trim()) {
    appStore.showError(t('admin.proxies.hostRequired'))
    return
  }
  if (editForm.port < 1 || editForm.port > 65535) {
    appStore.showError(t('admin.proxies.portInvalid'))
    return
  }

  submitting.value = true
  try {
    const updateData: any = {
      name: editForm.name.trim(),
      protocol: editForm.protocol,
      host: editForm.host.trim(),
      port: editForm.port,
      username: editForm.username.trim(),
      status: editForm.status,
      expires_at: editForm.expires_at ? Math.floor(new Date(editForm.expires_at).getTime() / 1000) : null,
      fallback_mode: editForm.fallback_mode,
      backup_proxy_id: editForm.fallback_mode === 'proxy' ? editForm.backup_proxy_id : null,
      expiry_warn_days: editForm.expiry_warn_days,
    }

    // Only include password if user actually modified the field
    if (editPasswordDirty.value) {
      updateData.password = editForm.password.trim()
    }

    await adminAPI.proxies.update(editingProxy.value.id, updateData)
    appStore.showSuccess(t('admin.proxies.proxyUpdated'))
    closeEditModal()
    loadProxies()
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('admin.proxies.failedToUpdate'))
    console.error('Error updating proxy:', error)
  } finally {
    submitting.value = false
  }
}

const applyLatencyResult = (
  proxyId: number,
  result: {
    success: boolean
    latency_ms?: number
    message?: string
    ip_address?: string
    country?: string
    country_code?: string
    region?: string
    city?: string
  }
) => {
  const target = proxies.value.find((proxy) => proxy.id === proxyId)
  if (!target) return
  if (result.success) {
    target.latency_status = 'success'
    target.latency_ms = result.latency_ms
    target.ip_address = result.ip_address
    target.country = result.country
    target.country_code = result.country_code
    target.region = result.region
    target.city = result.city
  } else {
    target.latency_status = 'failed'
    target.latency_ms = undefined
    target.ip_address = undefined
    target.country = undefined
    target.country_code = undefined
    target.region = undefined
    target.city = undefined
  }
  target.latency_message = result.message
  target.latency_checked_at = new Date().toISOString()
}

// Mirrors the backend quality snapshot: it overwrites latency/IP/location whether or not
// base connectivity passed, so the row stays consistent without a reload.
const applyQualityLatencyResult = (proxyId: number, result: ProxyQualityCheckResult) => {
  const baseStep = result.items.find((item) => item.target === 'base_connectivity')
  applyLatencyResult(proxyId, {
    success: baseStep?.status === 'pass',
    latency_ms: result.base_latency_ms || undefined,
    message: result.summary,
    ip_address: result.exit_ip,
    country: result.country,
    country_code: result.country_code,
    region: result.region,
    city: result.city
  })
}

const summarizeQualityStatus = (result: ProxyQualityCheckResult): Proxy['quality_status'] => {
  if (result.challenge_count > 0) return 'challenge'
  if (result.failed_count > 0) return 'failed'
  if (result.warn_count > 0) return 'warn'
  return 'healthy'
}

const applyQualityResult = (proxyId: number, result: ProxyQualityCheckResult) => {
  const target = proxies.value.find((proxy) => proxy.id === proxyId)
  if (!target) return
  target.quality_status = summarizeQualityStatus(result)
  target.quality_score = result.score
  target.quality_grade = result.grade
  target.quality_summary = result.summary
  target.quality_checked = result.checked_at
}

const formatLocation = (proxy: Proxy) => {
  const parts = [proxy.country, proxy.city].filter(Boolean) as string[]
  return parts.join(' · ')
}

const flagUrl = (code: string) =>
  `https://unpkg.com/flag-icons/flags/4x3/${code.toLowerCase()}.svg`

const startTestingProxy = (proxyId: number) => {
  testingProxyIds.value = new Set([...testingProxyIds.value, proxyId])
}

const stopTestingProxy = (proxyId: number) => {
  const next = new Set(testingProxyIds.value)
  next.delete(proxyId)
  testingProxyIds.value = next
}

const startQualityCheckingProxy = (proxyId: number) => {
  qualityCheckingProxyIds.value = new Set([...qualityCheckingProxyIds.value, proxyId])
}

const stopQualityCheckingProxy = (proxyId: number) => {
  const next = new Set(qualityCheckingProxyIds.value)
  next.delete(proxyId)
  qualityCheckingProxyIds.value = next
}

const runProxyTest = async (proxyId: number, notify: boolean) => {
  startTestingProxy(proxyId)
  try {
    const result = await adminAPI.proxies.testProxy(proxyId)
    applyLatencyResult(proxyId, result)
    if (notify) {
      if (result.success) {
        const message = result.latency_ms
          ? t('admin.proxies.proxyWorkingWithLatency', { latency: result.latency_ms })
          : t('admin.proxies.proxyWorking')
        appStore.showSuccess(message)
      } else {
        appStore.showError(result.message || t('admin.proxies.proxyTestFailed'))
      }
    }
    return result
  } catch (error: any) {
    const message = error.response?.data?.detail || t('admin.proxies.failedToTest')
    applyLatencyResult(proxyId, { success: false, message })
    if (notify) {
      appStore.showError(message)
    }
    console.error('Error testing proxy:', error)
    return null
  } finally {
    stopTestingProxy(proxyId)
  }
}

const handleTestConnection = async (proxy: Proxy) => {
  await runProxyTest(proxy.id, true)
}

const handleQualityCheck = async (proxy: Proxy) => {
  startQualityCheckingProxy(proxy.id)
  try {
    const result = await adminAPI.proxies.checkProxyQuality(proxy.id)
    qualityReportProxy.value = proxy
    qualityReport.value = result
    showQualityReportDialog.value = true

    applyQualityLatencyResult(proxy.id, result)
    applyQualityResult(proxy.id, result)

    appStore.showSuccess(
      t('admin.proxies.qualityCheckDone', { score: result.score, grade: result.grade })
    )
  } catch (error: any) {
    const message = error.response?.data?.detail || t('admin.proxies.qualityCheckFailed')
    appStore.showError(message)
    console.error('Error checking proxy quality:', error)
  } finally {
    stopQualityCheckingProxy(proxy.id)
  }
}

const runBatchProxyQualityChecks = async (ids: number[]) => {
  if (ids.length === 0) return { total: 0, healthy: 0, warn: 0, challenge: 0, failed: 0 }

  const concurrency = 3
  let index = 0
  let healthy = 0
  let warn = 0
  let challenge = 0
  let failed = 0

  const worker = async () => {
    while (index < ids.length) {
      const current = ids[index]
      index++
      startQualityCheckingProxy(current)
      try {
        const result = await adminAPI.proxies.checkProxyQuality(current)
        applyQualityLatencyResult(current, result)
        applyQualityResult(current, result)
        if (result.challenge_count > 0) {
          challenge++
        } else if (result.failed_count > 0) {
          failed++
        } else if (result.warn_count > 0) {
          warn++
        } else {
          healthy++
        }
      } catch {
        failed++
      } finally {
        stopQualityCheckingProxy(current)
      }
    }
  }

  const workers = Array.from({ length: Math.min(concurrency, ids.length) }, () => worker())
  await Promise.all(workers)
  return {
    total: ids.length,
    healthy,
    warn,
    challenge,
    failed
  }
}

const closeQualityReportDialog = () => {
  showQualityReportDialog.value = false
  qualityReportProxy.value = null
  qualityReport.value = null
}

const qualityStatusClass = (status: string) => {
  if (status === 'pass') return 'badge-success'
  if (status === 'warn') return 'badge-warning'
  if (status === 'challenge') return 'badge-danger'
  return 'badge-danger'
}

const qualityStatusLabel = (status: string) => {
  if (status === 'pass') return t('admin.proxies.qualityStatusPass')
  if (status === 'warn') return t('admin.proxies.qualityStatusWarn')
  if (status === 'challenge') return t('admin.proxies.qualityStatusChallenge')
  return t('admin.proxies.qualityStatusFail')
}

// 有效期「选天数」⇄ 日历联动:天数自 base 起算(创建=今天;编辑=代理创建日),本地日历日 round-trip 稳定;canonical 仍是 expires_at 日期串
const EXPIRY_PRESETS = [7, 30, 90, 180]
const toLocalDateStr = (dt: Date): string => {
  const y = dt.getFullYear()
  const m = String(dt.getMonth() + 1).padStart(2, '0')
  const d = String(dt.getDate()).padStart(2, '0')
  return `${y}-${m}-${d}`
}
// base 为空 → 今天本地 00:00;否则该日期本地 00:00
const baseDateOrToday = (baseDateStr: string): Date => {
  const base = baseDateStr ? new Date(`${baseDateStr}T00:00:00`) : new Date()
  base.setHours(0, 0, 0, 0)
  return base
}
// base + N 天 → 本地 YYYY-MM-DD;N≤0/空 → '' 表示永不过期
const addDaysToBase = (baseDateStr: string, n: number | null): string => {
  const days = Number(n)
  if (!days || days <= 0) return ''
  const dt = baseDateOrToday(baseDateStr)
  dt.setDate(dt.getDate() + days)
  return toLocalDateStr(dt)
}
// target 相对 base 的整天数(本地日历差,避免时区/时刻抖动)
const daysFromBase = (baseDateStr: string, targetDateStr: string): number | null => {
  if (!targetDateStr) return null
  const target = new Date(`${targetDateStr}T00:00:00`)
  return Math.round((target.getTime() - baseDateOrToday(baseDateStr).getTime()) / 86400000)
}
// 编辑时有效期自「代理创建日」起算;创建时无 created_at → base='' 用今天
const editBaseDate = computed(() =>
  editingProxy.value?.created_at ? editingProxy.value.created_at.slice(0, 10) : '',
)
const createExpiresDays = computed<number | null>({
  get: () => daysFromBase('', createForm.expires_at),
  set: (v) => {
    createForm.expires_at = addDaysToBase('', v)
  },
})
const editExpiresDays = computed<number | null>({
  get: () => daysFromBase(editBaseDate.value, editForm.expires_at),
  set: (v) => {
    editForm.expires_at = addDaysToBase(editBaseDate.value, v)
  },
})

const expiryLabel = (row: Proxy): string => {
  const { key, params } = proxyExpiryLabelKey(row.expires_at, row.status)
  return params ? t(key, params) : t(key)
}

const expiryBadgeClass = (row: Proxy): string =>
  proxyExpiryBadgeClass(row.expires_at, row.status)

const qualityOverallClass = (status?: string) => {
  if (status === 'healthy') return 'badge-success'
  if (status === 'warn') return 'badge-warning'
  if (status === 'challenge') return 'badge-danger'
  return 'badge-danger'
}

const qualityOverallLabel = (status?: string) => {
  if (status === 'healthy') return t('admin.proxies.qualityStatusHealthy')
  if (status === 'warn') return t('admin.proxies.qualityStatusWarn')
  if (status === 'challenge') return t('admin.proxies.qualityStatusChallenge')
  return t('admin.proxies.qualityStatusFail')
}

const qualityTargetLabel = (target: string) => {
  switch (target) {
    case 'base_connectivity':
      return t('admin.proxies.qualityTargetBase')
    case 'openai':
      return 'OpenAI'
    case 'anthropic':
      return 'Anthropic'
    case 'gemini':
      return 'Gemini'
    case 'grok':
      return 'Grok'
    case 'kimi':
      return 'Kimi'
    case 'zhipu':
      return 'Zhipu GLM'
    case 'deepseek':
      return 'DeepSeek'
    case 'minimax':
      return 'MiniMax'
    default:
      return target
  }
}

const fetchAllProxiesForBatch = async (): Promise<Proxy[]> => {
  const pageSize = 200
  const result: Proxy[] = []
  let page = 1
  let totalPages = 1

  while (page <= totalPages) {
    const response = await adminAPI.proxies.list(
      page,
      pageSize,
      {
        protocol: filters.protocol || undefined,
        status: filters.status as any,
        search: searchQuery.value.trim() || undefined,
        sort_by: sortState.sort_by,
        sort_order: sortState.sort_order
      }
    )
    result.push(...response.items)
    totalPages = response.pages || 1
    page++
  }

  return result
}

const runBatchProxyTests = async (ids: number[]) => {
  if (ids.length === 0) return
  const concurrency = 5
  let index = 0

  const worker = async () => {
    while (index < ids.length) {
      const current = ids[index]
      index++
      await runProxyTest(current, false)
    }
  }

  const workers = Array.from({ length: Math.min(concurrency, ids.length) }, () => worker())
  await Promise.all(workers)
}

const handleBatchTest = async () => {
  if (batchTesting.value) return

  batchTesting.value = true
  try {
    let ids: number[] = []
    if (selectedCount.value > 0) {
      ids = Array.from(selectedProxyIds.value)
    } else {
      const allProxies = await fetchAllProxiesForBatch()
      ids = allProxies.map((proxy) => proxy.id)
    }

    if (ids.length === 0) {
      appStore.showInfo(t('admin.proxies.batchTestEmpty'))
      return
    }

    await runBatchProxyTests(ids)
    appStore.showSuccess(t('admin.proxies.batchTestDone', { count: ids.length }))
    loadProxies()
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('admin.proxies.batchTestFailed'))
    console.error('Error batch testing proxies:', error)
  } finally {
    batchTesting.value = false
  }
}

const handleBatchQualityCheck = async () => {
  if (batchQualityChecking.value) return

  batchQualityChecking.value = true
  try {
    let ids: number[] = []
    if (selectedCount.value > 0) {
      ids = Array.from(selectedProxyIds.value)
    } else {
      const allProxies = await fetchAllProxiesForBatch()
      ids = allProxies.map((proxy) => proxy.id)
    }

    if (ids.length === 0) {
      appStore.showInfo(t('admin.proxies.batchQualityEmpty'))
      return
    }

    const summary = await runBatchProxyQualityChecks(ids)
    appStore.showSuccess(
      t('admin.proxies.batchQualityDone', {
        count: summary.total,
        healthy: summary.healthy,
        warn: summary.warn,
        challenge: summary.challenge,
        failed: summary.failed
      })
    )
    loadProxies()
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('admin.proxies.batchQualityFailed'))
    console.error('Error batch checking quality:', error)
  } finally {
    batchQualityChecking.value = false
  }
}

const formatExportTimestamp = () => {
  const now = new Date()
  const pad2 = (value: number) => String(value).padStart(2, '0')
  return `${now.getFullYear()}${pad2(now.getMonth() + 1)}${pad2(now.getDate())}${pad2(now.getHours())}${pad2(now.getMinutes())}${pad2(now.getSeconds())}`
}

const handleExportData = async () => {
  if (exportingData.value) return
  exportingData.value = true
  try {
    const dataPayload = await adminAPI.proxies.exportData(
      selectedCount.value > 0
        ? { ids: Array.from(selectedProxyIds.value) }
        : {
            filters: buildProxyQueryFilters()
          }
    )
    const timestamp = formatExportTimestamp()
    const filename = `sub2api-proxy-${timestamp}.json`
    const blob = new Blob([JSON.stringify(dataPayload, null, 2)], { type: 'application/json' })
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = filename
    link.click()
    URL.revokeObjectURL(url)
    appStore.showSuccess(t('admin.proxies.dataExported'))
  } catch (error: any) {
    appStore.showError(error?.message || t('admin.proxies.dataExportFailed'))
  } finally {
    exportingData.value = false
    showExportDataDialog.value = false
  }
}

const handleDelete = (proxy: Proxy) => {
  if ((proxy.account_count || 0) > 0) {
    appStore.showError(t('admin.proxies.deleteBlockedInUse'))
    return
  }
  deletingProxy.value = proxy
  showDeleteDialog.value = true
}

const openBatchDelete = () => {
  if (selectedCount.value === 0) {
    return
  }
  showBatchDeleteDialog.value = true
}

const confirmDelete = async () => {
  if (!deletingProxy.value) return

  try {
    await adminAPI.proxies.delete(deletingProxy.value.id)
    appStore.showSuccess(t('admin.proxies.proxyDeleted'))
    showDeleteDialog.value = false
    removeSelectedProxies([deletingProxy.value.id])
    deletingProxy.value = null
    loadProxies()
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('admin.proxies.failedToDelete'))
    console.error('Error deleting proxy:', error)
  }
}

const confirmBatchDelete = async () => {
  const ids = Array.from(selectedProxyIds.value)
  if (ids.length === 0) {
    showBatchDeleteDialog.value = false
    return
  }

  try {
    const result = await adminAPI.proxies.batchDelete(ids)
    const deleted = result.deleted_ids?.length || 0
    const skipped = result.skipped?.length || 0

    if (deleted > 0) {
      appStore.showSuccess(t('admin.proxies.batchDeleteDone', { deleted, skipped }))
    } else if (skipped > 0) {
      appStore.showInfo(t('admin.proxies.batchDeleteSkipped', { skipped }))
    }

    clearSelectedProxies()
    showBatchDeleteDialog.value = false
    loadProxies()
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('admin.proxies.batchDeleteFailed'))
    console.error('Error batch deleting proxies:', error)
  }
}

const openAccountsModal = async (proxy: Proxy) => {
  accountsProxy.value = proxy
  proxyAccounts.value = []
  accountsLoading.value = true
  showAccountsModal.value = true

  try {
    proxyAccounts.value = await adminAPI.proxies.getProxyAccounts(proxy.id)
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('admin.proxies.accountsFailed'))
    console.error('Error loading proxy accounts:', error)
  } finally {
    accountsLoading.value = false
  }
}

const closeAccountsModal = () => {
  showAccountsModal.value = false
  accountsProxy.value = null
  proxyAccounts.value = []
}

// ── Proxy URL copy ──
function buildAuthPart(row: any): string {
  const user = row.username ? encodeURIComponent(row.username) : ''
  const pass = row.password ? encodeURIComponent(row.password) : ''
  if (user && pass) return `${user}:${pass}@`
  if (user) return `${user}@`
  if (pass) return `:${pass}@`
  return ''
}

function buildProxyUrl(row: any): string {
  return `${row.protocol}://${buildAuthPart(row)}${row.host}:${row.port}`
}

function getCopyFormats(row: any) {
  const hasAuth = row.username || row.password
  const fullUrl = buildProxyUrl(row)
  const formats = [
    { label: fullUrl, value: fullUrl },
  ]
  if (hasAuth) {
    const withoutProtocol = fullUrl.replace(/^[^:]+:\/\//, '')
    formats.push({ label: withoutProtocol, value: withoutProtocol })
  }
  formats.push({ label: `${row.host}:${row.port}`, value: `${row.host}:${row.port}` })
  return formats
}

function copyProxyUrl(row: any) {
  copyToClipboard(buildProxyUrl(row), t('admin.proxies.urlCopied'))
  copyMenuProxyId.value = null
}

async function toggleCopyMenu(id: number, event: Event) {
  if (copyMenuProxyId.value === id) return closeCopyMenu()
  if (!(event.currentTarget instanceof HTMLElement)) return
  copyMenuTrigger = event.currentTarget
  copyMenuProxyId.value = id
  positionCopyMenu()
  await nextTick()
  if (copyMenuProxyId.value === id) copyMenuElement?.querySelector<HTMLButtonElement>('button')?.focus()
}

function copyFormat(value: string) {
  copyToClipboard(value, t('admin.proxies.urlCopied'))
  closeCopyMenu()
  copyMenuTrigger?.focus()
}

function closeCopyMenu() {
  copyMenuProxyId.value = null
}

onMounted(() => {
  loadProxies()
  loadProjectMihomo()
  loadBackupProxyOptions()
  document.addEventListener('pointerdown', outsideCopyMenu)
  document.addEventListener('focusin', outsideCopyMenu)
  document.addEventListener('keydown', copyMenuKeydown)
  window.addEventListener('resize', positionCopyMenu)
  window.addEventListener('scroll', positionCopyMenu, true)
})

onUnmounted(() => {
  clearTimeout(searchTimeout)
  abortController?.abort()
  document.removeEventListener('pointerdown', outsideCopyMenu)
  document.removeEventListener('focusin', outsideCopyMenu)
  document.removeEventListener('keydown', copyMenuKeydown)
  window.removeEventListener('resize', positionCopyMenu)
  window.removeEventListener('scroll', positionCopyMenu, true)
})
</script>

<style scoped>
.proxy-filter-grid.filter-grid {
  display: grid;
  grid-template-columns: minmax(0, 2fr) repeat(2, minmax(0, 1fr));
  max-width: 60rem;
}

.proxy-filter-grid.filter-grid > * {
  width: auto;
}

.proxy-list-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
}

@media (max-width: 639px) {
  .proxy-filter-grid.filter-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .proxy-filter-grid.filter-grid > :first-child {
    grid-column: 1 / -1;
  }
}

.project-mihomo-panel {
  @apply min-w-0;
}

.project-mihomo-panel-header {
  @apply flex flex-wrap items-start justify-between gap-3;
}

.project-mihomo-section-title {
  @apply flex flex-wrap items-center gap-2 text-base font-semibold text-gray-950 dark:text-white;
}

.project-mihomo-section-hint {
  @apply mt-1 max-w-3xl text-xs leading-5 text-ink-muted dark:text-ink-muted;
}

.project-mihomo-count-pill {
  @apply inline-flex h-6 min-w-6 items-center justify-center rounded-full bg-surface-muted px-2 text-xs font-semibold text-ink;
  @apply dark:bg-surface-muted dark:text-ink-strong;
}

.project-mihomo-add-source {
  @apply mt-4 grid items-end gap-3 border-b border-line pb-4;
  grid-template-columns: repeat(auto-fit, minmax(min(100%, 180px), 1fr));
}

.project-mihomo-field {
  @apply min-w-0 space-y-1.5;
}

.project-mihomo-field > span {
  @apply block text-xs font-medium text-ink-muted;
}

.project-mihomo-add-actions {
  @apply flex flex-wrap items-end justify-end gap-2;
  grid-column: 1 / -1;
}



.project-mihomo-source-grid {
  @apply mt-4 grid gap-3;
  grid-template-columns: repeat(auto-fit, minmax(min(100%, 280px), 1fr));
}

.project-mihomo-source-card {
  @apply grid min-w-0 grid-cols-[minmax(0,1fr)_auto] gap-1;
}

.project-mihomo-source-main {
  @apply min-w-0 w-full flex-col items-start text-left;
}

.project-mihomo-source-actions {
  @apply flex items-start gap-1;
}



.project-mihomo-mode-pill {
  @apply rounded-full bg-primary-50 px-2 py-0.5 text-xs font-medium text-primary-700;
  @apply dark:bg-primary-950/40 dark:text-primary-300;
}

.project-mihomo-node-pill {
  @apply inline-flex h-5 min-w-5 items-center justify-center rounded-full bg-surface-muted px-1.5 text-[11px] font-semibold text-ink;
  @apply dark:bg-surface-muted dark:text-ink-strong;
}

.project-mihomo-source-editor {
  @apply mt-4 grid items-end gap-3 border-t border-line pt-4;
  grid-template-columns: minmax(0, 0.75fr) minmax(0, 1fr) auto;
}


.project-mihomo-editor-url,
.project-mihomo-editor-hint,
.project-mihomo-provider-key,
.project-mihomo-static-yaml {
  grid-column: 1 / -1;
}

.project-mihomo-editor-hint {
  @apply text-xs leading-5 text-ink-muted;
}

.project-mihomo-provider-key {
  @apply break-all font-mono text-xs text-ink-muted;
}

.project-mihomo-listener-panel {
  @apply border-t border-line pt-5 lg:border-l lg:border-t-0 lg:pl-5 lg:pt-0;
}

.project-mihomo-listener-list {
  @apply space-y-2;
}

.project-mihomo-listener-card {
  @apply border-b border-line py-3 last:border-b-0;
}

.project-mihomo-listener-card-head {
  @apply flex items-start justify-between gap-2;
}

.project-mihomo-listener-title {
  @apply truncate text-[13px] font-semibold leading-5 text-gray-950 dark:text-white;
}

.project-mihomo-listener-name {
  @apply mt-0.5 truncate font-mono text-[11px] leading-4 text-ink-muted dark:text-ink-muted;
}

.project-mihomo-listener-picker {
  @apply flex min-w-0 items-stretch gap-2;
}

.project-mihomo-listener-select {
  @apply min-w-0 flex-1;
}

.project-mihomo-listener-select :deep(.relative) {
  @apply h-full;
}

.project-mihomo-listener-select :deep(.select-trigger) {
  @apply h-full min-h-[50px] px-3 py-2;
}

.project-mihomo-listener-select :deep(.select-value) {
  @apply pr-2;
}




@media (max-width: 768px) {

  .project-mihomo-add-source,
  .project-mihomo-source-editor {
    grid-template-columns: 1fr;
  }

  .project-mihomo-add-actions {
    @apply w-full;
  }

  .project-mihomo-add-actions > * {
    @apply flex-1 justify-center;
  }
}
</style>
