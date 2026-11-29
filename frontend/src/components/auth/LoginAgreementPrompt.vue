<template>
  <div
    v-if="mode === 'checkbox' && documents.length > 0"
    class="px-0.5"
  >
    <div class="flex items-start gap-2">
      <input
        id="login-agreement-consent"
        type="checkbox"
        :checked="accepted"
        class="mt-[2px] h-4 w-4 flex-shrink-0 rounded border-line-strong text-primary-600 focus:ring-primary-500 dark:border-line-strong dark:bg-canvas"
        @change="handleCheckboxChange"
      />
      <div class="min-w-0 flex-1">
        <p class="text-[13px] leading-5 text-ink dark:text-ink">
          <label
            for="login-agreement-consent"
            class="cursor-pointer text-ink dark:text-ink-strong"
          >
            {{ t('legal.loginAgreementPrompt.checkboxPrefix') }}
          </label>
          <template v-for="(doc, index) in documents" :key="doc.id || doc.title">
            <RouterLink
              :to="documentRoute(doc)"
              target="_blank"
              rel="noopener noreferrer"
              class="font-medium text-primary-600 underline-offset-4 transition hover:text-primary-700 hover:underline dark:text-primary-300 dark:hover:text-primary-200"
            >
              {{ doc.title }}
            </RouterLink>
            <span v-if="index < documents.length - 1">{{ t('legal.loginAgreementPrompt.documentSeparator') }}</span>
          </template>
        </p>
      </div>
    </div>
  </div>

  <div
    v-else-if="!accepted && documents.length > 0"
    class="py-3 text-sm text-ink"
  >
    <div class="flex flex-wrap items-start gap-3">
      <Icon name="shield" size="sm" class="mt-0.5 flex-shrink-0 text-primary-600 dark:text-primary-300" />
      <div class="min-w-0 flex-1">
        <p class="font-medium">{{ t('legal.loginAgreementPrompt.noticeTitle') }}</p>
        <p class="mt-1 text-primary-700 dark:text-primary-200/80">
          {{ t('legal.loginAgreementPrompt.noticeDescription') }}
        </p>
      </div>
      <button
        type="button"
        class="btn btn-secondary btn-sm shrink-0"
        @click="emit('open')"
      >
        {{ t('legal.loginAgreementPrompt.viewTerms') }}
      </button>
    </div>
  </div>

  <Teleport to="body">
    <Transition name="agreement-fade">
      <div
        v-if="dialogVisible"
        class="fixed inset-0 z-[140] flex items-center justify-center overflow-y-auto bg-black/50 p-4"
        :style="agreementDialog.zIndexStyle.value"
        :aria-labelledby="dialogTitleId"
        :aria-describedby="dialogDescriptionId"
        :aria-hidden="agreementDialog.isTopmost.value ? undefined : 'true'"
        :inert="agreementDialog.isTopmost.value ? undefined : true"
        role="dialog"
        aria-modal="true"
      >
        <div
          ref="agreementDialogRef"
          class="flex max-h-[calc(100dvh-2rem)] w-full max-w-[600px] flex-col overflow-hidden rounded-xl border border-line bg-surface"
          tabindex="-1"
          @click.stop
        >
          <div class="shrink-0 px-5 pb-4 pt-5 sm:px-6 sm:pt-6">
            <div class="flex items-start gap-4">
              <span class="flex h-7 w-7 shrink-0 items-center justify-center text-primary-600 dark:text-primary-300">
                <Icon name="shield" size="md" />
              </span>
              <div class="min-w-0 flex-1">
                <div class="flex flex-wrap items-center gap-2">
                  <h2 :id="dialogTitleId" class="text-lg font-semibold text-ink-strong">
                    {{ t('legal.loginAgreementPrompt.dialogTitle') }}
                  </h2>
                  <span
                    v-if="updatedAt"
                    class="text-xs text-ink-muted"
                  >
                    {{ updatedAt }}
                  </span>
                </div>
                <p :id="dialogDescriptionId" class="mt-2 text-sm leading-6 text-ink dark:text-ink">
                  {{
                    t('legal.loginAgreementPrompt.dialogDescription', {
                      date: updatedAt || t('legal.loginAgreementPrompt.recently'),
                    })
                  }}
                </p>
              </div>
            </div>
          </div>

          <div class="min-h-0 flex-1 overflow-y-auto overscroll-contain px-5 py-2 sm:px-6">
            <div class="mb-3 flex items-center justify-between gap-3">
              <p class="text-sm font-semibold text-ink-strong dark:text-white">{{ t('legal.loginAgreementPrompt.relatedDocuments') }}</p>
            </div>
            <div class="divide-y divide-line">
              <RouterLink
                v-for="(doc, index) in documents"
                :key="doc.id || doc.title"
                :to="documentRoute(doc)"
                target="_blank"
                rel="noopener noreferrer"
                class="group flex min-h-14 w-full items-center gap-3 px-2 py-3 text-left transition-colors hover:bg-surface-muted focus-visible:outline focus-visible:outline-2 focus-visible:outline-primary-500 focus-visible:-outline-offset-2"
              >
                <span class="flex h-6 w-6 shrink-0 items-center justify-center text-ink-muted group-hover:text-primary-600">
                  <Icon :name="documentIcon(index, doc.title)" size="sm" />
                </span>
                <span class="min-w-0 flex-1">
                  <span class="block break-words text-sm font-medium text-ink-strong [overflow-wrap:anywhere]">{{ doc.title }}</span>
                </span>
                <span class="flex h-6 w-6 shrink-0 items-center justify-center text-ink-muted group-hover:text-primary-600">
                  <Icon name="externalLink" size="sm" />
                </span>
              </RouterLink>
            </div>
          </div>

          <div class="shrink-0 px-5 py-4 sm:px-6">
            <div class="grid grid-cols-2 gap-3">
              <button
                type="button"
                class="btn btn-secondary"
                @click="emit('reject')"
              >
                {{ t('legal.loginAgreementPrompt.reject') }}
              </button>
              <button
                type="button"
                class="btn btn-primary"
                @click="emit('accept')"
              >
                {{ t('legal.loginAgreementPrompt.accept') }}
              </button>
            </div>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, getCurrentInstance, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { useManagedDialog } from '@/components/common/dialogStack'
