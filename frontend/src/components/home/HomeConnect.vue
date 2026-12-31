<template>
  <section id="av-quickstart" class="av-shell av-connect" aria-labelledby="av-guide-title" tabindex="-1">
    <div class="av-kicker">Aivoza / Connect</div>
    <h2 id="av-guide-title">{{ t('home.city.guide') }}</h2>
    <p>{{ t('home.city.choose') }}</p>
    <div class="av-tools">
      <button v-for="item in primary" :key="item.id" type="button" class="av-tool"
        :aria-pressed="item.id === client.id" @click="client = item">
        <img :src="'/client-logos/' + item.logo + '.svg'" width="24" height="24" alt="">
        {{ item.name }}
      </button>
      <label class="av-tool" :class="{ 'av-selected': moreSelected }">
        {{ moreSelected ? client.name : t('home.city.more') }}
        <Icon name="chevronDown" size="sm" aria-hidden="true" />
        <select :aria-label="t('home.city.more')" :value="moreSelected ? client.id : ''" @change="choose">
          <option value="" disabled>{{ t('home.city.more') }}</option>
          <option v-for="item in others" :key="item.id" :value="item.id">{{ item.name }}</option>
        </select>
      </label>
    </div>
    <div class="av-setup">
      <div class="av-setup-head">
        <h3><img :src="'/client-logos/' + client.logo + '.svg'" width="23" height="23" alt="">{{ client.name }}</h3>
        <span v-if="!shell || client.id === 'codex'">{{ example.label || t('home.city.fields') }}</span>
        <div v-if="shell" role="group" :aria-label="t('home.city.system')">
          <button type="button" :aria-pressed="!windows" @click="windows = false">macOS / Linux</button>
          <button type="button" :aria-pressed="windows" @click="windows = true">PowerShell</button>
        </div>
      </div>
      <div class="av-snippet">
        <pre tabindex="0" :aria-label="client.name"><code>{{ example.content }}</code></pre>
        <button type="button" class="av-copy" @click="copy(example.content)">
          <Icon :name="copied && lastCopy === example.content ? 'check' : 'copy'" size="sm" aria-hidden="true" />
          {{ copied && lastCopy === example.content ? t('home.city.copied') : t(client.id === 'desktop' ? 'home.city.url' : 'home.city.copy') }}
        </button>
      </div>
      <template v-if="example.terminal">
        <p>{{ t('home.city.env') }}</p>
        <div class="av-snippet">
          <pre tabindex="0"><code>{{ example.terminal }}</code></pre>
          <button type="button" class="av-copy" @click="copy(example.terminal)">
            <Icon name="copy" size="sm" aria-hidden="true" />
            {{ copied && lastCopy === example.terminal ? t('home.city.copied') : t('home.city.copy') }}
          </button>
        </div>
      </template>
      <div class="av-setup-bottom">
        <p>{{ t(client.id === 'desktop' ? 'home.city.desktop' : 'home.city.replace') }}</p>
        <a href="/keys">{{ t('home.city.key') }}<Icon name="arrowRight" size="sm" aria-hidden="true" /></a>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useClipboard } from '@/composables/useClipboard'
import Icon from '@/components/icons/Icon.vue'
import { clientRows, connectionExample, type HomeClient } from './clients'

const props = defineProps<{ baseUrl?: string }>()
const client = defineModel<HomeClient>({ required: true })
const { t } = useI18n()
const { copyToClipboard, copied } = useClipboard()
const lastCopy = ref('')
const windows = ref(false)
const shell = computed(() => ['codex', 'claude', 'gemini'].includes(client.value.id))
const featured = ['codex', 'claude', 'cursor', 'gemini']
const all = clientRows.flat()
const primary = featured.map(id => all.find(c => c.id === id)!)
const others = all.filter(c => !featured.includes(c.id))
const moreSelected = computed(() => !featured.includes(client.value.id))
const example = computed(() => connectionExample(client.value.id, props.baseUrl, windows.value))

function choose(event: Event) {
  const item = others.find(c => c.id === (event.target as HTMLSelectElement).value)
  if (item) client.value = item
}

async function copy(value: string) {
  if (await copyToClipboard(value)) lastCopy.value = value
}
</script>
