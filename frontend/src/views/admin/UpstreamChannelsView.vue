<template><AppLayout><div class="space-y-4"><UpstreamChannelManager expanded /><a class="btn btn-secondary" href="/admin/accounts">{{ t('upstreamEntities.accountManagement') }}</a></div></AppLayout></template>
<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import UpstreamChannelManager from '@/components/admin/operations/UpstreamChannelManager.vue'
const { t } = useI18n()
</script>