import type { LoginAgreementDocument } from '@/types'

const { t } = useI18n()

const props = withDefaults(defineProps<{
  accepted: boolean
  documents: LoginAgreementDocument[]
  mode: 'modal' | 'checkbox' | string
  updatedAt?: string
  visible: boolean
}>(), {
  updatedAt: ''
})

const emit = defineEmits<{
  accept: []
  reject: []
  open: []
}>()

const dialogVisible = computed(() => props.visible && documents.value.length > 0)
const documents = computed(() => props.documents.filter((doc) => doc.title.trim()))
const updatedAt = computed(() => props.updatedAt || '')
const accepted = computed(() => props.accepted)
const mode = computed(() => props.mode === 'checkbox' ? 'checkbox' : 'modal')
const agreementDialogRef = ref<HTMLElement | null>(null)
const componentUid = getCurrentInstance()?.uid ?? 0
const dialogTitleId = `login-agreement-title-${componentUid}`
const dialogDescriptionId = `login-agreement-description-${componentUid}`

const agreementDialog = useManagedDialog({
  open: dialogVisible,
  dialogRef: agreementDialogRef,
  onClose: () => emit('reject'),
  name: dialogTitleId,
})

function documentRoute(doc: LoginAgreementDocument) {
  return {
    name: 'LegalDocument',
    params: {
      documentId: doc.id || doc.title,
    },
  }
}

function handleCheckboxChange(event: Event): void {
  const checked = (event.target as HTMLInputElement).checked
  if (checked) {
    emit('accept')
  } else {
    emit('reject')
  }
}

function documentIcon(index: number, title: string): 'document' | 'shield' | 'globe' | 'cog' {
  const normalizedTitle = title.toLowerCase()
  if (
    normalizedTitle.includes('policy') ||
    normalizedTitle.includes('privacy') ||
    title.includes('政策') ||
    title.includes('隐私')
  ) {
    return 'shield'
  }
  if (
    normalizedTitle.includes('country') ||
    normalizedTitle.includes('region') ||
    title.includes('国家') ||
    title.includes('地区')
  ) {
    return 'globe'
  }
  if (index === 3) {
    return 'cog'
  }
  return 'document'
}
</script>

<style scoped>
.agreement-fade-enter-active,
.agreement-fade-leave-active {
  transition: opacity 0.18s ease;
}

.agreement-fade-enter-from,
.agreement-fade-leave-to {
  opacity: 0;
}

.agreement-fade-enter-active > div,
.agreement-fade-leave-active > div {
  transition: transform 0.18s ease, opacity 0.18s ease;
}

.agreement-fade-enter-from > div,
.agreement-fade-leave-to > div {
  opacity: 0;
  transform: translateY(8px) scale(0.98);
}

@media (prefers-reduced-motion: reduce) {
  .agreement-fade-enter-active,
  .agreement-fade-leave-active,
  .agreement-fade-enter-active > div,
  .agreement-fade-leave-active > div {
    transition-duration: 1ms;
  }

  .agreement-fade-enter-from > div,
  .agreement-fade-leave-to > div {
    transform: none;
  }
}
</style>
