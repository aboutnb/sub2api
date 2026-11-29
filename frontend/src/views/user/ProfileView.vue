<template>
  <AppLayout>
    <div
      data-testid="profile-shell"
      class="profile-workspace profile-settings mx-auto max-w-7xl"
    >
      <div class="profile-tabs" role="tablist" :aria-label="t('profile.title')">
        <button
          v-for="(tab, index) in tabs"
          :id="`profile-tab-${tab.id}`"
          :key="tab.id"
          type="button"
          role="tab"
          :aria-selected="activeTab === tab.id"
          :aria-controls="`profile-panel-${tab.id}`"
          :tabindex="activeTab === tab.id ? 0 : -1"
          @click="selectTab(tab.id)"
          @keydown="handleTabKey($event, index)"
        >
          <Icon :name="tab.icon" size="sm" aria-hidden="true" />
          {{ t(`profile.tabs.${tab.id}`) }}
        </button>
      </div>

      <section v-show="activeTab === 'profile'" id="profile-panel-profile" role="tabpanel" aria-labelledby="profile-tab-profile" tabindex="0" class="profile-panel">
        <ProfileInfoCard
        :user="user"
        :show-bindings="false"
        />
      <div
        v-if="contactInfo"
        class="profile-support"
      >
        <Icon name="chat" size="sm" aria-hidden="true" />
        <div class="min-w-0 break-words">
          <h3 class="text-sm font-medium">{{ t('common.contactSupport') }}</h3>
          <SupportContact :contact-info="contactInfo" />
        </div>
      </div>
      </section>

      <section v-show="activeTab === 'bindings'" id="profile-panel-bindings" role="tabpanel" aria-labelledby="profile-tab-bindings" tabindex="0" class="profile-panel profile-login-panel query-controls">
      <ProfileIdentityBindingsSection
        class="profile-provider-list"
        :user="user"
        embedded
        compact
        :linuxdo-enabled="linuxdoOAuthEnabled"
        :dingtalk-enabled="dingtalkOAuthEnabled"
        :oidc-enabled="oidcOAuthEnabled"
        :oidc-provider-name="oidcOAuthProviderName"
        :wechat-enabled="wechatOAuthEnabled"
        :wechat-open-enabled="wechatOAuthOpenEnabled"
        :wechat-mp-enabled="wechatOAuthMPEnabled"
      />
      <ProfileQQBotCard />
      </section>
      <section v-show="activeTab === 'security'" id="profile-panel-security" role="tabpanel" aria-labelledby="profile-tab-security" tabindex="0" class="profile-panel">
      <div class="profile-security-grid">
        <ProfilePasswordForm />
        <div class="profile-security-stack">
          <ProfileTotpCard />
          <ProfilePasskeyCard :enabled="passkeyEnabled" />
        </div>
      </div>
      </section>
      <section v-show="activeTab === 'notifications'" id="profile-panel-notifications" role="tabpanel" aria-labelledby="profile-tab-notifications" tabindex="0" class="profile-panel">
      <ProfileBalanceNotifyCard
        v-if="user && balanceLowNotifyEnabled"
        :enabled="user.balance_notify_enabled ?? true"
        :threshold="user.balance_notify_threshold"
        :extra-emails="user.balance_notify_extra_emails ?? []"
        :system-default-threshold="systemDefaultThreshold"
        :user-email="user.email"
      />
      <p v-else class="profile-empty">{{ t('profile.notificationsUnavailable') }}</p>
      </section>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import SupportContact from "@/components/layout/SupportContact.vue"
