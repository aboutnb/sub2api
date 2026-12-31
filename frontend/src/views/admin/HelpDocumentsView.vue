<template>
  <AppLayout>
    <div class="space-y-6">
      <header class="flex flex-wrap items-start justify-between gap-4">
        <div><h1 class="text-2xl font-semibold">{{ t('admin.helpDocuments.title') }}</h1><p class="mt-2 text-ink-muted">{{ t('admin.helpDocuments.description') }}</p></div>
        <button type="button" class="btn btn-primary" @click="create"><Icon name="plus" size="sm" />{{ t('common.create') }}</button>
      </header>
      <p v-if="error" role="alert" class="text-red-600">{{ error }}</p>
      <p v-if="loading">{{ t('common.loading') }}</p>
      <div v-else class="divide-y divide-line border-y border-line">
        <article v-for="item in items" :key="item.id" class="flex flex-wrap items-center justify-between gap-x-6 gap-y-3 py-5">
          <div class="min-w-0 flex-1 basis-72">
            <div class="flex flex-wrap items-center gap-2">
              <h2 class="break-words font-semibold [overflow-wrap:anywhere]">{{ item.title }}</h2>
              <span class="badge shrink-0" :class="item.status === 'published' ? 'badge-success' : 'badge-gray'">{{ t('admin.helpDocuments.' + item.status) }}</span>
            </div>
            <div class="mt-2 flex flex-wrap gap-x-3 gap-y-1 text-xs text-ink-muted">
              <span class="break-all">{{ item.slug }}</span>
              <span class="whitespace-nowrap">{{ item.category }}</span>
              <span class="whitespace-nowrap">v{{ item.version }}</span>
            </div>
          </div>
          <div class="flex flex-wrap items-center gap-1">
            <button type="button" class="btn btn-ghost btn-sm" :disabled="busy" @click="edit(item)"><Icon name="edit" size="sm" />{{ t('common.edit') }}</button>
            <button type="button" class="btn btn-ghost btn-sm text-primary-600 dark:text-primary-400" :disabled="busy" @click="transition(item, 'publish')"><Icon name="arrowUp" size="sm" />{{ t('admin.helpDocuments.publish') }}</button>
            <button v-if="item.status === 'published'" type="button" class="btn btn-ghost btn-sm" :disabled="busy" @click="transition(item, 'unpublish')">{{ t('admin.helpDocuments.unpublish') }}</button>
            <button v-if="item.can_rollback" type="button" class="btn btn-ghost btn-sm" :disabled="busy" @click="transition(item, 'rollback')"><Icon name="history" size="sm" />{{ t('admin.helpDocuments.rollback') }}</button>
            <button type="button" class="btn btn-ghost btn-icon text-danger" :aria-label="`${t('common.delete')} ${item.title}`" :title="t('common.delete')" :disabled="busy" @click="deleting = item"><Icon name="trash" size="sm" /></button>
          </div>
        </article>
        <p v-if="!items.length" class="py-12 text-center text-ink-muted">{{ t('helpCenter.empty') }}</p>
      </div>
      <nav v-if="pages > 1" class="flex flex-wrap items-center justify-end gap-3" :aria-label="t('pagination.pageOf', { page, total: pages })">
        <button type="button" class="btn btn-ghost" :disabled="page === 1 || loading" @click="page--; load()"><Icon name="chevronLeft" size="sm" />{{ t('admin.helpDocuments.previous') }}</button>
        <span class="text-sm tabular-nums text-ink-muted">{{ page }} / {{ pages }}</span>
        <button type="button" class="btn btn-ghost" :disabled="page === pages || loading" @click="page++; load()">{{ t('admin.helpDocuments.next') }}<Icon name="chevronRight" size="sm" /></button>
      </nav>
    </div>
    <BaseDialog :show="editing !== null" :title="t('admin.helpDocuments.editor')" width="extra-wide" :pending="busy" @close="editing = null">
      <div class="grid min-w-0 gap-6" :class="previewContent !== null && 'xl:grid-cols-2'">
      <form id="help-document-editor" class="min-w-0 space-y-4 text-sm" @submit.prevent="save">
        <p v-if="editorError" role="alert" class="text-red-600">{{ editorError }}</p>
        <label class="block">{{ t('admin.helpDocuments.articleTitle') }}<input v-model="form.title" class="input mt-1 w-full" required maxlength="240"></label>
        <div class="grid gap-4 sm:grid-cols-2">
          <label class="block">Slug<input v-model="form.slug" :readonly="Boolean(editing?.id)" class="input mt-1 w-full" required maxlength="160" pattern="[a-z0-9]+([-/][a-z0-9]+)*"></label>
          <div><span class="block">{{ t('admin.helpDocuments.category') }}</span><Select v-model="form.category" class="mt-1" :aria-label="t('admin.helpDocuments.category')" :options="categories.map(category => ({ value: category, label: category }))" /></div>
        </div>
        <div class="grid gap-4" :class="previewContent === null && 'sm:grid-cols-2'">
          <label class="block">{{ t('admin.helpDocuments.summary') }}<textarea v-model="form.summary" class="input mt-1 w-full resize-y" rows="3" maxlength="1000" /></label>
          <div><label for="help-document-selectors" class="block">{{ t('admin.helpDocuments.selectors') }}</label><textarea id="help-document-selectors" v-model="schemaText" class="input mt-1 w-full resize-y font-mono" rows="3" aria-describedby="help-document-selector-hint" /><p id="help-document-selector-hint" class="mt-1 text-xs leading-5 text-ink-muted">{{ t('admin.helpDocuments.selectorHint') }}</p></div>
        </div>
        <label class="block">Markdown<textarea v-model="form.content_markdown" class="input mt-1 min-h-72 w-full resize-y font-mono text-sm leading-6" maxlength="200000" required /></label>
      </form>
      <section v-if="previewContent !== null" ref="previewPanel" tabindex="-1" class="min-w-0 border-t border-line pt-4 focus-visible:outline-none xl:border-l xl:border-t-0 xl:pl-6 xl:pt-0" :aria-label="t('admin.helpDocuments.preview')">
        <h2 class="mb-3 text-sm font-semibold">{{ t('admin.helpDocuments.preview') }}</h2>
        <div class="min-w-0 overflow-x-auto break-words"><HelpMarkdown :content="previewContent" /></div>
      </section>
      </div>
      <template #footer>
        <div class="flex w-full flex-wrap items-center justify-end gap-3">
        <button type="button" class="btn btn-ghost mr-auto" :disabled="busy" @click="preview"><Icon name="eye" size="sm" />{{ t('admin.helpDocuments.preview') }}</button>
        <button type="button" class="btn btn-ghost" :disabled="busy" @click="editing = null">{{ t('common.cancel') }}</button>
        <button type="submit" form="help-document-editor" class="btn btn-primary" :disabled="busy">{{ t('admin.helpDocuments.saveDraft') }}</button>
        </div>
      </template>
    </BaseDialog>
    <ConfirmDialog :show="deleting !== null" :title="t('common.delete')" :message="`${deleting?.title ?? ''}\n${t('admin.helpDocuments.deleteConfirm')}`" :pending="busy" danger @confirm="remove" @cancel="!busy && (deleting = null)" />
  </AppLayout>
