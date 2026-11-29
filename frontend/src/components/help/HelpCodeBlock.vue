<template>
  <div class="help-code">
    <div class="help-code-bar">
      <span class="terminal-lights" aria-hidden="true"><i /><i /><i /></span>
      <span class="terminal-title">{{ displayLabel || 'Terminal' }}</span>
      <button type="button" class="btn btn-ghost btn-sm" :aria-label="copyLabel" @click="copyToClipboard(content, t('helpCenter.copied'))">{{ t('helpCenter.copyConfig') }}</button>
    </div>
    <pre class="shiki github-light-default github-dark-default" translate="no" tabindex="0" role="region" :aria-label="displayLabel || t('helpCenter.generatedConfig')"><code class="shiki" v-html="highlighted" /></pre>
  </div>
</template>
<script setup lang="ts">
import { computed, onUnmounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useClipboard } from '@/composables/useClipboard'
import { highlightGithubCode, onGithubHighlighter } from '@/utils/githubCode'

const props = defineProps<{ content: string; label?: string; language?: string }>()
const { t } = useI18n()
const { copyToClipboard } = useClipboard()
const displayLabel = computed(() => {
  const label = props.label?.trim()
  return label && label !== 'code' ? label : ''
})
const copyLabel = computed(() => displayLabel.value ? `${t('helpCenter.copyConfig')} ${displayLabel.value}` : t('helpCenter.copyConfig'))
const revision = ref(0)
const stop = onGithubHighlighter(() => {
  revision.value += 1
})
onUnmounted(stop)
const highlighted = computed(() => {
  void revision.value
  return highlightGithubCode(props.content, props.language || props.label)
})
</script>
<style scoped>
.help-code {
  min-width: 0;
  overflow: hidden;
  margin: 1rem 0;
  border-radius: 12px;
  background: var(--gh-bg);
  color: var(--gh-fg);
  font-family: ui-monospace, SFMono-Regular, "SF Mono", Menlo, Consolas, "Liberation Mono", monospace;
}
.help-code-bar {
  display: grid;
  grid-template-columns: 60px minmax(0, 1fr) auto;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  min-height: 2.5rem;
  padding: 0.4rem 0.75rem;
  border-bottom: 1px solid var(--gh-line);
  background: var(--gh-bar);
  color: var(--gh-muted);
  font-size: 12px;
  line-height: 1.4;
}
.help-code-bar span { min-width: 0; overflow-wrap: anywhere; }
.terminal-title { text-align: center; font-family: inherit; }
.terminal-lights { display: flex; gap: 7px; }
.terminal-lights i { width: 11px; height: 11px; border-radius: 50%; background: #ff5f57; }
.terminal-lights i:nth-child(2) { background: #febc2e; }
.terminal-lights i:nth-child(3) { background: #28c840; }
.help-code-bar button {
  flex-shrink: 0;
  color: var(--gh-fg);
}
.help-code-bar .btn:hover:not(:disabled) { background: #3c3c43; color: #ffffff; }
pre:focus-visible { outline: 2px solid var(--av-color-brand-primary); outline-offset: -2px; }
pre {
  margin: 0;
  padding: 16px;
  overflow-x: auto;
  background: var(--gh-bg);
  color: var(--gh-fg);
  font-size: 13px;
  line-height: 1.7;
  tab-size: 2;
}
code { font-family: inherit; }
@media (pointer: coarse) {
  .help-code-bar button { min-height: 2.75rem; min-width: 2.75rem; }
}
</style>

<style>
.help-code {
  --gh-bg: #202024;
  --gh-fg: #e6edf3;
  --gh-bar: #2c2c30;
  --gh-muted: #c4c4cb;
  --gh-line: #3c3c43;
  --gh-btn: #f6f8fa;
  --gh-btn-hover: #f3f4f6;
  --gh-focus: #0969da;
  color-scheme: dark;
}
:root.dark .help-code,
.dark .help-code {
  --gh-bg: #0d1117;
  --gh-fg: #e6edf3;
  --gh-bar: #161b22;
  --gh-muted: #8b949e;
  --gh-line: #30363d;
  --gh-btn: #21262d;
  --gh-btn-hover: #30363d;
  --gh-focus: #4493f8;
  color-scheme: dark;
}
.help-code pre.shiki {
  --shiki-light: #1f2328;
  --shiki-dark: #e6edf3;
  --shiki-light-bg: #ffffff;
  --shiki-dark-bg: #0d1117;
  background: var(--gh-bg);
  color: var(--gh-fg);
}
.help-code pre.shiki span {
  color: var(--shiki-dark, var(--shiki-light));
  font-style: var(--shiki-dark-font-style);
  font-weight: var(--shiki-dark-font-weight);
  text-decoration: var(--shiki-dark-text-decoration);
}
:root.dark .help-code pre.shiki span,
.dark .help-code pre.shiki span {
  color: color-mix(in srgb, var(--shiki-dark, var(--shiki-light)) 80%, #ffffff);
  font-style: var(--shiki-dark-font-style);
  font-weight: var(--shiki-dark-font-weight);
  text-decoration: var(--shiki-dark-text-decoration);
}
.help-code pre.shiki .line { display: inline; }
</style>
