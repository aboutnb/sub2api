<template>
  <BaseDialog
    :show="show"
    :title="t('admin.scheduledTests.title')"
    width="wide"
    @close="emit('close')"
  >
    <div class="scheduled-tests-workspace min-w-0 space-y-4">
      <!-- Add Plan Button -->
      <div class="flex justify-end">
        <button
          @click="showAddForm = !showAddForm"
          class="btn btn-primary flex items-center gap-1.5 text-sm"
          :aria-expanded="showAddForm"
          aria-controls="scheduled-test-add-form"
        >
          <Icon name="plus" size="sm" :stroke-width="2" />
          {{ t('admin.scheduledTests.addPlan') }}
        </button>
      </div>

      <!-- Add Plan Form -->
      <div
        v-if="showAddForm"
        id="scheduled-test-add-form"
        class="border-y border-line py-4"
      >
        <div class="mb-3 text-sm font-medium text-ink dark:text-ink-muted">
          {{ t('admin.scheduledTests.addPlan') }}
        </div>
        <label class="mb-3 flex items-center gap-2 text-sm">
          <input type="checkbox" :disabled="plans.some(plan => !!plan.pelican_config?.quality)" :checked="newQuality !== null" @change="newQuality = ($event.target as HTMLInputElement).checked ? qualityDefaults() : null" />
          {{ t('admin.scheduledTests.qualityProbe') }}
        </label>
        <p v-if="plans.some(plan => !!plan.pelican_config?.quality)" class="mb-3 text-xs text-ink-muted">{{ t('admin.scheduledTests.qualityAlreadyExists') }}</p>
        <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <div>
            <label class="mb-1 block text-xs font-medium text-ink dark:text-ink-muted">
              {{ t('admin.scheduledTests.model') }}
            </label>
            <Select
              v-if="modelOptions.length"
              v-model="newPlan.model_id"
              :options="modelOptions"
              :placeholder="t('admin.scheduledTests.model')"
              :searchable="modelOptions.length > 5"
            />
            <input v-else v-model="newPlan.model_id" :aria-label="t('admin.scheduledTests.model')" maxlength="100" class="input w-full" />
          </div>
          <div>
            <label class="mb-1 flex items-center gap-1 text-xs font-medium text-ink dark:text-ink-muted">
              {{ t('admin.scheduledTests.cronExpression') }}
              <HelpTooltip>
                <template #trigger>
                  <span class="inline-flex h-4 w-4 cursor-help items-center justify-center rounded-full border border-line-strong/70 text-[10px] font-semibold text-ink-muted transition-colors hover:border-primary-500 hover:text-primary-600 dark:border-line-strong dark:text-ink-muted dark:hover:border-primary-400 dark:hover:text-primary-400">
                    ?
                  </span>
                </template>
                <div class="space-y-1.5">
                  <p class="font-medium">{{ t('admin.scheduledTests.cronTooltipTitle') }}</p>
                  <p>{{ t('admin.scheduledTests.cronTooltipMeaning') }}</p>
                  <p>{{ t('admin.scheduledTests.cronTooltipExampleEvery30Min') }}</p>
                  <p>{{ t('admin.scheduledTests.cronTooltipExampleHourly') }}</p>
                  <p>{{ t('admin.scheduledTests.cronTooltipExampleDaily') }}</p>
                  <p>{{ t('admin.scheduledTests.cronTooltipExampleWeekly') }}</p>
                  <p>{{ t('admin.scheduledTests.cronTooltipRange') }}</p>
                </div>
              </HelpTooltip>
            </label>
            <Input
              v-model="newPlan.cron_expression"
              :placeholder="'*/30 * * * *'"
              :hint="t('admin.scheduledTests.cronHelp')"
            />
          </div>
          <div>
            <label class="mb-1 flex items-center gap-1 text-xs font-medium text-ink dark:text-ink-muted">
              {{ t('admin.scheduledTests.maxResults') }}
              <HelpTooltip>
                <template #trigger>
                  <span class="inline-flex h-4 w-4 cursor-help items-center justify-center rounded-full border border-line-strong/70 text-[10px] font-semibold text-ink-muted transition-colors hover:border-primary-500 hover:text-primary-600 dark:border-line-strong dark:text-ink-muted dark:hover:border-primary-400 dark:hover:text-primary-400">
                    ?
                  </span>
                </template>
                <div class="space-y-1.5">
                  <p class="font-medium">{{ t('admin.scheduledTests.maxResultsTooltipTitle') }}</p>
                  <p>{{ t('admin.scheduledTests.maxResultsTooltipMeaning') }}</p>
                  <p>{{ t('admin.scheduledTests.maxResultsTooltipBody') }}</p>
                  <p>{{ t('admin.scheduledTests.maxResultsTooltipExample') }}</p>
                  <p>{{ t('admin.scheduledTests.maxResultsTooltipRange') }}</p>
                </div>
              </HelpTooltip>
            </label>
            <Input
              v-model="newPlan.max_results"
              type="number"
              placeholder="100"
            />
          </div>
          <label class="text-xs font-medium">{{ t('admin.scheduledTests.latencyBudget') }}
            <input v-model.number="newPlan.latency_budget_ms" class="input mt-1" type="number" min="0" max="300000" />
          </label>
          <div class="flex items-end">
            <label class="flex items-center gap-2 text-sm text-ink dark:text-ink-muted">
              <Toggle
                v-model="newPlan.enabled"
                :aria-label="t('admin.scheduledTests.enabled')"
              />
              {{ t('admin.scheduledTests.enabled') }}
            </label>
          </div>
          <div class="flex items-end">
            <div>
              <label class="flex items-center gap-2 text-sm text-ink dark:text-ink-muted">
                <Toggle
                  v-model="newPlan.auto_recover"
                :disabled="newQuality !== null"
                  :aria-label="t('admin.scheduledTests.autoRecover')"
                />
                {{ t('admin.scheduledTests.autoRecover') }}
              </label>
              <p class="mt-0.5 text-xs text-ink-muted dark:text-ink-muted">
                {{ t('admin.scheduledTests.autoRecoverHelp') }}
              </p>
            </div>
          </div>
        </div>
        <QualityProbeFields v-if="newQuality" v-model="newQuality" />
        <div class="mt-3 flex justify-end gap-2">
          <button
            @click="showAddForm = false; resetNewPlan()"
            class="btn btn-secondary"
          >
            {{ t('common.cancel') }}
          </button>
          <button
            @click="handleCreate"
            :disabled="!newPlan.model_id || !newPlan.cron_expression || creating"
            class="btn btn-primary gap-1.5"
          >
            <Icon v-if="creating" name="refresh" size="sm" class="animate-spin" :stroke-width="2" />
            {{ t('common.save') }}
          </button>
        </div>
      </div>

      <!-- Loading State -->
      <div v-if="loading" class="flex items-center justify-center py-8">
        <Icon name="refresh" size="md" class="animate-spin text-ink-muted" :stroke-width="2" />
        <span class="ml-2 text-sm text-ink-muted">{{ t('common.loading') }}...</span>
      </div>

      <!-- Empty State -->
      <div
        v-else-if="plans.length === 0"
        class="py-10 text-center"
      >
        <Icon name="calendar" size="lg" class="mx-auto mb-2 text-ink-muted" :stroke-width="1.5" />
        <p class="text-sm text-ink-muted dark:text-ink-muted">
          {{ t('admin.scheduledTests.noPlans') }}
        </p>
      </div>

      <!-- Plans List -->
      <div v-else class="divide-y divide-line border-y border-line">
        <div
          v-for="plan in plans"
          :key="plan.id"
          class="min-w-0"
        >
          <!-- Plan Header -->
          <div
            class="flex flex-wrap items-center justify-between gap-3 py-3"
          >
            <div class="flex min-w-0 flex-1 basis-64 flex-wrap items-center gap-3">
              <!-- Model -->
              <button type="button" class="btn btn-ghost min-w-0 flex-1 basis-40 flex-col items-start text-left" :aria-expanded="expandedPlanId === plan.id" :aria-controls="`scheduled-results-${plan.id}`" @click="toggleExpand(plan.id)">
                <div class="flex items-start gap-2 text-sm font-medium text-ink-strong dark:text-gray-100">
                  <span class="min-w-0 break-all">{{ plan.model_id }}</span>
                  <Icon name="chevronDown" size="sm" :class="['mt-0.5 shrink-0 text-ink-muted transition-transform', expandedPlanId === plan.id ? 'rotate-180' : '']" />
                </div>
                <div class="mt-0.5 font-mono text-xs text-ink-muted dark:text-ink-muted">
                  {{ plan.cron_expression }}
                </div>
              </button>

              <!-- Enabled Toggle -->
              <div class="flex items-center gap-1.5" @click.stop>
                <Toggle
                  :model-value="plan.enabled"
                  :aria-label="`${plan.model_id} ${t('admin.scheduledTests.enabled')}`"
                  @update:model-value="(val: boolean) => handleToggleEnabled(plan, val)"
                />
                <span class="text-xs text-ink-muted dark:text-ink-muted">
                  {{ plan.enabled ? t('admin.scheduledTests.enabled') : '' }}
                </span>
              </div>

              <!-- Auto Recover Badge -->
              <span
                v-if="plan.auto_recover"
                class="inline-flex items-center rounded-full bg-emerald-100 px-2 py-0.5 text-xs font-medium text-emerald-700 dark:bg-emerald-500/20 dark:text-emerald-400"
              >
                {{ t('admin.scheduledTests.autoRecover') }}
              </span>
            </div>

            <div class="flex flex-wrap items-center gap-3">
              <!-- Last Run -->
              <div v-if="plan.last_run_at" class="hidden text-right text-xs text-ink-muted dark:text-ink-muted sm:block">
                <div>{{ t('admin.scheduledTests.lastRun') }}</div>
                <div>{{ formatDateTime(plan.last_run_at) }}</div>
              </div>

              <!-- Next Run -->
              <div v-if="plan.next_run_at" class="hidden text-right text-xs text-ink-muted dark:text-ink-muted sm:block">
                <div>{{ t('admin.scheduledTests.nextRun') }}</div>
                <div>{{ formatDateTime(plan.next_run_at) }}</div>
              </div>

              <!-- Actions -->
              <div class="flex items-center gap-1" @click.stop>
                <button
                  @click="startEdit(plan)"
                  class="btn btn-ghost btn-icon"
                  :title="t('admin.scheduledTests.editPlan')"
                  :aria-label="t('admin.scheduledTests.editPlan')"
                >
                  <Icon name="edit" size="sm" :stroke-width="2" />
                </button>
                <button
                  @click="confirmDeletePlan(plan)"
                  class="btn btn-ghost btn-icon text-danger"
                  :title="t('admin.scheduledTests.deletePlan')"
                  :aria-label="t('admin.scheduledTests.deletePlan')"
                >
                  <Icon name="trash" size="sm" :stroke-width="2" />
                </button>
              </div>

            </div>
          </div>

          <!-- Edit Form -->
          <div
            v-if="editingPlanId === plan.id"
            class="border-t border-line py-4"
            @click.stop
          >
            <div class="mb-2 text-xs font-medium text-ink dark:text-ink-muted">
              {{ t('admin.scheduledTests.editPlan') }}
            </div>
            <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
              <div>
                <label class="mb-1 block text-xs font-medium text-ink dark:text-ink-muted">
                  {{ t('admin.scheduledTests.model') }}
                </label>
                <Select
                  v-if="modelOptions.length"
                  v-model="editForm.model_id"
                  :options="modelOptions"
                  :placeholder="t('admin.scheduledTests.model')"
                  :searchable="modelOptions.length > 5"
                />
                <input v-else v-model="editForm.model_id" :aria-label="t('admin.scheduledTests.model')" maxlength="100" class="input w-full" />
              </div>
              <div>
                <label class="mb-1 flex items-center gap-1 text-xs font-medium text-ink dark:text-ink-muted">
                  {{ t('admin.scheduledTests.cronExpression') }}
                  <HelpTooltip>
                    <template #trigger>
                      <span class="inline-flex h-4 w-4 cursor-help items-center justify-center rounded-full border border-line-strong/70 text-[10px] font-semibold text-ink-muted transition-colors hover:border-primary-500 hover:text-primary-600 dark:border-line-strong dark:text-ink-muted dark:hover:border-primary-400 dark:hover:text-primary-400">
                        ?
                      </span>
                    </template>
                    <div class="space-y-1.5">
                      <p class="font-medium">{{ t('admin.scheduledTests.cronTooltipTitle') }}</p>
                      <p>{{ t('admin.scheduledTests.cronTooltipMeaning') }}</p>
                      <p>{{ t('admin.scheduledTests.cronTooltipExampleEvery30Min') }}</p>
                      <p>{{ t('admin.scheduledTests.cronTooltipExampleHourly') }}</p>
                      <p>{{ t('admin.scheduledTests.cronTooltipExampleDaily') }}</p>
                      <p>{{ t('admin.scheduledTests.cronTooltipExampleWeekly') }}</p>
                      <p>{{ t('admin.scheduledTests.cronTooltipRange') }}</p>
                    </div>
                  </HelpTooltip>
                </label>
                <Input
                  v-model="editForm.cron_expression"
                  :placeholder="'*/30 * * * *'"
                  :hint="t('admin.scheduledTests.cronHelp')"
                />
              </div>
              <div>
                <label class="mb-1 flex items-center gap-1 text-xs font-medium text-ink dark:text-ink-muted">
                  {{ t('admin.scheduledTests.maxResults') }}
                  <HelpTooltip>
                    <template #trigger>
                      <span class="inline-flex h-4 w-4 cursor-help items-center justify-center rounded-full border border-line-strong/70 text-[10px] font-semibold text-ink-muted transition-colors hover:border-primary-500 hover:text-primary-600 dark:border-line-strong dark:text-ink-muted dark:hover:border-primary-400 dark:hover:text-primary-400">
                        ?
                      </span>
                    </template>
                    <div class="space-y-1.5">
                      <p class="font-medium">{{ t('admin.scheduledTests.maxResultsTooltipTitle') }}</p>
                      <p>{{ t('admin.scheduledTests.maxResultsTooltipMeaning') }}</p>
                      <p>{{ t('admin.scheduledTests.maxResultsTooltipBody') }}</p>
                      <p>{{ t('admin.scheduledTests.maxResultsTooltipExample') }}</p>
                      <p>{{ t('admin.scheduledTests.maxResultsTooltipRange') }}</p>
                    </div>
                  </HelpTooltip>
                </label>
                <Input
                  v-model="editForm.max_results"
                  type="number"
                  placeholder="100"
                />
              </div>
              <label class="text-xs font-medium">{{ t('admin.scheduledTests.latencyBudget') }}
                <input v-model.number="editForm.latency_budget_ms" class="input mt-1" type="number" min="0" max="300000" />
              </label>
              <div class="flex items-end">
                <label class="flex items-center gap-2 text-sm text-ink dark:text-ink-muted">
                  <Toggle
                    v-model="editForm.enabled"
                    :aria-label="t('admin.scheduledTests.enabled')"
                  />
                  {{ t('admin.scheduledTests.enabled') }}
                </label>
              </div>
              <div class="flex items-end">
                <div>
                  <label class="flex items-center gap-2 text-sm text-ink dark:text-ink-muted">
                    <Toggle
                      v-model="editForm.auto_recover"
                      :disabled="!!editQuality?.quality"
                      :aria-label="t('admin.scheduledTests.autoRecover')"
                    />
                    {{ t('admin.scheduledTests.autoRecover') }}
                  </label>
                  <p class="mt-0.5 text-xs text-ink-muted dark:text-ink-muted">
                    {{ t('admin.scheduledTests.autoRecoverHelp') }}
                  </p>
                </div>
              </div>
            </div>
            <QualityProbeFields v-if="editQuality?.quality?.action === 'observe_only' && editQuality.quality.judge?.kind !== 'jev'" v-model="editQuality" />
            <div class="mt-3 flex justify-end gap-2">
              <button
                @click="cancelEdit"
                class="btn btn-secondary"
              >
                {{ t('common.cancel') }}
              </button>
              <button
                @click="handleEdit"
                :disabled="!editForm.model_id || !editForm.cron_expression || updating"
                class="btn btn-primary gap-1.5"
              >
                <Icon v-if="updating" name="refresh" size="sm" class="animate-spin" :stroke-width="2" />
                {{ t('common.save') }}
              </button>
            </div>
          </div>

          <!-- Expanded Results Section -->
          <div
            v-if="expandedPlanId === plan.id"
            :id="`scheduled-results-${plan.id}`"
            class="border-t border-line py-3"
          >
            <div class="mb-2 text-xs font-medium text-ink dark:text-ink-muted">
              {{ t('admin.scheduledTests.results') }}
            </div>

            <!-- Results Loading -->
            <div v-if="loadingResults" class="flex items-center justify-center py-4">
              <Icon name="refresh" size="sm" class="animate-spin text-ink-muted" :stroke-width="2" />
              <span class="ml-2 text-xs text-ink-muted">{{ t('common.loading') }}...</span>
            </div>

            <!-- No Results -->
            <div
              v-else-if="results.length === 0"
              class="py-4 text-center text-xs text-ink-muted dark:text-ink-muted"
            >
              {{ t('admin.scheduledTests.noResults') }}
            </div>

            <!-- Results List -->
            <div v-else class="max-h-64 divide-y divide-line overflow-y-auto">
              <div
                v-for="result in results"
                :key="result.id"
                class="min-w-0 py-3"
              >
                <div class="flex flex-wrap items-center justify-between gap-2">
                  <div class="flex flex-wrap items-center gap-2">
                    <!-- Status Badge -->
                    <span
                      :class="[
                        'inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium',
                        result.status === 'success'
                          ? 'bg-green-100 text-green-700 dark:bg-green-500/20 dark:text-green-400'
                          : result.status === 'running'
                            ? 'bg-blue-100 text-blue-700 dark:bg-blue-500/20 dark:text-blue-400'
                            : 'bg-red-100 text-red-700 dark:bg-red-500/20 dark:text-red-400'
                      ]"
                    >
                      {{
                        result.status === 'success'
                          ? t('admin.scheduledTests.success')
                          : result.status === 'running'
                            ? t('admin.scheduledTests.running')
                            : t('admin.scheduledTests.failed')
                      }}
                    </span>

                    <span v-if="result.status === 'success' && result.latency_budget_ms" class="text-xs">
                      {{ result.latency_ms > result.latency_budget_ms ? t('admin.scheduledTests.overBudget') : t('admin.scheduledTests.withinBudget') }} ({{ result.latency_budget_ms }} ms)
                    </span>
                    <!-- Latency -->
                    <span v-if="result.latency_ms > 0" class="text-xs text-ink-muted dark:text-ink-muted">
                      {{ result.latency_ms }}ms
                    </span>
                  </div>

                  <!-- Started At -->
                  <span class="text-xs text-ink-muted">
                    {{ formatDateTime(result.started_at) }}
                  </span>
                </div>

                <div v-if="result.quality_judgment" class="mt-2 space-y-1 text-xs text-ink-muted">
                  <p>{{ t('admin.scheduledTests.qualityVerdict') }}: {{ t(result.quality_judgment.verdict === 'correct' ? 'admin.scheduledTests.qualityCorrect' : result.quality_judgment.verdict === 'incorrect' ? 'admin.scheduledTests.qualityIncorrect' : 'admin.scheduledTests.qualityUnknown') }}</p>
                  <p class="break-words">{{ result.quality_judgment.reason }}</p>
                </div>

                <!-- Response / Error (collapsible) -->
                <div v-if="result.error_message" class="mt-2">
                  <button
                    type="button"
                    :aria-expanded="expandedResultIds.has(result.id)"
                    class="btn btn-ghost text-left text-danger"
                    @click="toggleResultDetail(result.id)"
                  >
                    {{ t('admin.scheduledTests.errorMessage') }}
                    <Icon
                      name="chevronDown"
                      size="sm"
                      :class="[
                        'inline transition-transform duration-200',
                        expandedResultIds.has(result.id) ? 'rotate-180' : ''
                      ]"
                    />
                  </button>
                  <pre
                    v-if="expandedResultIds.has(result.id)"
                    class="mt-1 max-h-32 overflow-auto whitespace-pre-wrap break-all border-l-2 border-red-300 pl-3 text-xs text-red-700 dark:text-red-300"
                  >{{ result.error_message }}</pre>
                </div>
                <div v-else-if="result.response_text" class="mt-2">
                  <button
                    type="button"
                    :aria-expanded="expandedResultIds.has(result.id)"
                    class="btn btn-ghost text-left"
                    @click="toggleResultDetail(result.id)"
                  >
                    {{ t('admin.scheduledTests.responseText') }}
                    <Icon
                      name="chevronDown"
                      size="sm"
                      :class="[
                        'inline transition-transform duration-200',
                        expandedResultIds.has(result.id) ? 'rotate-180' : ''
                      ]"
                    />
                  </button>
                  <pre
                    v-if="expandedResultIds.has(result.id)"
                    class="mt-1 max-h-32 overflow-auto whitespace-pre-wrap break-all border-l-2 border-line pl-3 text-xs text-ink dark:text-ink-muted"
                  >{{ result.response_text }}</pre>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Delete Confirmation -->
    <ConfirmDialog
      :show="showDeleteConfirm"
      :title="t('admin.scheduledTests.deletePlan')"
      :message="t('admin.scheduledTests.confirmDelete')"
      :confirm-text="t('common.delete')"
      :cancel-text="t('common.cancel')"
      :danger="true"
      @confirm="handleDelete"
      @cancel="showDeleteConfirm = false"
    />
  </BaseDialog>
