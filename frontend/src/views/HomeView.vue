<template>
  <div data-testid="fixed-home">
    <main id="av-main" class="aivoza-home" :class="{ 'av-english': locale === 'en' }" @click="menuOpen = false">
      <a class="av-skip-link" href="#av-quickstart">{{ t('home.city.skip') }}</a>
      <header class="av-topbar" :class="{ 'av-glass': scrolled || menuOpen, 'av-hidden': hideBar && !menuOpen }"
        @click.stop @keydown.esc="closeMenu">
        <div class="av-header">
          <!-- Only the reviewed build-time illustration uses raw HTML. -->
          <div class="av-art" v-html="brand"></div>
          <nav id="av-nav" :class="{ 'av-open': menuOpen }" :aria-label="t('home.city.nav')" @click="menuOpen = false">
            <a v-if="plaza" href="/model-plaza">{{ t('nav.modelPlaza') }}</a>
            <a href="#av-quickstart">{{ t('home.city.connect') }}</a>
            <a href="#av-models">{{ t('home.city.clients') }}</a>
            <a v-if="monitor" href="/monitor">{{ t('nav.channelStatus') }}</a>
          </nav>
          <div class="av-actions">
            <button class="av-icon" type="button" :aria-label="t(isDark ? 'home.switchToLight' : 'home.switchToDark')" @click="toggleTheme">
              <Icon :name="isDark ? 'sun' : 'moon'" aria-hidden="true" />
            </button>
            <a class="av-button av-dashboard" :href="consoleLink" :aria-label="t('home.goToDashboard')">
              <span>{{ t('home.goToDashboard') }}</span>
              <span class="av-dashboard-short">{{ t('home.dashboard') }}</span>
              <Icon name="arrowRight" aria-hidden="true" />
            </a>
            <button ref="menuButton" class="av-icon av-menu" type="button" aria-controls="av-nav" :aria-expanded="menuOpen"
              :aria-label="t('home.city.nav')" @click="menuOpen = !menuOpen">
              <Icon :name="menuOpen ? 'x' : 'menu'" aria-hidden="true" />
            </button>
          </div>
        </div>
      </header>
      <section class="av-hero" aria-labelledby="av-hero-title">
        <div class="av-art" v-html="scene"></div>
        <div class="av-intro">
          <div class="av-kicker" aria-hidden="true">Aivoza / Model Gateway</div>
          <h1 id="av-hero-title"><span>{{ t('home.city.head') }}</span><span>{{ t('home.city.tail') }}</span></h1>
          <p>{{ t('home.city.lede') }}</p>
          <div class="av-hero-actions">
            <a class="av-button" href="/keys">{{ t('home.city.key') }}<Icon name="arrowRight" aria-hidden="true" /></a>
            <a class="av-button av-outline" :href="plaza ? '/model-plaza' : '#av-quickstart'">
              {{ t(plaza ? 'home.city.browse' : 'home.city.how') }}<Icon name="chevronRight" size="sm" aria-hidden="true" />
            </a>
          </div>
        </div>

        <section id="av-models" class="av-ecosystem" :aria-label="t('home.city.clients')" tabindex="-1">
          <div v-for="(row, index) in clientRows" :key="index" class="av-client-row" role="region"
            :aria-label="t(index ? 'home.city.editors' : 'home.city.agents')" tabindex="0">
            <div class="av-client-track">
              <ul v-for="copy in 2" :key="copy" class="av-client-list"
                :class="{ 'av-client-duplicate': copy === 2 }" :aria-hidden="copy === 2 || undefined">
                <li v-for="(client, i) in [...row, ...row, ...row]" :key="i" :aria-hidden="i >= row.length || undefined">
                  <a href="#av-quickstart" :tabindex="copy === 1 && i < row.length ? 0 : -1" @click="selected = client">
                    <img :src="'/client-logos/' + client.logo + '.svg'" alt="" width="22" height="22">
                    {{ client.name }}
                  </a>
                </li>
              </ul>
            </div>
          </div>
          <p>{{ t('home.city.compatible') }}</p>
        </section>
      </section>

      <HomeConnect v-model="selected" :base-url="settings?.api_base_url" />
      <HomeModels v-if="plaza" :key="auth.user?.id ?? 'guest'" :locked="settings?.model_plaza_require_auth === true && !auth.isAuthenticated" />
      <section v-if="!auth.isSimpleMode" class="av-studio" aria-labelledby="av-studio-title">
        <div class="av-shell">
          <div class="av-studio-copy">
            <div class="av-kicker">Aivoza / Studio</div>
            <h2 id="av-studio-title">{{ t('home.city.create') }}</h2>
            <p>{{ t(imageStudio ? 'home.city.art' : 'home.city.canvas') }}</p>
            <div>
              <a v-if="imageStudio" class="av-button" href="/image-studio"><Icon name="imageFrame" aria-hidden="true" />{{ t('nav.imageStudio') }}</a>
              <a class="av-button av-outline" href="/infinite-canvas"><Icon name="infiniteCanvas" aria-hidden="true" />{{ t('nav.infiniteCanvas') }}</a>
            </div>
          </div>
          <div class="av-postcards" aria-hidden="true">
            <div class="av-print av-print-day"></div>
            <div class="av-print av-print-night"></div>
            <svg viewBox="0 0 40 48"><path d="M2 2L36 24 22 26 30 39 22 44 15 30 5 39Z" fill="#ff96b4" stroke="#321e2c" stroke-width="2.5" /></svg>
          </div>
        </div>
      </section>

      <footer class="av-footer">
        <div class="av-shell">
          <div class="av-colophon">
            <strong>Aivoza</strong>
            <SupportContact v-if="settings?.contact_info" :contact-info="settings.contact_info" />
            <p>© {{ year }} Aivoza</p>
          </div>
          <nav>
            <h3>{{ t('home.city.links') }}</h3>
            <a href="#av-quickstart">{{ t('home.city.connect') }}</a>
            <a href="/help">{{ t('home.viewDocs') }}</a>
            <a href="https://github.com/aboutnb/sub2api" target="_blank" rel="noopener noreferrer">GitHub</a>
          </nav>
          <nav>
            <h3>{{ t('home.city.policy') }}</h3>
            <ul class="av-footer-policies">
              <li v-for="doc in documents" :key="doc.id"><a :href="'/legal/' + encodeURIComponent(doc.id)">{{ doc.title }}</a></li>
            </ul>
          </nav>
        </div>
      </footer>
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useEventListener } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import fixedHomeTemplate from '../../../aivoza-home-pixel.html?raw'
import Icon from '@/components/icons/Icon.vue'
import HomeConnect from '@/components/home/HomeConnect.vue'
import HomeModels from '@/components/home/HomeModels.vue'
import SupportContact from '@/components/layout/SupportContact.vue'
import { clientRows, type HomeClient } from '@/components/home/clients'
import { useThemeMode } from '@/composables/useThemeMode'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { resolveBrandLogo } from '@/utils/branding'
import { FeatureFlags, resolveFeatureFlag } from '@/utils/featureFlags'
import '@/components/home/home.css'

