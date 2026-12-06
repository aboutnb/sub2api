<template>
  <div>
    <button v-if="!hideTrigger" type="button" class="btn btn-ghost btn-icon relative text-ink" :aria-label="t('announcements.title')" :aria-expanded="isModalOpen" @click="openModal">
      <Icon name="bell" size="md" />
      <span v-if="unreadCount > 0" class="notice-trigger-dot" aria-hidden="true"></span>
    </button>
    <Teleport to="body">
      <Transition name="notice-drawer">
        <div v-if="isModalOpen" class="notice-overlay" :style="listDialog.zIndexStyle.value"
          :aria-labelledby="selectedAnnouncement ? detailTitleId : listTitleId"
          :aria-hidden="listDialog.isTopmost.value ? undefined : 'true'"
          :inert="listDialog.isTopmost.value ? undefined : true"
          role="dialog" aria-modal="true" @click.self="listDialog.handleBackdropClick">
          <section ref="listDialogRef" class="notice-panel" tabindex="-1">
            <header class="notice-header">
              <div>
                <button v-if="selectedAnnouncement" class="btn btn-ghost" type="button" @click="closeDetail">
                  <Icon name="arrowLeft" size="sm" />{{ t('common.back') }}
                </button>
                <h2 v-else :id="listTitleId">{{ t('announcements.title') }}</h2>
                <p v-if="!selectedAnnouncement">{{ t('announcements.latestFirst') }}</p>
              </div>
              <button class="btn btn-ghost btn-icon" type="button" :aria-label="t('common.close')" @click="closeModal"><Icon name="x" size="md" /></button>
            </header>

            <div v-show="!selectedAnnouncement" class="notice-scroll">
              <div v-if="unreadCount > 0" class="notice-list-actions">
                <span>{{ t('announcements.newCount', { count: unreadCount }) }}</span>
                <button type="button" class="btn btn-ghost" :disabled="loading" @click="markAllAsRead">{{ t('announcements.markAllRead') }}</button>
              </div>
              <div v-if="loading" class="notice-empty" role="status">{{ t('common.loading') }}</div>
              <ol v-else-if="chronologicalAnnouncements.length" class="notice-timeline">
                <li v-for="item in chronologicalAnnouncements" :key="item.id" class="notice-entry" :class="{ 'is-unread': !item.read_at }">
                  <time :datetime="item.created_at">{{ formatDate(item.created_at) }}</time>
                  <button type="button" class="group relative notice-card" @click="openDetail(item, $event)">
                    <span class="notice-status">{{ item.read_at ? t('announcements.read') : t('announcements.unread') }}</span>
                    <h3>{{ item.title }}</h3>
                    <p class="notice-excerpt">{{ preview(item.content) }}</p>
                    <span class="notice-read-more">{{ t('announcements.viewFull') }} <Icon name="arrowRight" size="sm" /></span>
                  </button>
                </li>
              </ol>
              <div v-else class="notice-empty">
                <Icon name="inbox" size="xl" />
                <h3>{{ t('announcements.empty') }}</h3>
                <p>{{ t('announcements.emptyDescription') }}</p>
              </div>
            </div>

            <article v-if="selectedAnnouncement" class="notice-scroll notice-detail">
              <time :datetime="selectedAnnouncement.created_at">{{ formatDate(selectedAnnouncement.created_at) }}</time>
              <h2 :id="detailTitleId" ref="detailHeadingRef" tabindex="-1">{{ selectedAnnouncement.title }}</h2>
              <div class="markdown-body prose max-w-none dark:prose-invert" v-html="renderMarkdown(selectedAnnouncement.content)"></div>
              <footer>
                <span>{{ selectedAnnouncement.read_at ? t('announcements.readStatus') : t('announcements.markReadHint') }}</span>
                <button v-if="!selectedAnnouncement.read_at" type="button" class="btn btn-secondary" @click="markAsReadAndClose(selectedAnnouncement.id)">{{ t('announcements.markRead') }}</button>
              </footer>
            </article>
          </section>
        </div>
      </Transition>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, getCurrentInstance, nextTick } from 'vue'
