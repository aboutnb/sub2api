<template>
  <section class="min-w-0 space-y-4" :aria-label="t('qqbot.simple.diagnostics')">
    <div class="flex flex-wrap items-center justify-between gap-3"><h2 class="text-lg font-semibold">{{ t('qqbot.simple.diagnostics') }}</h2><button type="button" class="btn btn-ghost" :disabled="busy || !!requestedKinds.length" @click="load"><Icon name="refresh" size="sm" />{{ t('common.refresh') }}</button></div>
    <p class="text-sm text-ink-muted">{{ t('qqbot.simple.checksHelp') }}</p>
    <p v-if="error" role="alert" class="text-sm text-red-600 dark:text-red-300">{{ error }}</p>
    <p v-if="running" role="status" class="text-sm text-primary-600 dark:text-primary-300">{{ t('qqbot.simple.probing', { name: probeLabel(running) }) }}</p>
    <ul v-if="readiness" class="divide-y divide-line">
      <li v-for="check in readiness.checks" :key="check.code" class="flex flex-wrap items-start gap-3 py-3 text-sm">
        <span class="shrink-0 py-1 text-xs font-medium" :class="check.status === 'ready' ? 'text-emerald-700 dark:text-emerald-300' : check.status === 'blocked' ? 'text-red-700 dark:text-red-300' : 'text-amber-700 dark:text-amber-300'">{{ t('qqbot.simple.status.' + check.status) }}</span>
        <span class="min-w-0 flex-1 [overflow-wrap:anywhere]">{{ check.message }}</span>
        <button v-if="check.code.startsWith('probe_')" type="button" class="btn btn-ghost btn-sm" :disabled="busy" @click="requestRun([check.code.slice(6)])">{{ t('qqbot.simple.testAgain') }}</button>
        <RouterLink v-else :to="check.action" class="btn btn-ghost btn-sm">{{ t('qqbot.simple.inspect') }}</RouterLink>
      </li>
    </ul>
    <button type="button" class="btn btn-primary" :disabled="busy || !pending.length" @click="requestRun(pending)">{{ t('qqbot.simple.runChecks') }}</button>
    <p class="text-xs text-ink-muted">{{ t('qqbot.simple.testCost') }}</p>
    <ConfirmDialog
      :show="!!requestedKinds.length"
      :title="t('qqbot.simple.runChecks')"
      :message="t('qqbot.simple.probeConfirm', { names: requestedKinds.map(probeLabel).join('、') })"
      :pending="busy"
      @confirm="run"
      @cancel="cancelRun"
    />
  </section>
</template>
<script setup lang="ts">
import { computed, onMounted, onBeforeUnmount, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import { qqbotAPI, type QQSetupReadiness } from '@/api/qqbot'
const emit = defineEmits<{ ready: [value: boolean]; busy: [value: boolean] }>()
const { t } = useI18n()
const readiness = ref<QQSetupReadiness>(), busy = ref(false), running = ref(''), error = ref('')
const requestedKinds = ref<string[]>([])
const pending = computed(() => readiness.value?.checks.filter(c => c.code.startsWith('probe_') && c.status !== 'ready').map(c => c.code.slice(6)) || [])
let alive = true
function probeLabel(kind: string) { return t('qqbot.simple.probes.' + kind) }
async function refresh() { const result = await qqbotAPI.setupChecks(); if (alive) { readiness.value = result; emit('ready', result.ready) } }
async function load() { if (busy.value) return; busy.value = true; emit('busy', true); emit('ready', false); error.value = ''; try { await refresh() } catch (e) { if (alive) error.value = (e as Error).message } finally { if (alive) { busy.value = false; emit('busy', false) } } }
function requestRun(kinds: string[]) {
  if (busy.value || requestedKinds.value.length || !kinds.length) return
  requestedKinds.value = [...kinds]
}
function cancelRun() { if (!busy.value) requestedKinds.value = [] }
async function run() {
  if (busy.value || !requestedKinds.value.length) return
  const kinds = [...requestedKinds.value]
  busy.value = true; emit('busy', true); emit('ready', false); error.value = ''
  try { for (const kind of [...kinds]) { if (!alive) break; running.value = kind; const result = await qqbotAPI.setupProbe(kind); await refresh(); if (result.status !== 'ready') break } }
  catch (e) { if (alive) error.value = (e as Error).message }
  finally { if (alive) { requestedKinds.value = []; running.value = ''; busy.value = false; emit('busy', false) } }
}
onMounted(load)
onBeforeUnmount(() => { alive = false })
defineExpose({ reload: load })
</script>
