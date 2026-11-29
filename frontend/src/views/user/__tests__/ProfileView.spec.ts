import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import ProfileView from '@/views/user/ProfileView.vue'
import { createMemoryHistory, createRouter } from 'vue-router'

const {
  fetchPublicSettingsMock,
  refreshUserMock,
  authState
} = vi.hoisted(() => ({
  fetchPublicSettingsMock: vi.fn(),
  refreshUserMock: vi.fn(),
  authState: {
    user: null as Record<string, unknown> | null,
    refreshUser: vi.fn()
  }
}))

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => authState
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    fetchPublicSettings: fetchPublicSettingsMock
  })
}))

vi.mock('@/utils/format', () => ({
  formatDate: () => 'April 2026'
}))

vi.mock('vue-i18n', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-i18n')>()
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string) => key
    })
  }
})

describe('ProfileView', () => {
  beforeEach(() => {
    refreshUserMock.mockReset()
    fetchPublicSettingsMock.mockReset()
    refreshUserMock.mockResolvedValue(undefined)
    authState.refreshUser = refreshUserMock
    authState.user = {
      id: 1,
      username: 'alice',
      email: 'alice@example.com',
      role: 'user',
      balance: 10,
      concurrency: 2,
      status: 'active',
      allowed_groups: null,
      balance_notify_enabled: true,
      balance_notify_threshold: null,
      balance_notify_extra_emails: [],
      created_at: '2026-04-20T00:00:00Z',
      updated_at: '2026-04-20T00:00:00Z'
    }
    fetchPublicSettingsMock.mockResolvedValue({
      contact_info: '',
      balance_low_notify_enabled: false,
      balance_low_notify_threshold: 0,
      linuxdo_oauth_enabled: true,
      wechat_oauth_enabled: true,
      wechat_oauth_open_enabled: true,
      wechat_oauth_mp_enabled: false,
      oidc_oauth_enabled: true,
      oidc_oauth_provider_name: 'OIDC'
    })
  })

  it('renders the simplified single-column profile shell without separate stat cards', async () => {
    const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/profile', component: ProfileView }] })
    await router.push('/profile')
    const wrapper = mount(ProfileView, {
      attachTo: document.body,
      global: {
        plugins: [router],
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          StatCard: { template: '<div class="stat-card" />' },
          ProfileInfoCard: { template: '<div data-testid="profile-info-card" />' },
          ProfileBalanceNotifyCard: { template: '<div data-testid="profile-balance-notify-card" />' },
          ProfilePasswordForm: { template: '<div data-testid="profile-password-form" />' },
          ProfileTotpCard: { template: '<div data-testid="profile-totp-card" />' },
          ProfilePasskeyCard: true,
          ProfileQQBotCard: true,
          ProfileIdentityBindingsSection: true,
          Icon: true
        }
      }
    })

    await flushPromises()

    expect(wrapper.findAll('.stat-card')).toHaveLength(0)
    expect(wrapper.get('[data-testid="profile-shell"]').exists()).toBe(true)
    expect(wrapper.get('[data-testid="profile-shell"]').html()).toContain('profile-info-card')
    expect(wrapper.get('[data-testid="profile-shell"]').html()).toContain('profile-password-form')
    expect(wrapper.get('[data-testid="profile-shell"]').html()).toContain('profile-totp-card')
    expect(wrapper.get('#profile-panel-profile').isVisible()).toBe(true)
    expect(wrapper.get('#profile-panel-security').isVisible()).toBe(false)
    await wrapper.get('#profile-tab-security').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query.tab).toBe('security')
    expect(wrapper.get('#profile-panel-security').isVisible()).toBe(true)
    expect(wrapper.get('#profile-panel-profile').isVisible()).toBe(false)
    await wrapper.get('#profile-tab-security').trigger('keydown', { key: 'End' })
    await flushPromises()
    expect(wrapper.get('#profile-tab-notifications').attributes('aria-selected')).toBe('true')
    expect(wrapper.get('#profile-panel-notifications').text()).toContain('profile.notificationsUnavailable')
    await router.replace('/profile?tab=bindings')
    await flushPromises()
    expect(wrapper.get('#profile-panel-bindings').isVisible()).toBe(true)
    await router.replace('/profile?tab=invalid')
    await flushPromises()
    expect(wrapper.get('#profile-panel-profile').isVisible()).toBe(true)
    wrapper.unmount()
  })
})