import { useI18n } from 'vue-i18n'
import { storeToRefs } from 'pinia'
import { marked } from 'marked'
import DOMPurify from 'dompurify'
import { useAppStore } from '@/stores/app'
import { useAnnouncementStore } from '@/stores/announcements'
import type { UserAnnouncement } from '@/types'
import Icon from '@/components/icons/Icon.vue'
import { useManagedDialog } from '@/components/common/dialogStack'
import '@/styles/announcement-markdown.css'

const { t, locale } = useI18n()
const { hideTrigger = false } = defineProps<{ hideTrigger?: boolean }>()
const appStore = useAppStore()
const announcementStore = useAnnouncementStore()
const { announcements, loading } = storeToRefs(announcementStore)
const chronologicalAnnouncements = computed(() => [...announcements.value].sort((a, b) => Date.parse(b.created_at) - Date.parse(a.created_at)))
const unreadCount = computed(() => announcementStore.unreadCount)
const isModalOpen = ref(false)
const selectedAnnouncement = ref<UserAnnouncement | null>(null)
const listDialogRef = ref<HTMLElement | null>(null)
const detailHeadingRef = ref<HTMLElement | null>(null)
let selectedRow: HTMLElement | null = null
const componentUid = getCurrentInstance()?.uid ?? 0
const listTitleId = `announcement-list-title-${componentUid}`
const detailTitleId = `announcement-detail-title-${componentUid}`

function renderMarkdown(content: string): string {
  return DOMPurify.sanitize(marked.parse(content || '', { breaks: true, gfm: true }) as string)
}
function preview(content: string): string {
  const element = document.createElement('div')
  element.innerHTML = renderMarkdown(content)
  return (element.textContent || '').replace(/\s+/g, ' ').trim()
}
function formatDate(value: string): string {
  return new Date(value).toLocaleString(locale?.value || 'zh-CN', {
    year: 'numeric', month: 'long', day: 'numeric', hour: '2-digit', minute: '2-digit', hour12: false,
  })
}
function openModal() {
  isModalOpen.value = true
  void announcementStore.fetchAnnouncements(true)
}
defineExpose({ openModal })
function closeModal() {
  isModalOpen.value = false
  selectedAnnouncement.value = null
  selectedRow = null
}
async function openDetail(announcement: UserAnnouncement, event: MouseEvent) {
  selectedRow = event.currentTarget as HTMLElement
  selectedAnnouncement.value = announcement
  if (!announcement.read_at) void markAsRead(announcement.id)
  await nextTick()
  detailHeadingRef.value?.focus()
}
async function closeDetail() {
  selectedAnnouncement.value = null
  await nextTick()
  selectedRow?.focus({ preventScroll: true })
}
async function markAsRead(id: number) {
  try {
    const marked = await announcementStore.markAsRead(id)
    if (!marked) {
      if (!announcements.value.some(a => a.id === id)) {
        if (selectedAnnouncement.value?.id === id) await closeDetail()
        appStore.showError(t('announcements.unavailable'))
      } else {
        appStore.showError(t('announcements.markReadFailed'))
      }
    }
    return marked
  } catch (err: any) {
    appStore.showError(err?.message || t('common.unknownError'))
    return false
  }
}
async function markAsReadAndClose(id: number) {
  if (!await markAsRead(id)) return
  appStore.showSuccess(t('announcements.markedAsRead'))
  closeDetail()
}
async function markAllAsRead() {
  try {
    await announcementStore.markAllAsRead()
    appStore.showSuccess(t('announcements.allMarkedAsRead'))
  } catch (err: any) {
    appStore.showError(err?.message || t('common.unknownError'))
  }
}
const listDialog = useManagedDialog({
  open: isModalOpen, dialogRef: listDialogRef,
  onClose: () => { if (selectedAnnouncement.value) void closeDetail(); else closeModal() },
  closeOnClickOutside: true, name: listTitleId,
})
</script>

