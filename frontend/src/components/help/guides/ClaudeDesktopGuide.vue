<template>
  <div class="client-specific-guide" data-guide="claude-desktop">
    <GuideStep id="desktop-gateway" :number="1" title="Configure Third-Party Inference" :description="t('helpCenter.desktopGateway')">
      <div class="guide-screen screen-body">
        <strong>Gateway</strong>
        <HelpSettingField v-for="field in fields" :key="field.path" :field="field" />
      </div>
    </GuideStep>
  </div>
</template>
<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import GuideStep from './GuideStep.vue'
import HelpSettingField from '../HelpSettingField.vue'
import type { ClientGuideProps } from './guideFields'

defineProps<ClientGuideProps>()
const { t } = useI18n()
</script>
