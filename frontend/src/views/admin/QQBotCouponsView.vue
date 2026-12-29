<template>
  <QQWorkspace>
    <div class="mx-auto min-w-0 space-y-5">
      <nav :aria-label="t('nav.breadcrumb')" class="flex flex-wrap items-center gap-2 text-sm text-ink-muted">
        <RouterLink to="/admin/qqbot/overview" class="hover:underline">{{ t('nav.qqCommunity') }}</RouterLink>
        <span aria-hidden="true">/</span>
        <span aria-current="page">{{ t('coupon.adminTitle') }}</span>
      </nav>
      <div class="qq-block"><PaymentCouponsPanel /></div>
    </div>
  </QQWorkspace>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import QQWorkspace from '@/components/admin/qqbot/QQWorkspace.vue'
import PaymentCouponsPanel from '@/components/admin/PaymentCouponsPanel.vue'

const { t } = useI18n()
</script>
