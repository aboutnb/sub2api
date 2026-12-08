<template>
  <BaseDialog :show="show" :title="t('admin.users.attributes.title')" width="wide" @close="emit('close')">
    <div class="space-y-4">
      <!-- Header with Add Button -->
      <div class="flex flex-wrap items-start justify-between gap-3">
        <p class="text-sm text-ink-muted dark:text-ink-muted">
          {{ t('admin.users.attributes.description') }}
        </p>
        <button type="button" @click="openCreateModal" class="btn btn-primary btn-sm shrink-0">
          <Icon name="plus" size="md" class="mr-2" />
          {{ t('admin.users.attributes.addAttribute') }}
        </button>
      </div>

      <!-- Loading State -->
      <div v-if="loading" role="status" class="flex items-center justify-center gap-2 py-8 text-sm text-ink-muted">
        <Icon name="refresh" size="md" class="animate-spin motion-reduce:animate-none" />
        {{ t('common.loading') }}
      </div>

      <!-- Empty State -->
      <div v-else-if="attributes.length === 0" class="py-12 text-center">
        <svg class="mx-auto h-12 w-12 text-ink-muted" fill="none" stroke="currentColor" viewBox="0 0 24 24" stroke-width="1">
          <path stroke-linecap="round" stroke-linejoin="round" d="M9.568 3H5.25A2.25 2.25 0 003 5.25v4.318c0 .597.237 1.17.659 1.591l9.581 9.581c.699.699 1.78.872 2.607.33a18.095 18.095 0 005.223-5.223c.542-.827.369-1.908-.33-2.607L11.16 3.66A2.25 2.25 0 009.568 3z" />
          <path stroke-linecap="round" stroke-linejoin="round" d="M6 6h.008v.008H6V6z" />
        </svg>
        <p class="mt-2 text-sm text-ink-muted dark:text-ink-muted">
          {{ t('admin.users.attributes.noAttributes') }}
        </p>
        <p class="text-xs text-ink-muted dark:text-ink-muted">
          {{ t('admin.users.attributes.noAttributesHint') }}
        </p>
      </div>

      <!-- Attributes List -->
      <div v-else class="attribute-list max-h-96 divide-y divide-line overflow-y-auto" tabindex="0" role="region" :aria-label="t('admin.users.attributes.title')">
        <div
          v-for="attr in attributes"
          :key="attr.id"
          class="flex items-start gap-3 py-4 first:pt-0 last:pb-0"
        >
          <!-- Attribute Info -->
          <div class="min-w-0 flex-1">
            <div class="flex flex-wrap items-center gap-x-2 gap-y-1">
              <span class="break-words font-medium text-ink-strong dark:text-white">{{ attr.name }}</span>
              <span class="break-all font-mono text-xs text-ink-muted [overflow-wrap:anywhere]">
                {{ attr.key }}
              </span>
              <span v-if="attr.required" class="badge badge-danger text-xs">
                {{ t('admin.users.attributes.required') }}
              </span>
              <span v-if="!attr.enabled" class="badge badge-gray text-xs">
                {{ t('common.disabled') }}
              </span>
            </div>
            <div class="mt-1 flex flex-wrap items-baseline gap-x-2 gap-y-1 text-xs text-ink-muted">
              <span>{{ t(`admin.users.attributes.types.${attr.type}`) }}</span>
              <span v-if="attr.description" class="break-words">{{ attr.description }}</span>
            </div>
          </div>

          <!-- Actions -->
          <div class="flex shrink-0 items-center gap-1">
            <button
              type="button"
              @click="openEditModal(attr)"
              class="btn btn-ghost btn-icon btn-sm"
              :aria-label="`${t('common.edit')} ${attr.name}`"
              :title="t('common.edit')"
            >
              <Icon name="edit" size="sm" />
            </button>
            <button
              type="button"
              @click="confirmDelete(attr)"
              class="btn btn-ghost btn-icon text-danger"
              :aria-label="`${t('common.delete')} ${attr.name}`"
              :title="t('common.delete')"
            >
              <Icon name="trash" size="sm" />
            </button>
          </div>
        </div>
      </div>
    </div>

    <template #footer>
      <div class="flex justify-end">
        <button type="button" @click="emit('close')" class="btn btn-ghost">
          {{ t('common.close') }}
        </button>
      </div>
    </template>
  </BaseDialog>

  <!-- Create/Edit Attribute Modal -->
  <BaseDialog
    :show="showEditModal"
    :title="editingAttribute ? t('admin.users.attributes.editAttribute') : t('admin.users.attributes.addAttribute')"
    width="normal"
    @close="closeEditModal"
  >
    <form id="attribute-form" @submit.prevent="handleSave" class="query-controls space-y-4">
      <!-- Key -->
      <div>
        <label for="attribute-key" class="input-label">{{ t('admin.users.attributes.key') }}</label>
        <input
          id="attribute-key"
          v-model="form.key"
          type="text"
          required
          pattern="^[a-zA-Z][a-zA-Z0-9_]*$"
          class="input font-mono"
          :placeholder="t('admin.users.attributes.keyHint')"
          :disabled="!!editingAttribute"
        />
        <p class="input-hint">{{ t('admin.users.attributes.keyHint') }}</p>
      </div>

      <!-- Name -->
      <div>
        <label for="attribute-name" class="input-label">{{ t('admin.users.attributes.name') }}</label>
        <input
          id="attribute-name"
          v-model="form.name"
          type="text"
          required
          class="input"
          :placeholder="t('admin.users.attributes.nameHint')"
        />
      </div>

      <!-- Type -->
      <div>
        <p class="input-label">{{ t('admin.users.attributes.type') }}</p>
        <Select
          :aria-label="t('admin.users.attributes.type')"
          v-model="form.type"
          :options="attributeTypes.map(type => ({ value: type, label: t(`admin.users.attributes.types.${type}`) }))"
        />
      </div>

      <!-- Options (for select/multi_select) -->
      <div v-if="form.type === 'select' || form.type === 'multi_select'" class="space-y-2">
        <p class="input-label">{{ t('admin.users.attributes.options') }}</p>
        <div v-for="(option, index) in form.options" :key="getOptionKey(option)" data-testid="attribute-option-row" class="grid grid-cols-[minmax(0,1fr)_auto] items-end gap-2 border-b border-line pb-3 sm:grid-cols-[minmax(0,1fr)_minmax(0,1fr)_auto]">
          <label class="min-w-0 text-xs text-ink-muted">
            {{ t('admin.users.attributes.optionValue') }}
          <input
            v-model="option.value"
            type="text"
            class="input mt-1 w-full min-w-0 font-mono text-sm"
            :aria-label="`${t('admin.users.attributes.optionValue')} ${index + 1}`"
            :placeholder="t('admin.users.attributes.optionValue')"
            required
          />
          </label>
          <label class="col-start-1 min-w-0 text-xs text-ink-muted sm:col-start-auto">
            {{ t('admin.users.attributes.optionLabel') }}
          <input
            v-model="option.label"
            type="text"
            class="input mt-1 w-full min-w-0 text-sm"
            :aria-label="`${t('admin.users.attributes.optionLabel')} ${index + 1}`"
            :placeholder="t('admin.users.attributes.optionLabel')"
            required
          />
          </label>
          <button
            type="button"
            @click="removeOption(index)"
            class="btn btn-ghost btn-icon col-start-2 row-start-1 sm:col-start-3 text-danger"
            :aria-label="`${t('common.delete')} ${t('admin.users.attributes.options')} ${index + 1}`"
          >
            <Icon name="x" size="sm" :stroke-width="2" />
          </button>
        </div>
        <button type="button" @click="addOption" class="btn btn-ghost btn-sm">
          <Icon name="plus" size="md" class="mr-2" />
          {{ t('admin.users.attributes.addOption') }}
        </button>
      </div>

      <!-- Description -->
      <div>
        <label for="attribute-description" class="input-label">{{ t('admin.users.attributes.fieldDescription') }}</label>
        <input
          id="attribute-description"
          v-model="form.description"
          type="text"
          class="input"
          :placeholder="t('admin.users.attributes.fieldDescriptionHint')"
        />
      </div>

      <!-- Placeholder -->
      <div>
        <label for="attribute-placeholder" class="input-label">{{ t('admin.users.attributes.placeholder') }}</label>
        <input
          id="attribute-placeholder"
          v-model="form.placeholder"
          type="text"
          class="input"
          :placeholder="t('admin.users.attributes.placeholderHint')"
        />
      </div>

      <!-- Required & Enabled -->
      <div class="grid grid-cols-1 gap-4 border-t border-line pt-3 sm:grid-cols-2">
        <div class="flex items-center justify-between gap-2">
          <label for="attribute-required" class="text-sm text-ink">{{ t('admin.users.attributes.required') }}</label>
          <Toggle id="attribute-required" v-model="form.required" :aria-label="t('admin.users.attributes.required')" />
        </div>
        <div class="flex items-center justify-between gap-2">
          <label for="attribute-enabled" class="text-sm text-ink">{{ t('admin.users.attributes.enabled') }}</label>
          <Toggle id="attribute-enabled" v-model="form.enabled" :aria-label="t('admin.users.attributes.enabled')" />
        </div>
      </div>
    </form>

    <template #footer>
      <div class="flex flex-wrap justify-end gap-3">
        <button @click="closeEditModal" type="button" class="btn btn-ghost">
          {{ t('common.cancel') }}
        </button>
        <button type="submit" form="attribute-form" :disabled="saving" class="btn btn-primary">
          <Icon v-if="saving" name="refresh" size="md" class="mr-2 animate-spin motion-reduce:animate-none" />
          {{ saving ? t('common.saving') : (editingAttribute ? t('common.update') : t('common.create')) }}
        </button>
      </div>
    </template>
  </BaseDialog>

  <!-- Delete Confirmation -->
  <ConfirmDialog
    :show="showDeleteDialog"
    :title="t('admin.users.attributes.deleteAttribute')"
    :message="t('admin.users.attributes.deleteConfirm', { name: deletingAttribute?.name })"
    :confirm-text="t('common.delete')"
    :cancel-text="t('common.cancel')"
    :danger="true"
    @confirm="handleDelete"
    @cancel="showDeleteDialog = false"
  />