const { t, locale } = useI18n()
const appStore = useAppStore()
const auth = useAuthStore()
const settings = computed(() => appStore.cachedPublicSettings)
const plaza = computed(() => resolveFeatureFlag(settings.value, FeatureFlags.modelPlaza))
const monitor = computed(() => resolveFeatureFlag(settings.value, FeatureFlags.channelMonitor))
const imageStudio = computed(() => resolveFeatureFlag(settings.value, FeatureFlags.imageStudio))
const consoleLink = computed(() => !auth.isAuthenticated ? '/login' : auth.isAdmin ? '/admin/dashboard' : '/dashboard')
const { isDark, toggleTheme } = useThemeMode()
const menuOpen = ref(false)
const menuButton = ref<HTMLButtonElement>()
const selected = ref<HomeClient>(clientRows[0][0])
const year = new Date().getFullYear()

let lastY = Math.max(0, window.scrollY)
const scrolled = ref(lastY > 4)
const hideBar = ref(false)

// Accumulate small trackpad movements without toggling on every direction change.
function updateBar() {
  const y = Math.max(0, window.scrollY)
  scrolled.value = y > 4
  const pinned = y <= 64 || menuOpen.value
  if (!pinned && Math.abs(y - lastY) < 8) return
  hideBar.value = !pinned && y > lastY
  lastY = y
}

useEventListener(window, 'scroll', updateBar, { passive: true })

function closeMenu() {
  if (!menuOpen.value) return
  menuOpen.value = false
  menuButton.value?.focus()
}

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

const documents = computed(() => settings.value?.login_agreement_documents ?? defaultPolicyLinks)
const [brandTemplate, scene] = fixedHomeTemplate.split('<!-- home-scene -->')
const brand = computed(() => brandTemplate.replace('{{SITE_LOGO}}', () => escapeHtmlAttribute(siteLogo.value)))
</script>