</template>

<script setup lang="ts">
import { ref, reactive, watch, onBeforeUnmount } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import HelpTooltip from '@/components/common/HelpTooltip.vue'
import Select, { type SelectOption } from '@/components/common/Select.vue'
import Input from '@/components/common/Input.vue'
import Toggle from '@/components/common/Toggle.vue'
import QualityProbeFields from './QualityProbeFields.vue'
import { Icon } from '@/components/icons'
import { adminAPI } from '@/api/admin'
import { useAppStore } from '@/stores/app'
import { formatDateTime } from '@/utils/format'
import type { PelicanTestConfig, ScheduledTestPlan, ScheduledTestResult } from '@/types'

const { t } = useI18n()
const appStore = useAppStore()

const props = defineProps<{
  show: boolean
  accountId: number | null
  modelOptions: SelectOption[]
}>()

const emit = defineEmits<{
  (e: 'close'): void
}>()

// State
const loading = ref(false)
const creating = ref(false)
const newQuality = ref<PelicanTestConfig | null>(null)
const editQuality = ref<PelicanTestConfig | null>(null)
const qualityDefaults = (): PelicanTestConfig => ({
  question_kind: 'candy', prompt_mode: 'custom', prompt: '', reasoning_effort: 'medium', parallel_count: 1,
  quality: { expected_answer: '', action: 'observe_only', remove_group_ids: [], auto_restore: false,
    judge: { kind: 'llm', group_id: 0, model_id: '', prompt: t('qualityOps.defaultJudgePrompt') } },
})
function qualityReady(cfg: PelicanTestConfig | null) {
  if (!cfg) return true
  const q = cfg.quality
  if (cfg.prompt.trim() && q?.expected_answer.trim() && q.judge?.group_id && q.judge.model_id.trim() && q.judge.prompt.trim()) return true
  appStore.showError(t('admin.scheduledTests.qualityRequired'))
  return false
}
const loadingResults = ref(false)
const plans = ref<ScheduledTestPlan[]>([])
const results = ref<ScheduledTestResult[]>([])
const expandedPlanId = ref<number | null>(null)
let resultsRequestId = 0
watch(expandedPlanId, () => {
  resultsRequestId++
  results.value = []
  loadingResults.value = false
}, { flush: 'sync' })
onBeforeUnmount(() => { resultsRequestId++ })
const expandedResultIds = reactive(new Set<number>())
const showAddForm = ref(false)
const showDeleteConfirm = ref(false)
const deletingPlan = ref<ScheduledTestPlan | null>(null)
const editingPlanId = ref<number | null>(null)
const updating = ref(false)
const editForm = reactive({
  latency_budget_ms: 0,
  model_id: '' as string,
  cron_expression: '' as string,
  max_results: '100' as string,
  enabled: true,
  auto_recover: false
})

