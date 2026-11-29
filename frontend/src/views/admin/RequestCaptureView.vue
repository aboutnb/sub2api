<template>
  <AppLayout>
    <div class="space-y-5">
      <SmartOpsNav />
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div><h1 class="text-2xl font-semibold text-gray-900 dark:text-white">{{ t('admin.requestCapture.title') }}</h1><p class="mt-1 text-sm text-gray-500">{{ t('admin.requestCapture.description') }}</p></div>
        <button type="button" class="btn btn-ghost btn-sm" :disabled="loading || busy" @click="refresh">{{ t('admin.requestCapture.refresh') }}</button>
      </div>
      <p class="rounded-lg bg-amber-50 p-4 text-sm text-amber-900 dark:bg-amber-950 dark:text-amber-200">{{ t('admin.requestCapture.privacy') }}</p>
      <p v-if="error" role="alert" class="rounded-lg bg-red-50 p-3 text-sm text-red-700 dark:bg-red-950 dark:text-red-200">{{ error }}</p>
      <div v-if="stats" class="grid gap-x-6 gap-y-2 text-sm sm:grid-cols-2 xl:grid-cols-3 [overflow-wrap:anywhere]">
        <span>{{ t('admin.requestCapture.instance') }}: <code>{{ stats.instance_id }}</code></span>
        <span>{{ t('admin.requestCapture.used') }}: {{ bytes(stats.used_bytes) }}</span>
        <span>{{ t('admin.requestCapture.active') }}: {{ stats.active_requests }}</span>
        <span>{{ t('admin.requestCapture.buffer') }}: {{ bytes(stats.buffer_bytes) }}</span>
        <span v-if="stats.admission_skipped">{{ t('admin.requestCapture.admissionSkipped') }}: {{ stats.admission_skipped }}</span>
        <strong v-if="stats.storage_error" class="text-red-600">{{ t('admin.requestCapture.storageError') }}</strong>
      </div>
      <form class="query-controls space-y-4" @submit.prevent="create">
        <h2 class="text-base font-semibold">{{ t('admin.requestCapture.create') }}</h2>
        <div class="grid gap-4 md:grid-cols-4">
          <div class="space-y-1"><label for="capture-target-type" class="input-label">{{ t('admin.requestCapture.targetType') }}</label><Select id="capture-target-type" v-model="targetType" :options="targetTypeOptions" :aria-label="t('admin.requestCapture.targetType')" :disabled="busy" /></div>
          <label class="space-y-1 md:col-span-2"><span class="input-label">{{ t('admin.requestCapture.search') }}</span><input v-model="search" class="input" type="search" :placeholder="t('admin.requestCapture.searchHint')" /></label>
          <label class="space-y-1"><span class="input-label">{{ t('admin.requestCapture.duration') }}</span><input v-model.number="duration" class="input" type="number" min="1" max="1440" step="1" required /></label>
        </div>
        <div class="flex flex-wrap items-center gap-3">
          <Select v-model="targetID" class="min-w-0 basis-full sm:flex-1 sm:basis-0" :options="targetOptions" :aria-label="t('admin.requestCapture.target')" :disabled="busy || searching" />
          <button type="button" class="btn btn-ghost btn-sm" :disabled="targetPage <= 1 || searching" @click="loadTargets(targetPage - 1)">{{ t('admin.requestCapture.previous') }}</button>
          <button type="button" class="btn btn-ghost btn-sm" :disabled="!targetMore || searching" @click="loadTargets(targetPage + 1)">{{ t('admin.requestCapture.next') }}</button>
        </div>
        <label class="flex items-center gap-2 text-sm"><input v-model="saveMedia" type="checkbox" class="checkbox" />{{ t('admin.requestCapture.saveMedia') }}</label>
        <p class="text-xs text-gray-500">{{ t('admin.requestCapture.targetHint') }}</p>
        <button class="btn btn-primary" :disabled="busy || !targetID || !validDuration">{{ t('admin.requestCapture.start') }}</button>
      </form>
      <div class="min-w-0">
        <div class="overflow-x-auto"><table class="w-full text-left text-sm">
          <thead class="bg-gray-50 text-gray-500 dark:bg-dark-800"><tr><th class="p-3">{{ t('admin.requestCapture.target') }}</th><th class="p-3">{{ t('admin.requestCapture.status') }}</th><th class="p-3">{{ t('admin.requestCapture.remaining') }}</th><th class="p-3">{{ t('admin.requestCapture.records') }}</th><th class="p-3">{{ t('admin.requestCapture.incomplete') }}</th><th class="p-3">{{ t('admin.requestCapture.size') }}</th><th class="p-3">{{ t('admin.requestCapture.actions') }}</th></tr></thead>
          <tbody class="divide-y divide-line"><tr v-for="task in tasks" :key="task.id" :class="{ 'bg-primary-50 dark:bg-primary-900/20': selectedTask?.id === task.id }">
            <td class="p-3"><button type="button" class="btn btn-ghost justify-start text-left" @click="selectTask(task)">{{ t('admin.requestCapture.' + task.target_type) }} #{{ task.target_id }} {{ task.target_name }}</button><div class="text-xs text-gray-500">{{ task.save_media ? t('admin.requestCapture.mediaIncluded') : t('admin.requestCapture.metadataOnly') }}</div></td>
            <td class="p-3">{{ task.status }}<div v-if="task.reason" class="text-xs text-amber-700">{{ task.reason }}</div></td><td class="p-3">{{ remaining(task) }}</td><td class="p-3">{{ task.requests }}</td><td class="p-3">{{ task.partial }} / {{ task.skipped }}</td><td class="p-3">{{ bytes(task.bytes) }}</td>
            <td class="p-3"><div class="flex items-center gap-1"><button v-if="task.status === 'running'" type="button" class="btn btn-ghost btn-sm" :disabled="busy" @click="stop(task)">{{ t('admin.requestCapture.stop') }}</button><button v-else type="button" class="btn btn-ghost btn-sm" :disabled="busy || !streamExport" @click="download(task.id)">{{ t('admin.requestCapture.export') }}</button><button type="button" class="btn btn-ghost text-danger" :disabled="busy" @click="remove(task)">{{ t('admin.requestCapture.delete') }}</button></div></td>
          </tr><tr v-if="!tasks.length"><td colspan="7" class="p-6 text-center text-gray-500">{{ t('admin.requestCapture.empty') }}</td></tr></tbody>
        </table></div>
        <div class="flex items-center justify-end gap-3 py-3"><button type="button" class="btn btn-ghost btn-sm" :disabled="taskPage <= 1 || loading || busy" @click="changeTaskPage(-1)">{{ t('admin.requestCapture.previous') }}</button><span class="text-sm tabular-nums">{{ taskPage }}</span><button type="button" class="btn btn-ghost btn-sm" :disabled="!taskMore || loading || busy" @click="changeTaskPage(1)">{{ t('admin.requestCapture.next') }}</button></div>
      </div>
      <p v-if="!streamExport" class="text-sm text-gray-500">{{ t('admin.requestCapture.exportBrowser') }}</p>
      <section v-if="selectedTask" class="min-w-0 space-y-4">
        <h2 class="font-semibold">{{ t('admin.requestCapture.records') }} - {{ selectedTask.target_name }}</h2>
        <form class="query-controls flex flex-wrap items-center gap-3" @submit.prevent="recordPage = 1; loadRecords()"><input v-model.trim="requestID" class="input max-w-md" placeholder="Request ID" aria-label="Request ID" /><span class="text-sm text-ink-muted">{{ t('admin.requestCapture.errorsOnly') }}</span><button class="btn btn-secondary">{{ t('admin.requestCapture.filter') }}</button></form>
        <div class="overflow-x-auto"><table class="w-full text-left text-sm"><thead><tr><th class="p-2">Request ID</th><th class="p-2">{{ t('admin.requestCapture.model') }}</th><th class="p-2">{{ t('admin.requestCapture.status') }}</th><th class="p-2">{{ t('admin.requestCapture.size') }}</th></tr></thead><tbody><tr v-for="record in records" :key="record.id" class="border-t border-gray-100 dark:border-dark-700"><td class="p-2"><button type="button" class="btn btn-ghost justify-start break-all text-left" @click="viewRecord(record)">{{ record.request_id || record.id }}</button><div class="text-xs text-gray-500">{{ record.created_at }} / {{ record.protocol }}<span v-if="record.turn"> / {{ t('admin.requestCapture.turn') }} {{ record.turn }}</span></div></td><td class="p-2">{{ record.model }}</td><td class="p-2"><span>HTTP {{ record.status }}</span><span v-if="record.is_error" class="ml-2 text-red-600" data-testid="capture-outcome">{{ captureOutcome(record) }}</span><div v-if="record.error_code" class="break-all text-xs text-red-600">{{ record.error_code }}</div><span v-if="record.partial" class="ml-2 text-amber-700">{{ record.reason || t('admin.requestCapture.partial') }}</span></td><td class="p-2">{{ bytes(record.bytes) }}</td></tr></tbody></table></div>
        <div class="flex justify-end gap-3"><button class="btn btn-secondary" :disabled="recordPage <= 1" @click="recordPage--; loadRecords()">{{ t('admin.requestCapture.previous') }}</button><span class="self-center">{{ recordPage }}</span><button class="btn btn-secondary" :disabled="!recordMore" @click="recordPage++; loadRecords()">{{ t('admin.requestCapture.next') }}</button></div>
      </section>
      <section v-if="detail" class="min-w-0 space-y-4">
        <div class="flex justify-between gap-3"><h2 class="font-semibold">{{ t('admin.requestCapture.detail') }} - {{ detail.request_id }}</h2><button class="btn btn-secondary" :disabled="busy || !streamExport || selectedTask?.status === 'running'" @click="download(detail.task_id, detail.id)">{{ t('admin.requestCapture.export') }}</button></div>
        <p v-if="detail.is_error" class="text-sm text-red-600">HTTP {{ detail.status }} · {{ captureOutcome(detail) }}<span v-if="detail.error_code"> · {{ detail.error_code }}</span></p>
        <p v-if="detail.partial" class="text-sm text-amber-700">{{ t('admin.requestCapture.partial') }}: {{ detail.reason }}</p>
        <details><summary class="cursor-pointer text-sm">{{ t('admin.requestCapture.metadata') }}</summary><pre class="mt-2 max-h-64 overflow-auto whitespace-pre-wrap break-all rounded bg-gray-50 p-3 text-xs dark:bg-dark-900">{{ metadata }}</pre></details>
        <div class="flex flex-wrap gap-2"><button v-for="item in stages" :key="item" class="btn" :class="stage === item ? 'btn-primary' : 'btn-secondary'" @click="selectStage(item)">{{ t('admin.requestCapture.' + item) }}</button></div>
        <Select v-if="stageParts.length" :model-value="part?.name ?? ''" :options="partOptions" :aria-label="t('admin.requestCapture.segment')" @update:model-value="selectPart(String($event))" />
        <p v-else class="text-sm text-gray-500">{{ t('admin.requestCapture.noPart') }}</p>
        <p v-if="part?.omitted" class="text-sm text-amber-700">{{ t('admin.requestCapture.omitted') }}: {{ part.omitted }}</p>
        <pre v-if="part" class="max-h-[36rem] overflow-auto whitespace-pre-wrap break-all rounded-lg bg-gray-950 p-4 text-xs leading-5 text-gray-100">{{ content }}</pre>
        <div v-if="part" class="flex gap-3"><button class="btn btn-secondary" :disabled="contentOffset === 0 || contentLoading" @click="readContent(0)">{{ t('admin.requestCapture.firstSegment') }}</button><button class="btn btn-secondary" :disabled="!contentMore || contentLoading" @click="readContent(nextOffset)">{{ t('admin.requestCapture.nextSegment') }}</button></div>
      </section>
      <ConfirmDialog
        :show="!!deleteTarget"
        :title="t('admin.requestCapture.delete')"
        :message="t('admin.requestCapture.deleteConfirm')"
        :pending="busy"
        danger
        @confirm="confirmRemove"
        @cancel="cancelRemove"
      >
        <p v-if="deleteTarget" class="break-words text-sm text-gray-500 [overflow-wrap:anywhere]">{{ deleteTarget.label }}</p>
      </ConfirmDialog>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import AppLayout from '@/components/layout/AppLayout.vue'
