<template>
  <div class="wheel-container">
    <div class="wheel-frame">
      <svg class="wheel-art" viewBox="0 0 500 500" role="img" :aria-label="t('lottery.wheelLabel')">
        <defs>
          <linearGradient id="wheel-rim-gradient" x1="0" y1="0" x2="1" y2="1">
            <stop offset="0" stop-color="var(--lottery-rim, var(--av-color-brand-primary))" />
            <stop offset=".5" stop-color="var(--av-color-brand-primary)" />
            <stop offset="1" stop-color="var(--av-color-brand-primary-hover)" />
          </linearGradient>
          <linearGradient id="wheel-ivory-gradient" x1="0" y1="0" x2=".85" y2="1">
            <stop offset="0" stop-color="var(--av-color-bg-surface)" />
            <stop offset="1" stop-color="var(--av-color-bg-canvas)" />
          </linearGradient>
          <linearGradient id="wheel-mint-gradient" x1="0" y1="0" x2=".85" y2="1">
            <stop offset="0" stop-color="var(--av-color-brand-primary-soft)" />
            <stop offset="1" stop-color="var(--lottery-sector-mint, var(--av-color-brand-primary-soft))" />
          </linearGradient>
          <linearGradient id="wheel-coral-gradient" x1="0" y1="0" x2=".85" y2="1">
            <stop offset="0" stop-color="var(--av-color-action-soft)" />
            <stop offset="1" stop-color="var(--lottery-sector-coral, var(--av-color-action-soft))" />
          </linearGradient>
        </defs>
        <circle cx="250" cy="250" r="242" class="rim" />
        <circle v-for="n in 36" :key="n" :cx="point(232, n * 10)[0]" :cy="point(232, n * 10)[1]" r="3" class="rim-light" />
        <circle cx="250" cy="250" r="220" class="inner-rim" />
        <g class="wheel" :style="{ transform: `rotate(${rotation}deg)` }" @transitionend="finish">
          <circle v-if="prizes.length <= 1" cx="250" cy="250" r="214" class="sector sector-0" />
          <path v-for="(prize, i) in prizes.length > 1 ? prizes : []" :key="prize.id" :d="sector(i)" :class="['sector', `sector-${sectorColor(i)}`]" />
          <g v-for="(prize, i) in prizes" :key="prize.id" :transform="`translate(${point(151, i * step).join(' ')})`" class="prize-label">
            <title>{{ prize.name }}</title>
            <Icon v-if="prizes.length <= 8" name="gift" x="-12" y="-36" width="24" height="24" preserveAspectRatio="xMidYMid meet" class="gift" aria-hidden="true" />
            <text v-for="(line, j) in lines(prize.name, i)" :key="j" :y="j * 18 + 8" :style="{ fontSize: prizes.length > 8 ? '12px' : '16px' }">{{ line }}</text>
          </g>
        </g>
      </svg>
      <button class="wheel-button" :disabled="disabled || busy || spinning || !prizes.length" :aria-label="busy || spinning ? t('lottery.drawing') : t('lottery.draw')" @click="emit('draw')">
        <span>{{ busy || spinning ? t('lottery.drawing') : t('lottery.draw') }}</span><small>{{ t('lottery.onePerDraw') }}</small>
      </button>
    </div>
    <ul class="sr-only"><li v-for="prize in prizes" :key="prize.id">{{ prize.name }}</li></ul>
    <ol v-if="prizes.length > 8" class="prize-key"><li v-for="(prize, i) in prizes" :key="prize.id">{{ i + 1 }}. {{ prize.name }}</li></ol>
  </div>