const newPlan = reactive({
  latency_budget_ms: 0,
  model_id: '' as string,
  cron_expression: '' as string,
  max_results: '100' as string,
  enabled: true,
  auto_recover: false
})

const resetNewPlan = () => {
  newQuality.value = null
  newPlan.latency_budget_ms = 0
  newPlan.model_id = ''
  newPlan.cron_expression = ''
  newPlan.max_results = '100'
  newPlan.enabled = true
  newPlan.auto_recover = false
}

// Load plans when dialog opens
watch(
  () => props.show,
  async (visible) => {
    if (visible && props.accountId) {
      await loadPlans()
    } else {
      plans.value = []
      results.value = []
      expandedPlanId.value = null
      expandedResultIds.clear()
      showAddForm.value = false
      showDeleteConfirm.value = false
    }
  }
)

const loadPlans = async () => {
  if (!props.accountId) return
  loading.value = true
  try {
    plans.value = await adminAPI.scheduledTests.listByAccount(props.accountId)
  } catch (error: any) {
    appStore.showError(error?.message || 'Failed to load plans')
  } finally {
    loading.value = false
  }
}

const handleCreate = async () => {
  if (!props.accountId || !newPlan.model_id || !newPlan.cron_expression) return
  if (!qualityReady(newQuality.value)) return
  creating.value = true
  try {
    const maxResults = Number(newPlan.max_results) || 100
    await adminAPI.scheduledTests.create({
      account_id: props.accountId,
      model_id: newPlan.model_id,
      cron_expression: newPlan.cron_expression,
      enabled: newPlan.enabled,
      max_results: maxResults,
      latency_budget_ms: Number(newPlan.latency_budget_ms),
      auto_recover: newQuality.value ? false : newPlan.auto_recover,
      pelican_config: newQuality.value ?? undefined
    })
    appStore.showSuccess(t('admin.scheduledTests.createSuccess'))
    showAddForm.value = false
    resetNewPlan()
    await loadPlans()
  } catch (error: any) {
    appStore.showError(error?.message || 'Failed to create plan')
  } finally {
    creating.value = false
  }
}