import SmartOpsNav from '@/components/admin/operations/SmartOpsNav.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import Select from '@/components/common/Select.vue'
import { adminAPI } from '@/api'
import { useAdminSettingsStore } from '@/stores/adminSettings'
import * as api from '@/api/admin/requestCaptures'
import type { CaptureTask, CaptureRecord, CapturePart, CaptureStats, CaptureTarget } from '@/api/admin/requestCaptures'

const { t } = useI18n()
const router = useRouter()
const settings = useAdminSettingsStore()
const kinds: CaptureTarget[] = ['user', 'account', 'group']
const stages = ['client_request', 'upstream_request', 'upstream_response', 'client_response']
const targetType = ref<CaptureTarget>('user'), targetID = ref(0), duration = ref(10), saveMedia = ref(false), search = ref('')
const targets = ref<Array<{ id: number; label: string }>>([]), targetPage = ref(1), targetMore = ref(false), searching = ref(false)
const tasks = ref<CaptureTask[]>([]), stats = ref<CaptureStats>(), taskPage = ref(1), taskMore = ref(false)
const selectedTask = ref<CaptureTask>(), records = ref<CaptureRecord[]>([]), recordPage = ref(1), recordMore = ref(false)
const requestID = ref(''), detail = ref<CaptureRecord>(), stage = ref(stages[0]), part = ref<CapturePart>()
const content = ref(''), contentOffset = ref(0), nextOffset = ref(0), contentMore = ref(false), contentLoading = ref(false)
const loading = ref(false), busy = ref(false), error = ref(''), now = ref(Date.now())
const deleteTarget = ref<{ id: string; label: string }>()
const streamExport = api.canStreamExport()
const validDuration = computed(() => Number.isInteger(duration.value) && duration.value >= 1 && duration.value <= 1440)
const stageParts = computed(() => (detail.value?.parts || []).filter(item => item.stage === stage.value).sort((a, b) => a.name.localeCompare(b.name)))
const targetTypeOptions = computed(() => kinds.map(value => ({ value, label: t('admin.requestCapture.' + value) })))
const targetOptions = computed(() => [
  { value: 0, label: t('admin.requestCapture.selectTarget'), disabled: true },
  ...(targetID.value && !targets.value.some(item => item.id === targetID.value) ? [{ value: targetID.value, label: `#${targetID.value}` }] : []),
  ...targets.value.map(item => ({ value: item.id, label: `#${item.id} ${item.label}` })),
])
const partOptions = computed(() => stageParts.value.map(item => ({
  value: item.name,
  label: `${item.name} / ${t('admin.requestCapture.attempt')} ${item.attempt} / ${t('admin.requestCapture.turn')} ${item.turn} / ${bytes(item.bytes)}`,
})))
const metadata = computed(() => { if (!detail.value) return ''; const { parts: _parts, ...meta } = detail.value; return JSON.stringify(meta, null, 2) })
let poll: ReturnType<typeof setInterval> | undefined, debounce: ReturnType<typeof setTimeout> | undefined
let searchAbort: AbortController | undefined, disposed = false, detailVersion = 0, contentVersion = 0
function captureOutcome(record: CaptureRecord) {
  if (record.status >= 400) return t('admin.requestCapture.requestFailed')
  if (record.client_outcome === 'failed' || (!record.client_outcome && record.error_code === 'basispoints_stream_incomplete')) return t('admin.requestCapture.streamFailed')
  if (record.client_outcome === 'completed') return t('admin.requestCapture.completedWithErrors')
  // Older exports do not distinguish final failure from a recovered attempt.
  return t('admin.requestCapture.containsErrors')
}
function bytes(value: number) { return (value / 1048576).toFixed(2) + ' MiB' }
function remaining(task: CaptureTask) { if (task.status !== 'running') return '-'; const seconds = Math.max(0, Math.ceil((Date.parse(task.expires_at) - now.value) / 1000)); return Math.floor(seconds / 60) + 'm ' + seconds % 60 + 's' }
function report(err: unknown) { const e = err as { message?: string; status?: number; name?: string; code?: string }; if (e.name === 'AbortError' || e.code === 'ERR_CANCELED') return; error.value = e.message || t('admin.requestCapture.failed'); if (e.status === 404 && e.message === 'Request capture is disabled') { settings.setRequestCaptureEnabledLocal(false); void router.replace('/admin/settings') } }
async function loadTargets(page = 1) {
  searchAbort?.abort(); const controller = new AbortController(); searchAbort = controller; searching.value = true
  try {
    const kind = targetType.value, options = { signal: controller.signal }, filter = { search: search.value }
    const result = kind === 'user' ? await adminAPI.users.list(page, 20, filter, options) : kind === 'account' ? await adminAPI.accounts.list(page, 20, { ...filter, lite: 'true' }, options) : await adminAPI.groups.list(page, 20, filter, options)
    if (controller.signal.aborted || disposed) return
    targets.value = result.items.map(item => ({ id: item.id, label: 'email' in item ? item.email : item.name }))
    targetPage.value = page; targetMore.value = page * 20 < result.total
  } catch (err) { if (!controller.signal.aborted) report(err) } finally { if (searchAbort === controller) searching.value = false }
}
async function loadRecords() { if (!selectedTask.value) return; const id = selectedTask.value.id; try { const result = await api.listRecords(id, recordPage.value, requestID.value, true); if (!disposed && selectedTask.value?.id === id) { records.value = result.items; recordMore.value = result.has_more } } catch (err) { report(err) } }
async function refresh() { if (loading.value || disposed) return; loading.value = true; try { const result = await api.listTasks(taskPage.value); if (disposed) return; tasks.value = result.items; stats.value = result.stats; taskMore.value = result.has_more; if (selectedTask.value) { selectedTask.value = result.items.find(item => item.id === selectedTask.value?.id) || selectedTask.value; await loadRecords() } } catch (err) { report(err) } finally { loading.value = false } }
async function action(fn: () => Promise<void>) { if (busy.value) return; busy.value = true; error.value = ''; try { await fn(); await refresh() } catch (err) { report(err) } finally { busy.value = false } }
async function create() { if (deleteTarget.value || !targetID.value || !validDuration.value) return; await action(async () => { const task = await api.createTask({ target_type: targetType.value, target_id: targetID.value, duration_minutes: duration.value, save_media: saveMedia.value }); taskPage.value = 1; selectTask(task) }) }
async function stop(task: CaptureTask) { await action(() => api.stopTask(task.id)) }
function remove(task: CaptureTask) {
  if (busy.value || deleteTarget.value) return
  deleteTarget.value = { id: task.id, label: `${t('admin.requestCapture.' + task.target_type)} #${task.target_id} ${task.target_name}` }
}
function cancelRemove() { if (!busy.value) deleteTarget.value = undefined }
async function confirmRemove() {
  const target = deleteTarget.value
  if (!target || busy.value) return
  await action(async () => {
    await api.deleteTask(target.id)
    if (selectedTask.value?.id === target.id) { selectedTask.value = undefined; detail.value = undefined; records.value = []; detailVersion++; contentVersion++ }
  })
  deleteTarget.value = undefined
}
async function download(task: string, record?: string) { await action(() => api.exportCapture(task, record)) }
function changeTaskPage(delta: number) { taskPage.value += delta; void refresh() }
function selectTask(task: CaptureTask) { selectedTask.value = task; recordPage.value = 1; records.value = []; detail.value = undefined; detailVersion++; contentVersion++; void loadRecords() }
async function viewRecord(record: CaptureRecord) { const version = ++detailVersion; try { const result = await api.getRecord(record.task_id, record.id); if (version !== detailVersion || disposed) return; detail.value = result; selectStage(stages[0]) } catch (err) { report(err) } }
function selectStage(value: string) { stage.value = value; part.value = stageParts.value[0]; content.value = ''; contentMore.value = false; contentVersion++; if (part.value && part.value.bytes > 0) void readContent(0) }
function selectPart(name: string) { part.value = stageParts.value.find(item => item.name === name); content.value = ''; contentVersion++; if (part.value && part.value.bytes > 0) void readContent(0) }
async function readContent(offset: number) { if (!detail.value || !part.value) return; const version = ++contentVersion; contentLoading.value = true; try { const result = await api.getContent(detail.value.task_id, detail.value.id, part.value.name, offset); if (version !== contentVersion || disposed) return; content.value = result.text; contentOffset.value = offset; nextOffset.value = result.next_offset; contentMore.value = result.has_more } catch (err) { report(err) } finally { if (version === contentVersion) contentLoading.value = false } }
watch([targetType, search], () => { targetID.value = 0; clearTimeout(debounce); debounce = setTimeout(() => { void loadTargets(1) }, 250) })
onMounted(() => { void refresh(); void loadTargets(); poll = setInterval(() => { now.value = Date.now(); void refresh() }, 3000) })
onUnmounted(() => { disposed = true; clearInterval(poll); clearTimeout(debounce); searchAbort?.abort(); detailVersion++; contentVersion++ })
</script>
