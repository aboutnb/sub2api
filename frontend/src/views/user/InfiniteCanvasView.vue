<template>
  <AppLayout>
    <div v-if="sessionChanged" role="status" class="card flex min-h-80 flex-col items-center justify-center gap-4 p-6">
      <p>{{ t('imageStudio.sessionChanged') }}</p>
      <button class="btn btn-primary" @click="reload">{{ t('imageStudio.reload') }}</button>
    </div>
    <iframe v-else-if="ready && auth.user && auth.token" :key="auth.user.id" :name="`aivoza-canvas-${auth.user.id}`" src="/infinite-canvas-app/#/canvas" :title="t('nav.infiniteCanvas')" class="block w-full rounded-xl border border-gray-200 dark:border-gray-700" style="height: max(0px, calc(100dvh - var(--rose-header-height, 65px) - var(--rose-main-vertical-space, 64px)))" />
  </AppLayout>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import { useAuthStore } from '@/stores/auth'
import { storedUserID } from '@/utils/storedSession'

const auth = useAuthStore()
const { t } = useI18n()
const ready = ref(false)
const sessionChanged = ref(false)
const reload = () => window.location.reload()
let controller = new AbortController()
watch([() => auth.user?.id, () => Boolean(auth.token)], () => {
  controller.abort()
  controller = new AbortController()
}, { flush: 'sync' })
type CanvasHost = Window & { aivozaCanvasRequest?: (request: Request, userID: number) => Promise<Response> }
const host = window as CanvasHost
function checkStoredSession() {
  if (storedUserID() === auth.user?.id) return true
  controller.abort()
  sessionChanged.value = true
  return false
}
function onStorage(event: StorageEvent) {
  if (event.key === null || event.key === 'auth_user' || event.key === 'auth_token') checkStoredSession()
}
onMounted(() => {
  window.addEventListener('storage', onStorage)
  host.aivozaCanvasRequest = async (request, userID) => {
    const url = new URL(request.url)
    if (sessionChanged.value || !auth.token || auth.user?.id !== userID || url.origin !== location.origin || !url.pathname.startsWith('/api/v1/infinite-canvas/') || !checkStoredSession()) throw new Error('Canvas session changed')
    const headers = new Headers(request.headers)
    headers.set('Authorization', `Bearer ${localStorage.getItem('auth_token')}`)
    return fetch(request, { headers, signal: AbortSignal.any([request.signal, controller.signal]) })
  }
  ready.value = true
})
onBeforeUnmount(() => {
  controller.abort()
  delete host.aivozaCanvasRequest
  window.removeEventListener('storage', onStorage)
})
</script>