const handleToggleEnabled = async (plan: ScheduledTestPlan, enabled: boolean) => {
  try {
    const updated = await adminAPI.scheduledTests.update(plan.id, { enabled })
    const index = plans.value.findIndex((p) => p.id === plan.id)
    if (index !== -1) {
      plans.value[index] = updated
    }
    appStore.showSuccess(t('admin.scheduledTests.updateSuccess'))
  } catch (error: any) {
    appStore.showError(error?.message || 'Failed to update plan')
  }
}

const startEdit = (plan: ScheduledTestPlan) => {
  editQuality.value = plan.pelican_config ? JSON.parse(JSON.stringify(plan.pelican_config)) : null
  editingPlanId.value = plan.id
  editForm.latency_budget_ms = plan.latency_budget_ms ?? 0
  editForm.model_id = plan.model_id
  editForm.cron_expression = plan.cron_expression
  editForm.max_results = String(plan.max_results)
  editForm.enabled = plan.enabled
  editForm.auto_recover = plan.auto_recover
}

const cancelEdit = () => {
  editingPlanId.value = null
}

const handleEdit = async () => {
  if (!editingPlanId.value || !editForm.model_id || !editForm.cron_expression) return
  if (editQuality.value?.quality?.action === 'observe_only' && editQuality.value.quality.judge?.kind !== 'jev' && !qualityReady(editQuality.value)) return
  updating.value = true
  try {
    const updated = await adminAPI.scheduledTests.update(editingPlanId.value, {
      model_id: editForm.model_id,
      cron_expression: editForm.cron_expression,
      max_results: Number(editForm.max_results) || 100,
      enabled: editForm.enabled,
      latency_budget_ms: Number(editForm.latency_budget_ms),
      auto_recover: editQuality.value?.quality ? false : editForm.auto_recover,
      pelican_config: editQuality.value ?? undefined
    })
    const index = plans.value.findIndex((p) => p.id === editingPlanId.value)
    if (index !== -1) {
      plans.value[index] = updated
    }
    appStore.showSuccess(t('admin.scheduledTests.updateSuccess'))
    editingPlanId.value = null
  } catch (error: any) {
    appStore.showError(error?.message || 'Failed to update plan')
  } finally {
    updating.value = false
  }
}