</template>

<script setup lang="ts">
import { ref, reactive, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { adminAPI } from '@/api/admin'
import type { UserAttributeDefinition, UserAttributeType, UserAttributeOption } from '@/types'
import BaseDialog from '@/components/common/BaseDialog.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import Select from '@/components/common/Select.vue'
import Toggle from '@/components/common/Toggle.vue'
import { createStableObjectKeyResolver } from '@/utils/stableObjectKey'

const { t } = useI18n()
const appStore = useAppStore()

interface Props {
  show: boolean
}

interface Emits {
  (e: 'close'): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()

const attributeTypes: UserAttributeType[] = ['text', 'textarea', 'number', 'email', 'url', 'date', 'select', 'multi_select']

const loading = ref(false)
const saving = ref(false)
const attributes = ref<UserAttributeDefinition[]>([])
const showEditModal = ref(false)
const showDeleteDialog = ref(false)
const editingAttribute = ref<UserAttributeDefinition | null>(null)
const deletingAttribute = ref<UserAttributeDefinition | null>(null)
const getOptionKey = createStableObjectKeyResolver<UserAttributeOption>('user-attr-option')

const form = reactive({
  key: '',
  name: '',
  type: 'text' as UserAttributeType,
  description: '',
  placeholder: '',
  required: false,
  enabled: true,
  options: [] as UserAttributeOption[]
})

const loadAttributes = async () => {
  loading.value = true
  try {
    attributes.value = await adminAPI.userAttributes.listDefinitions()
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('admin.users.attributes.failedToLoad'))
  } finally {
    loading.value = false
  }
}

const openCreateModal = () => {
  editingAttribute.value = null
  form.key = ''
  form.name = ''
  form.type = 'text'
  form.description = ''
  form.placeholder = ''
  form.required = false
  form.enabled = true
  form.options = []
  showEditModal.value = true
}

const openEditModal = (attr: UserAttributeDefinition) => {
  editingAttribute.value = attr
  form.key = attr.key
  form.name = attr.name
  form.type = attr.type
  form.description = attr.description || ''
  form.placeholder = attr.placeholder || ''
  form.required = attr.required
  form.enabled = attr.enabled
  form.options = attr.options ? attr.options.map((opt) => ({ ...opt })) : []
  showEditModal.value = true
}

const closeEditModal = () => {
  showEditModal.value = false
  editingAttribute.value = null
}

const addOption = () => {
  form.options.push({ value: '', label: '' })
}

const removeOption = (index: number) => {
  form.options.splice(index, 1)
}

const handleSave = async () => {
  if (!form.key.trim()) {
    appStore.showError(t('admin.users.attributes.keyRequired'))
    return
  }
  if (!form.name.trim()) {
    appStore.showError(t('admin.users.attributes.nameRequired'))
    return
  }
  if ((form.type === 'select' || form.type === 'multi_select') && form.options.length === 0) {
    appStore.showError(t('admin.users.attributes.optionsRequired'))
    return
  }
  saving.value = true
  try {
    const data = {
      key: form.key,
      name: form.name,
      type: form.type,
      description: form.description,
      placeholder: form.placeholder,
      required: form.required,
      enabled: form.enabled,
      options: (form.type === 'select' || form.type === 'multi_select') ? form.options : undefined
    }

    if (editingAttribute.value) {
      await adminAPI.userAttributes.updateDefinition(editingAttribute.value.id, data)
      appStore.showSuccess(t('admin.users.attributes.updated'))
    } else {
      await adminAPI.userAttributes.createDefinition(data)
      appStore.showSuccess(t('admin.users.attributes.created'))
    }

    closeEditModal()
    loadAttributes()
  } catch (error: any) {
    const msg = editingAttribute.value
      ? t('admin.users.attributes.failedToUpdate')
      : t('admin.users.attributes.failedToCreate')
    appStore.showError(error.response?.data?.detail || msg)
  } finally {
    saving.value = false
  }
}

const confirmDelete = (attr: UserAttributeDefinition) => {
  deletingAttribute.value = attr
  showDeleteDialog.value = true
}

const handleDelete = async () => {
  if (!deletingAttribute.value) return

  try {
    await adminAPI.userAttributes.deleteDefinition(deletingAttribute.value.id)
    appStore.showSuccess(t('admin.users.attributes.deleted'))
    showDeleteDialog.value = false
    deletingAttribute.value = null
    loadAttributes()
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('admin.users.attributes.failedToDelete'))
  }
}

watch(() => props.show, (isShow) => {
  if (isShow) {
    loadAttributes()
  }
})
</script>

<style scoped>
.attribute-list:focus-visible {
  outline: 2px solid var(--av-color-action);
  outline-offset: 3px;
}
</style>
