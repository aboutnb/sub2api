<template>
  <div
    :class="[
      'group relative border-b border-line py-3 last:border-b-0',
      !enabled && 'text-ink-muted',
    ]"
    :title="!enabled ? t('admin.settings.payment.typeDisabled') + ' — ' + t('admin.settings.payment.enableTypesFirst') : undefined"
  >
    <fieldset :disabled="!enabled" :aria-label="provider.name" class="flex min-w-0 flex-col gap-3 border-0 p-0 xl:flex-row xl:items-center xl:justify-between">
      <!-- Left: icon + name + key badge + type badges -->
      <div class="flex min-w-0 flex-wrap items-center gap-x-3 gap-y-2">
        <div :class="[
          'shrink-0 py-1.5',
        ]">
          <Icon
            name="server"
            size="sm"
            :class="provider.enabled && enabled ? 'text-green-600 dark:text-green-400' : 'text-ink-muted'"
          />
        </div>
        <span class="break-all text-sm font-medium text-ink-strong dark:text-white">{{ provider.name }}</span>
        <span class="text-xs text-ink-muted dark:text-ink-muted">{{ keyLabel }}</span>
        <span v-if="provider.payment_mode" class="text-xs text-ink-muted dark:text-ink-muted">· {{ modeLabel }}</span>
        <span v-if="enabled && availableTypes.length" class="text-xs text-ink-muted dark:text-ink">|</span>
        <div v-if="enabled" class="flex flex-wrap items-center gap-1" role="group" :aria-label="t('admin.settings.payment.supportedTypes')">
          <button
            v-for="pt in availableTypes"
            :key="pt.value"
            type="button"
            @click="emit('toggleType', pt.value)"
            :aria-pressed="isSelected(pt.value)"
            class="btn btn-ghost"
          >{{ pt.label }}</button>
        </div>
      </div>

      <!-- Right: toggles + actions -->
      <div class="flex flex-wrap items-center gap-x-4 gap-y-2">
        <ToggleSwitch :label="t('common.enabled')" :checked="provider.enabled" @toggle="emit('toggleField', 'enabled')" />
        <ToggleSwitch :label="t('admin.settings.payment.refundEnabled')" :checked="provider.refund_enabled" @toggle="emit('toggleField', 'refund_enabled')" />
        <ToggleSwitch v-if="provider.refund_enabled" :label="t('admin.settings.payment.allowUserRefund')" :checked="provider.allow_user_refund" @toggle="emit('toggleField', 'allow_user_refund')" />
        <div class="flex items-center gap-1">
          <button type="button" @click="emit('edit')" class="btn btn-ghost btn-sm gap-1.5" :aria-label="`${t('common.edit')} ${provider.name}`">
            <Icon name="edit" size="sm" />
            <span class="text-xs">{{ t('common.edit') }}</span>
          </button>
          <button type="button" @click="emit('delete')" class="btn btn-ghost btn-sm gap-1.5 text-red-600 dark:text-red-400" :aria-label="`${t('common.delete')} ${provider.name}`">
            <Icon name="trash" size="sm" />
            <span class="text-xs">{{ t('common.delete') }}</span>
          </button>
        </div>
      </div>
    </fieldset>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import ToggleSwitch from './ToggleSwitch.vue'
import type { ProviderInstance } from '@/types/payment'
import type { TypeOption } from './providerConfig'
import { PAYMENT_MODE_QRCODE, PAYMENT_MODE_POPUP, PAYMENT_MODE_REDIRECT } from './providerConfig'

const PROVIDER_KEY_LABELS: Record<string, string> = {
  easypay: 'admin.settings.payment.providerEasypay',
  alipay: 'admin.settings.payment.providerAlipay',
  wxpay: 'admin.settings.payment.providerWxpay',
  stripe: 'admin.settings.payment.providerStripe',
  airwallex: 'admin.settings.payment.providerAirwallex',
}

const props = defineProps<{
  provider: ProviderInstance
  enabled: boolean
  availableTypes: TypeOption[]
}>()

const emit = defineEmits<{
  toggleField: [field: 'enabled' | 'refund_enabled' | 'allow_user_refund']
  toggleType: [type: string]
  edit: []
  delete: []
}>()

const { t } = useI18n()

const keyLabel = computed(() => t(PROVIDER_KEY_LABELS[props.provider.provider_key] || props.provider.provider_key))

const modeLabel = computed(() => {
  if (props.provider.payment_mode === PAYMENT_MODE_QRCODE) return t('admin.settings.payment.modeQRCode')
  if (props.provider.payment_mode === PAYMENT_MODE_POPUP) return t('admin.settings.payment.modePopup')
  if (props.provider.payment_mode === PAYMENT_MODE_REDIRECT) return t('admin.settings.payment.modeRedirect')
  return ''
})

function isSelected(type: string): boolean {
  return Array.isArray(props.provider.supported_types) && props.provider.supported_types.includes(type)
}
</script>