const confirmDeletePlan = (plan: ScheduledTestPlan) => {
  deletingPlan.value = plan
  showDeleteConfirm.value = true
}

const handleDelete = async () => {
  if (!deletingPlan.value) return
  try {
    await adminAPI.scheduledTests.delete(deletingPlan.value.id)
    appStore.showSuccess(t('admin.scheduledTests.deleteSuccess'))
    plans.value = plans.value.filter((p) => p.id !== deletingPlan.value!.id)
    if (expandedPlanId.value === deletingPlan.value.id) {
      expandedPlanId.value = null
      results.value = []
    }
  } catch (error: any) {
    appStore.showError(error?.message || 'Failed to delete plan')
  } finally {
    showDeleteConfirm.value = false
    deletingPlan.value = null
  }
}

const toggleExpand = async (planId: number) => {
  if (expandedPlanId.value === planId) {
    expandedPlanId.value = null
    results.value = []
    expandedResultIds.clear()
    return
  }

  expandedPlanId.value = planId
  expandedResultIds.clear()
  loadingResults.value = true
  const requestId = resultsRequestId
  try {
    const data = await adminAPI.scheduledTests.listResults(planId, 20)
    if (requestId !== resultsRequestId) return
    results.value = data
  } catch (error: any) {
    if (requestId !== resultsRequestId) return
    appStore.showError(error?.message || 'Failed to load results')
    results.value = []
  } finally {
    if (requestId === resultsRequestId) loadingResults.value = false
  }
}

const toggleResultDetail = (resultId: number) => {
  if (expandedResultIds.has(resultId)) {
    expandedResultIds.delete(resultId)
  } else {
    expandedResultIds.add(resultId)
  }
}
</script>

<style scoped>
.scheduled-tests-workspace :deep(.input),
.scheduled-tests-workspace :deep(.grid > *) { min-width: 0; }
</style>