</template>

<script setup lang="ts">
import { nextTick, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import HelpMarkdown from '@/components/help/HelpMarkdown.vue'
import Select from '@/components/common/Select.vue'
import { apiClient } from '@/api/client'
import type { HelpDocument } from '@/api/helpDocs'
const { t } = useI18n()
const categories = ['quick-start', 'guide', 'claude-desktop', 'roo-code', 'claude-code', 'codex', 'opencode', 'gemini-cli', 'grok-cli', 'cherry-studio', 'cursor', 'cline', 'dsh', 'pi', 'openclaw', 'hermes', 'workbuddy', 'zcode', 'trae', 'kiss-translator', 'immersive-translate', 'sillytavern', 'tavernai', 'api', 'faq']
const items = ref<HelpDocument[]>([])
const loading = ref(false)
const busy = ref(false)
const error = ref('')
const editorError = ref('')
const page = ref(1)
const pages = ref(1)
const editing = ref<HelpDocument | null>(null)
const deleting = ref<HelpDocument | null>(null)
const previewContent = ref<string | null>(null)
const previewPanel = ref<HTMLElement | null>(null)
const schemaText = ref('{}')
const form = reactive({ slug: '', title: '', category: 'quick-start', summary: '', content_markdown: '', version: 1 })
function message(e: unknown) { return e instanceof Error ? e.message : (e as { message?: string })?.message || t('admin.helpDocuments.failed') }
async function load() {
  loading.value = true
  error.value = ''
  try {
    const { data } = await apiClient.get<{ items: HelpDocument[]; pages: number }>('/admin/help-docs', { params: { page: page.value, page_size: 20 } })
    items.value = data.items
    pages.value = data.pages
  } catch (e) { error.value = message(e) } finally { loading.value = false }
}
function edit(item: HelpDocument) {
  editing.value = item
  Object.assign(form, { slug: item.slug, title: item.title, category: item.category, summary: item.summary, content_markdown: item.content_markdown, version: item.version })
  schemaText.value = JSON.stringify(item.selector_schema || {}, null, 2)
  previewContent.value = null
  editorError.value = ''
}
function create() {
  edit({ id: 0, slug: '', title: '', category: 'quick-start', summary: '', content_markdown: '', selector_schema: {}, status: 'draft', version: 1, updated_at: '' })
}
function payload() {
  const schema = JSON.parse(schemaText.value)
  const allowed = ['platforms', 'clients', 'systems', 'shells', 'protocols', 'versions']
  if (!schema || Array.isArray(schema) || typeof schema !== 'object' || Object.entries(schema).some(([key, values]) => !allowed.includes(key) || !Array.isArray(values) || values.some(v => typeof v !== 'string'))) throw new Error(t('admin.helpDocuments.invalidSchema'))
  return { ...form, selector_schema: schema }
}
async function save() {
  busy.value = true
  editorError.value = ''
  try {
    const body = payload()
    if (editing.value?.id) await apiClient.put('/admin/help-docs/' + editing.value.id, body)
    else await apiClient.post('/admin/help-docs', body)
    editing.value = null
    await load()
  } catch (e) { editorError.value = message(e) } finally { busy.value = false }
}
async function preview() {
  busy.value = true
  editorError.value = ''
  try {
    const body = payload()
    if (editing.value?.id) {
      const { data } = await apiClient.post<HelpDocument>('/admin/help-docs/' + editing.value.id + '/preview', body)
      previewContent.value = data.content_markdown
    } else previewContent.value = body.content_markdown
    await nextTick()
    previewPanel.value?.focus({ preventScroll: true })
    previewPanel.value?.scrollIntoView({ block: 'start', behavior: 'instant' })
  } catch (e) { editorError.value = message(e) } finally { busy.value = false }
}
async function transition(item: HelpDocument, action: 'publish' | 'unpublish' | 'rollback') {
  busy.value = true
  error.value = ''
  try {
    await apiClient.post('/admin/help-docs/' + item.id + '/' + action, { version: item.version })
    await load()
  } catch (e) { error.value = message(e) } finally { busy.value = false }
}
async function remove() {
  if (!deleting.value || busy.value) return
  busy.value = true
  try {
    await apiClient.delete('/admin/help-docs/' + deleting.value.id)
    deleting.value = null
    await load()
  } catch (e) { error.value = message(e) } finally { busy.value = false }
}
watch([() => form.content_markdown, schemaText], () => { previewContent.value = null })
onMounted(load)
</script>
