import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount, RouterLinkStub } from '@vue/test-utils'
import { nextTick, reactive } from 'vue'
import AppSidebar from '../AppSidebar.vue'

const auth = reactive({ isAdmin: true, isSimpleMode: true, user: null as { id: number } | null })
const route = reactive({ path: '/admin/channels/monitor' })
const checkoutInfo = vi.hoisted(() => vi.fn())
const app = reactive({
  sidebarScrollTop: 0,
  publicSettingsLoaded: true,
  backendModeEnabled: false,
  cachedPublicSettings: {
    available_channels_enabled: true,
    channel_monitor_enabled: true
  }
})

vi.mock('@/stores/app', () => ({ useAppStore: () => app }))
vi.mock('@/api/payment', () => ({ paymentAPI: { getCheckoutInfo: checkoutInfo } }))
vi.mock('@/stores/ticketNotifications', () => ({
  useTicketNotificationsStore: () => ({ setOwner: vi.fn(), refresh: vi.fn(), cancel: vi.fn(), pendingCount: 0 })
}))
vi.mock('@/stores', () => ({
  useAppStore: () => app,
  useAuthStore: () => auth,
  useOnboardingStore: () => ({}),
  useAdminSettingsStore: () => ({ customMenuItems: [], fetch: vi.fn() })
}))
vi.mock('vue-router', () => ({
  useRoute: () => route,
  useRouter: () => ({})
}))
vi.mock('vue-i18n', async (importOriginal) => ({
  ...(await importOriginal<typeof import('vue-i18n')>()),
  useI18n: () => ({ t: (key: string) => key })
}))
vi.mock('@/composables/useBatchImageAccess', () => ({
  useBatchImageAccess: () => ({ canUseBatchImage: { value: false }, refreshBatchImageAccess: vi.fn() })
}))
vi.mock('@/components/common/VersionBadge.vue', () => ({ default: { template: '<span />' } }))

enableAutoUnmount(afterEach)

function renderLinks() {
  const wrapper = mount(AppSidebar, { global: { stubs: { RouterLink: RouterLinkStub } } })
  return () => wrapper.findAllComponents(RouterLinkStub).map((link) => link.props('to'))
}

describe('channel navigation', () => {
  beforeEach(() => {
    auth.isAdmin = true
    auth.isSimpleMode = true
    auth.user = null
    route.path = '/admin/channels/monitor'
    app.cachedPublicSettings = { available_channels_enabled: true, channel_monitor_enabled: true }
    checkoutInfo.mockReset()
    vi.stubGlobal('matchMedia', () => ({ matches: false, addEventListener: vi.fn(), removeEventListener: vi.fn() }))
  })

  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it.each([true, false])('honors both public switches independently in simple mode (admin=%s)', async (isAdmin) => {
    auth.isAdmin = isAdmin
    const links = renderLinks()
    expect(links()).toContain('/available-channels')
    expect(links()).toContain('/monitor')
    expect(links().includes('/admin/channels/monitor')).toBe(isAdmin)
    expect(links()).not.toContain('/admin/channels/pricing')
    expect(links()).not.toContain('/subscriptions')

    app.cachedPublicSettings.channel_monitor_enabled = false
    await nextTick()
    expect(links()).toContain('/available-channels')
    expect(links()).not.toContain('/monitor')
    expect(links()).not.toContain('/admin/channels/monitor')

    app.cachedPublicSettings = { available_channels_enabled: false, channel_monitor_enabled: true }
    await nextTick()
    expect(links()).not.toContain('/available-channels')
    expect(links()).toContain('/monitor')
    expect(links().includes('/admin/channels/monitor')).toBe(isAdmin)
  })

  it.each([true, false])('keeps one QQ operations link across workspaces (simple=%s)', async simple => {
    auth.isSimpleMode = simple
    const wrapper = mount(AppSidebar, { global: { stubs: { RouterLink: RouterLinkStub } } })
    const qqLinks = () => wrapper.findAllComponents(RouterLinkStub).filter(link => String(link.props('to')).startsWith('/admin/qq'))
    for (const path of ['/admin/qq-community', '/admin/qqbot/overview', '/admin/qqbot/coupons', '/admin/qqbot/activities']) {
      route.path = path
      await nextTick()
      expect(qqLinks().map(link => link.props('to'))).toEqual(['/admin/qqbot'])
      expect(qqLinks()[0].classes()).toContain('sidebar-link-active')
    }
    auth.isAdmin = false
    await nextTick()
    expect(qqLinks()).toHaveLength(0)
  })

  it('keeps one copy of each link in the full admin sidebar', () => {
    auth.isSimpleMode = false
    const links = renderLinks()
    for (const path of ['/available-channels', '/monitor', '/admin/channels/monitor', '/admin/channels/pricing']) {
      expect(links().filter((link) => link === path)).toHaveLength(1)
    }
  })

  it('renders USDT recharge immediately below recharge as a same-level entry when available', async () => {
    auth.isAdmin = false
    auth.isSimpleMode = false
    auth.user = { id: 21 }
    route.path = '/usdt-deposit'
    app.cachedPublicSettings = { payment_enabled: true }
    checkoutInfo.mockResolvedValue({ data: { crypto_deposit_enabled: true, balance_disabled: false } })

    const wrapper = mount(AppSidebar, { global: { stubs: { RouterLink: RouterLinkStub } } })
    await flushPromises()

    const links = wrapper.findAllComponents(RouterLinkStub)
    const paths = links.map((link) => link.props('to'))
    const rechargeIndex = paths.indexOf('/purchase')
    const usdtIndex = paths.indexOf('/usdt-deposit')
    expect(usdtIndex).toBe(rechargeIndex + 1)
    expect(links[rechargeIndex].element.parentElement).toBe(links[usdtIndex].element.parentElement)
  })
})