<style scoped>
.notice-trigger-dot { position:absolute; top:8px; right:8px; width:6px; height:6px; border-radius:50%; background:var(--av-color-brand-primary); }
.notice-overlay { position:fixed; inset:0; display:flex; justify-content:flex-end; background:rgb(48 24 36 / .18); }
.notice-panel { width:min(560px,100%); height:100dvh; display:flex; flex-direction:column; background:var(--av-color-bg-surface); color:var(--av-color-text-default); border:0; outline:none; box-shadow:-12px 0 48px rgb(48 24 36 / .06); }
.notice-header { display:flex; align-items:flex-start; justify-content:space-between; gap:20px; padding:32px 32px 24px; flex-shrink:0; }
.notice-header h2 { font-size:30px; font-weight:600; letter-spacing:.02em; color:var(--av-color-text-strong); }
.notice-header p { margin-top:10px; font-size:14px; color:var(--av-color-text-muted); }
.notice-scroll { flex:1; min-height:0; overflow-y:auto; overscroll-behavior:contain; padding:0 32px 32px; scrollbar-width:thin; scrollbar-color:var(--av-color-border-default) transparent; }
.notice-list-actions { display:flex; justify-content:space-between; gap:12px; font-size:12px; color:var(--av-color-text-muted); margin-bottom:24px; }
.notice-timeline { list-style:none; margin:0; padding:0 0 0 18px; }
.notice-entry { position:relative; border-left:1px solid var(--av-color-border-default); padding:0 0 32px 28px; }
.notice-entry:last-child { border-color:transparent; padding-bottom:0; }
.notice-entry::before { content:''; position:absolute; width:10px; height:10px; border-radius:50%; left:-5.5px; top:6px; background:var(--av-color-border-strong); }
.notice-entry.is-unread::before { background:var(--av-color-brand-primary); box-shadow:0 0 0 5px var(--av-color-bg-surface-muted); }
.notice-entry time,.notice-detail time { display:block; font-size:14px; color:var(--av-color-text-muted); margin-bottom:16px; line-height:1.6; }
.notice-card { display:block; width:100%; text-align:left; padding:24px; border:0; border-radius:14px; background:var(--av-color-bg-surface-muted); transition:background-color .18s; }
.notice-entry.is-unread .notice-card { background:var(--av-color-brand-primary-soft); }
.notice-card:hover { background:color-mix(in srgb,var(--av-color-brand-primary) 12%,var(--av-color-bg-surface)); }
.notice-status { font-size:12px; color:var(--av-color-brand-primary); }
.notice-card h3 { margin:12px 0 16px; color:var(--av-color-text-strong); font-size:19px; line-height:1.5; font-weight:600; overflow-wrap:anywhere; }
.notice-excerpt { font-size:15px; line-height:1.9; display:-webkit-box; -webkit-box-orient:vertical; -webkit-line-clamp:3; overflow:hidden; overflow-wrap:anywhere; }
.notice-read-more { display:flex; gap:8px; align-items:center; margin-top:20px; color:var(--av-color-brand-primary); font-size:14px; }
.notice-detail h2 { font-size:26px; line-height:1.5; font-weight:600; margin-bottom:28px; overflow-wrap:anywhere; }
.notice-detail .markdown-body { font-size:16px; line-height:1.9; }
.notice-detail footer { display:flex; flex-wrap:wrap; align-items:center; gap:12px; margin-top:32px; padding-top:20px; border-top:1px solid var(--av-color-border-default); font-size:12px; color:var(--av-color-text-muted); }
.notice-empty { display:flex; flex-direction:column; align-items:center; gap:16px; padding-block:64px; text-align:center; color:var(--av-color-text-muted); }
.notice-card:focus-visible { outline:2px solid var(--av-color-focus-ring); outline-offset:3px; }
.notice-drawer-enter-active,.notice-drawer-leave-active { transition:background-color .26s ease; }
.notice-drawer-enter-active .notice-panel,.notice-drawer-leave-active .notice-panel { transition:transform .26s cubic-bezier(.22,1,.36,1); }
.notice-drawer-enter-from,.notice-drawer-leave-to { background:transparent; }
.notice-drawer-enter-from .notice-panel,.notice-drawer-leave-to .notice-panel { transform:translateX(100%); }
@media(max-width:640px) {
  .notice-header { padding:24px 20px 20px; }
  .notice-scroll { padding:0 20px 24px; }
  .notice-header h2 { font-size:26px; }
  .notice-entry { padding-left:20px; }
  .notice-card { padding:20px; }
}
@media(prefers-reduced-motion:reduce) {
  .notice-drawer-enter-active,.notice-drawer-leave-active,.notice-drawer-enter-active .notice-panel,.notice-drawer-leave-active .notice-panel { transition:none; }
}
</style>