import { computed, nextTick, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { Icon } from '@/components/icons'
import AppLayout from '@/components/layout/AppLayout.vue'
import ProfileBalanceNotifyCard from '@/components/user/profile/ProfileBalanceNotifyCard.vue'
import ProfileInfoCard from '@/components/user/profile/ProfileInfoCard.vue'
import ProfileIdentityBindingsSection from '@/components/user/profile/ProfileIdentityBindingsSection.vue'
import ProfilePasswordForm from '@/components/user/profile/ProfilePasswordForm.vue'
import ProfileQQBotCard from '@/components/user/profile/ProfileQQBotCard.vue'
import ProfileTotpCard from '@/components/user/profile/ProfileTotpCard.vue'
import ProfilePasskeyCard from '@/components/user/profile/ProfilePasskeyCard.vue'
import { isWeChatWebOAuthEnabled } from '@/api/auth'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'

const { t } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()
const user = computed(() => authStore.user)
const route = useRoute()
const router = useRouter()
const tabs = [
  { id: 'profile', icon: 'user' },
  { id: 'bindings', icon: 'link' },
  { id: 'security', icon: 'shield' },
  { id: 'notifications', icon: 'bell' }
] as const
type ProfileTab = typeof tabs[number]['id']
const activeTab = computed(() => tabs.find(tab => tab.id === route.query.tab)?.id ?? 'profile')

function selectTab(tab: ProfileTab) {
  return router.replace({ query: { ...route.query, tab } })
}

async function handleTabKey(event: KeyboardEvent, index: number) {
  let next = index
  if (event.key === 'ArrowRight') next = (index + 1) % tabs.length
  else if (event.key === 'ArrowLeft') next = (index + tabs.length - 1) % tabs.length
  else if (event.key === 'Home') next = 0
  else if (event.key === 'End') next = tabs.length - 1
  else return
  event.preventDefault()
  const tab = tabs[next]!
  await selectTab(tab.id)
  await nextTick()
  document.getElementById(`profile-tab-${tab.id}`)?.focus()
}

const contactInfo = ref('')
const balanceLowNotifyEnabled = ref(false)
const systemDefaultThreshold = ref(0)
const linuxdoOAuthEnabled = ref(false)
const dingtalkOAuthEnabled = ref(false)
const wechatOAuthEnabled = ref(false)
const wechatOAuthOpenEnabled = ref<boolean | undefined>(undefined)
const wechatOAuthMPEnabled = ref<boolean | undefined>(undefined)
const oidcOAuthEnabled = ref(false)
const oidcOAuthProviderName = ref('OIDC')
const passkeyEnabled = ref(false)

onMounted(async () => {
  const profileRefresh = authStore.refreshUser().catch((error) => {
    console.error('Failed to refresh profile:', error)
  })

  const settingsLoad = appStore.fetchPublicSettings()
    .then((settings) => {
      if (!settings) {
        return
      }
      contactInfo.value = settings.contact_info || ''
      balanceLowNotifyEnabled.value = settings.balance_low_notify_enabled ?? false
      systemDefaultThreshold.value = settings.balance_low_notify_threshold ?? 0
      linuxdoOAuthEnabled.value = settings.linuxdo_oauth_enabled ?? false
      dingtalkOAuthEnabled.value = settings.dingtalk_oauth_enabled ?? false
      wechatOAuthEnabled.value = isWeChatWebOAuthEnabled(settings)
      wechatOAuthOpenEnabled.value = typeof settings.wechat_oauth_open_enabled === 'boolean'
        ? settings.wechat_oauth_open_enabled
        : undefined
      wechatOAuthMPEnabled.value = typeof settings.wechat_oauth_mp_enabled === 'boolean'
        ? settings.wechat_oauth_mp_enabled
        : undefined
      oidcOAuthEnabled.value = settings.oidc_oauth_enabled ?? false
      oidcOAuthProviderName.value = settings.oidc_oauth_provider_name || 'OIDC'
      passkeyEnabled.value = settings.passkey_enabled === true
    })
    .catch((error) => {
      console.error('Failed to load settings:', error)
    })

  await Promise.all([profileRefresh, settingsLoad])
})
</script>

<style scoped>
.profile-settings { display: flex; flex-direction: column; gap: 28px; max-width: 1040px; width: 100%; }
.profile-tabs { display: flex; gap: 24px; width: 100%; overflow-x: auto; border-bottom: 1px solid var(--av-color-border-default); }
.profile-tabs button { display: inline-flex; align-items: center; justify-content: center; gap: 8px; min-height: 44px; padding: 8px 2px 12px; border-bottom: 2px solid transparent; font-size: 14px; color: var(--av-color-text-muted); white-space: nowrap; }
.profile-tabs button:hover, .profile-tabs button[aria-selected='true'] { color: var(--av-color-brand-primary); }
.profile-tabs button[aria-selected='true'] { border-bottom-color: currentColor; }
.profile-tabs button:focus-visible, .profile-panel:focus-visible { outline: 2px solid var(--av-color-focus-ring); outline-offset: 3px; }
.profile-panel { width: 100%; min-width: 0; }
.profile-support { display: flex; gap: 12px; align-items: start; margin-top: 28px; padding-top: 20px; border-top: 1px solid var(--av-color-border-default); }
.profile-empty { padding: 32px 0; font-size: 14px; color: var(--av-color-text-muted); }
.profile-login-panel :deep(.profile-provider-list > .grid) { grid-template-columns: minmax(0, 1fr); }
.profile-login-panel :deep(.profile-provider-list > .grid > div) { grid-column: auto; }
.profile-settings :deep(.profile-details-grid) { display: block; padding-top: 20px; }
.profile-settings :deep(.profile-details-grid > section) { min-width: 0; }
.profile-settings :deep(.profile-bindings) { padding-left: 32px; border-left: 1px solid var(--av-color-border-default); }
.profile-settings :deep(.profile-bindings .grid) { grid-template-columns: minmax(0, 1fr); }
.profile-settings :deep(.profile-bindings .grid > div) { padding-block: 12px; }
.profile-settings :deep(.profile-summary .border-t) { border: 0; padding-top: 0; }
.profile-settings :deep(.profile-summary .text-2xl) { font-size: 22px; }
.profile-settings :deep(.profile-basics-fields) { grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); gap: 32px; }
.profile-settings :deep(.profile-basics-fields > div:last-child) { padding-left: 32px; border-left: 1px solid var(--av-color-border-default); }
.profile-settings .profile-security-grid { grid-template-columns: minmax(0, 1fr); gap: 32px; }
.profile-settings .profile-security-stack { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 32px; }
.profile-settings :deep(.profile-panel .card) { border: 0; border-radius: 0; box-shadow: none; background: transparent; padding-inline: 0; }
.profile-settings :deep(.profile-panel .card > .px-6) { padding-inline: 0; }
.profile-settings :deep(.profile-security-grid .card) { padding: 20px 0 0; border: 0; border-top: 1px solid var(--av-color-border-default); background: transparent; }
.profile-settings :deep(.profile-security-grid .card > div) { padding-inline: 0; }
.profile-settings :deep(.profile-security-grid h2) { font-size: 16px; font-weight: 600; }
@media (max-width: 760px) {
  .profile-settings { grid-template-columns: minmax(0, 1fr); gap: 24px; }
  .profile-settings :deep(.profile-details-grid) { grid-template-columns: minmax(0, 1fr); gap: 12px; }
  .profile-settings :deep(.profile-bindings) { padding-left: 0; border-left: 0; border-top: 1px solid var(--av-color-border-default); }
  .profile-settings .profile-security-grid { grid-template-columns: minmax(0, 1fr); gap: 24px; }
  .profile-tabs { gap: 4px; }
  .profile-tabs button { flex: 1; gap: 5px; }
  .profile-tabs :deep(svg) { width: 14px; height: 14px; }
  .profile-settings :deep(.profile-basics-fields), .profile-settings .profile-security-stack { grid-template-columns: minmax(0, 1fr); }
  .profile-settings :deep(.profile-basics-fields > div:last-child) { padding: 20px 0 0; border-left: 0; border-top: 1px solid var(--av-color-border-default); }
}
</style>
