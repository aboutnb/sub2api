<template>
  <!-- The homepage is a reviewed build-time asset. Legacy database HTML is intentionally ignored. -->
  <div data-testid="fixed-home" v-html="renderedHomeContent"></div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import fixedHomeTemplate from '../../../aivoza-home-pixel.html?raw'

import { useThemeMode } from '@/composables/useThemeMode'
import { useAppStore } from '@/stores/app'
import { resolveBrandLogo } from '@/utils/branding'

const appStore = useAppStore()
const { isDark } = useThemeMode()

const siteLogo = computed(() =>
  resolveBrandLogo(appStore.cachedPublicSettings?.site_logo || appStore.siteLogo, isDark.value)
)

function escapeHtmlAttribute(value: string): string {
  const entities: Record<string, string> = {
    '&': '&amp;',
    '<': '&lt;',
    '>': '&gt;',
    '"': '&quot;',
    "'": '&#39;',
  }
  return value.replace(/[&<>"']/g, (character) => entities[character])
}

const defaultPolicyLinks = [
  { id: 'terms', title: '服务条款' },
  { id: 'usage-policy', title: '可接受使用政策' },
  { id: 'supported-regions', title: '服务地区说明' },
  { id: 'service-specific-terms', title: '服务特定条款' },
  { id: 'privacy', title: '隐私政策' },
  { id: 'refund', title: '退款政策' },
  { id: 'dpa', title: '数据处理协议' },
  { id: 'compliance', title: '合规与业务说明' },
]

const clientRows = [
  [
    ['Claude Code', 'claudecode-color.svg'], ['Codex', 'codex-color.svg'],
    ['DeepSeek Harness', 'deepseek-color.svg'], ['pi', 'pi.svg'],
    ['Gemini CLI', 'geminicli-color.svg'], ['OpenCode', 'opencode.svg'],
    ['Claude Desktop', 'claudecode-color.svg'],
  ],
  [
    ['Cursor', 'cursor.svg'], ['Cline', 'cline.svg'], ['Roo Code', 'roocode.svg'],
    ['Cherry Studio', 'cherrystudio-color.svg'], ['OpenClaw', 'openclaw-color.svg'],
    ['TRAE', 'trae-color.svg'], ['WorkBuddy', 'workbuddy.svg'],
  ],
]

const clientRowsHtml = clientRows.map((clients, index) => {
  // Each group exceeds the widest homepage viewport; identical copies keep the seam exact.
  const items = [...clients, ...clients, ...clients].map(([name, asset], itemIndex) =>
    `<li${itemIndex >= clients.length ? ' aria-hidden="true"' : ''}><img src="/client-logos/${asset}" alt="" width="22" height="22"><span>${name}</span></li>`
  ).join('')
  return `
  <div class="av-client-row" role="region" aria-label="${index === 0 ? '编程 Agent 与命令行工具' : '编辑器与桌面客户端'}，可横向滚动" tabindex="0">
    <div class="av-client-track">
      <ul class="av-client-list">${items}</ul>
      <ul class="av-client-list av-client-duplicate" aria-hidden="true">${items}</ul>
    </div>
  </div>`
}).join('')

const renderedHomeContent = computed(() => {
  const documents = appStore.cachedPublicSettings?.login_agreement_documents ?? defaultPolicyLinks
  const policyLinks = documents.map((document) =>
    `<li><a href="/legal/${escapeHtmlAttribute(encodeURIComponent(document.id))}">${escapeHtmlAttribute(document.title)}</a></li>`
  ).join('')

  // Replace in one pass so configured values cannot introduce template placeholders.
  const replacements: Record<string, string> = {
    SITE_LOGO: escapeHtmlAttribute(siteLogo.value),
    POLICY_LINKS: policyLinks,
    CLIENT_ROWS: clientRowsHtml,
  }
  return fixedHomeTemplate.replace(/\{\{(SITE_LOGO|POLICY_LINKS|CLIENT_ROWS)\}\}/g,
    (_, key: string) => replacements[key] ?? '')
})
</script>
