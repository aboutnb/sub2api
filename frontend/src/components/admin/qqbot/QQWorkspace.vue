<template>
  <AppLayout>
    <div class="qq-workspace mx-auto min-w-0 text-ink">
      <div class="qq-shell">
        <QQCommunityNav />
        <div class="qq-main min-w-0"><slot /></div>
      </div>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import AppLayout from '@/components/layout/AppLayout.vue'
import QQCommunityNav from './QQCommunityNav.vue'
</script>

<style scoped>
.qq-workspace { container: qq / inline-size; max-width: 96rem; }
.qq-shell { display: grid; grid-template-columns: minmax(0, 1fr); gap: 1.25rem; }
.qq-main { container: desk / inline-size; }
.qq-main :deep(h1) { font-size: 1.375rem; line-height: 1.35; letter-spacing: -.025em; }
.qq-main :deep(h2) { font-size: 1rem; line-height: 1.5; }
.qq-main :deep(.qq-tabs) {
  display: flex; flex-wrap: wrap; gap: .25rem; padding-block: .5rem;
  border-block: 1px solid var(--av-color-border-default);
}
.qq-main :deep(.qq-tabs .btn) { min-height: 2rem; padding: .35rem .7rem; font-size: .875rem; }
.qq-main :deep(.qq-tabs :is([aria-current="page"], [aria-selected="true"])) { font-weight: 650; background: var(--av-color-brand-primary-soft); color: var(--av-color-brand-primary); }
.qq-main :deep(.qq-block) {
  min-width: 0; padding: clamp(.875rem, 2cqi, 1.35rem); border-radius: .875rem;
  border: 1px solid var(--av-color-border-default); background: var(--av-color-bg-surface);
}
.qq-main :deep(:is(input, select, textarea, fieldset)) { min-width: 0; max-width: 100%; }
.qq-main :deep(:is(p, label, summary, h1, h2)) { overflow-wrap: anywhere; }
@container qq (min-width: 66rem) {
  .qq-shell { grid-template-columns: 12.5rem minmax(0, 1fr); gap: clamp(1.5rem, 3cqi, 3rem); }
  .qq-shell > nav { position: sticky; top: 5rem; align-self: start; max-height: calc(100dvh - 6rem); overflow-y: auto; }
}
@container desk (max-width: 42rem) {
  .qq-main :deep(.qq-tabs .btn) { flex: 1 0 auto; }
}
</style>