</template>
<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
const props = defineProps<{ prizes: { id: number; name: string }[]; disabled?: boolean; busy?: boolean }>()
const emit = defineEmits<{ draw: [] }>()
const { t } = useI18n()
const rotation = ref(0)
const spinning = ref(false)
const step = computed(() => 360 / Math.max(1, props.prizes.length))
function sectorColor(index: number) {
  // Close the three-color cycle without matching the first sector.
  if (index > 0 && index === props.prizes.length - 1 && index % 3 === 0) return 1
  return index % 3
}
let timer: ReturnType<typeof setTimeout> | undefined
let resolveSpin: (() => void) | undefined
function point(radius: number, angle: number) {
  const radians = angle * Math.PI / 180
  return [250 + radius * Math.sin(radians), 250 - radius * Math.cos(radians)]
}
function sector(index: number) {
  const start = point(214, (index - 0.5) * step.value)
  const end = point(214, (index + 0.5) * step.value)
  return `M250 250 L${start.join(' ')} A214 214 0 ${step.value > 180 ? 1 : 0} 1 ${end.join(' ')} Z`
}
function lines(name: string, index: number) {
  if (props.prizes.length > 8) return [String(index + 1)]
  const chars = Array.from(name)
  const width = /[㐀-鿿]/.test(name) ? 7 : 13
  return [chars.slice(0, width).join(''), chars.slice(width, width * 2).join('') + (chars.length > width * 2 ? '…' : '')].filter(Boolean)
}
function finish() { clearTimeout(timer); spinning.value = false; resolveSpin?.(); resolveSpin = undefined }
function spinTo(winnerID: number): Promise<void> {
  finish()
  const index = props.prizes.findIndex(prize => prize.id === winnerID)
  if (index < 0) return Promise.resolve()
  const angle = (360 - index * step.value) % 360
  rotation.value += 1440 + (angle - rotation.value % 360 + 360) % 360
  if (typeof window.matchMedia === 'function' && window.matchMedia('(prefers-reduced-motion: reduce)').matches) return Promise.resolve()
  spinning.value = true
  return new Promise(resolve => {
    resolveSpin = resolve
    // Hidden tabs may not dispatch transitionend.
    timer = setTimeout(finish, 4100)
  })
}
onBeforeUnmount(finish)
defineExpose({ spinTo })
</script>
<style scoped>
.wheel-container { width:min(100%,420px); margin:auto; }.wheel-frame { position:relative; }
.wheel-art { display:block; width:100%; overflow:visible; }
.rim { fill:url(#wheel-rim-gradient); stroke:rgb(255 255 255 / .2); stroke-width:1; }.rim-light { fill:var(--av-color-bg-canvas); filter:drop-shadow(0 1px 1px rgb(0 0 0 / .28)); }.rim-light:nth-child(3n) { fill:var(--av-color-brand-accent); }.inner-rim { fill:url(#wheel-ivory-gradient); stroke:rgb(255 255 255 / .8); stroke-width:2; }
.sector { stroke:rgb(255 255 255 / .92); stroke-width:2; }.sector-0 { fill:url(#wheel-ivory-gradient); }.sector-1 { fill:url(#wheel-mint-gradient); }.sector-2 { fill:url(#wheel-coral-gradient); }
.wheel { transform-origin:250px 250px; transition:transform 4s cubic-bezier(.13,.64,.12,1); }.prize-label { text-anchor:middle; fill:var(--av-color-text-strong); font-weight:650; }.gift { width:24px; height:24px; color:var(--av-color-brand-primary); stroke-width:1.6; fill:none; }
.wheel-button { position:absolute; top:50%; left:50%; transform:translate(-50%,-50%); width:25%; aspect-ratio:1; border:5px solid var(--av-color-bg-surface); border-radius:50%; display:flex; flex-direction:column; justify-content:center; align-items:center; gap:4px; padding:8px; background:linear-gradient(150deg,var(--av-color-action),var(--av-color-action-hover)); color:var(--av-color-action-foreground); box-shadow:inset 0 2px 0 rgb(255 255 255 / .35),0 4px 0 var(--av-color-brand-accent-strong),0 9px 17px rgb(0 0 0 / .2); font-weight:700; font-size:clamp(12px,1.2vw,16px); }
.wheel-button::before { content:''; position:absolute; top:-20px; border:9px solid transparent; border-top:0; border-bottom:16px solid var(--av-color-action); }.wheel-button small { font-size:10px; font-weight:500; }.wheel-button:hover:not(:disabled) { background:var(--av-color-action-hover); }.wheel-button:focus-visible { outline:3px solid var(--av-color-focus-ring); outline-offset:5px; }.wheel-button:disabled { cursor:not-allowed; opacity:1; filter:none; }
.rim { fill:var(--av-color-brand-primary); }
.rim-light { filter:none; }
.sector-0 { fill:var(--av-color-bg-surface); }
.sector-1 { fill:var(--av-color-brand-primary-soft); }
.sector-2 { fill:color-mix(in srgb,var(--av-color-brand-primary) 32%,var(--av-color-bg-surface)); }
.wheel-button { background:var(--av-color-action); box-shadow:none; }
.prize-key { display:flex; flex-wrap:wrap; gap:4px 14px; margin-top:14px; font-size:12px; color:var(--av-color-text-default); overflow-wrap:anywhere; }
@media(prefers-reduced-motion:reduce) { .wheel { transition:none; } }
</style>
