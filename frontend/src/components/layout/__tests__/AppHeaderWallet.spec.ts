import { defineComponent, nextTick } from 'vue'
import { createPinia } from 'pinia'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import AppHeader from '../AppHeader.vue'
import SupportContact from '../SupportContact.vue'

const getWalletCheckout = vi.hoisted(() => vi.fn().mockResolvedValue({ data: { methods: {}, balance_disabled: false } }))
vi.mock('@/api/payment', () => ({ paymentAPI: { getCheckoutInfo: getWalletCheckout } }))

const state = vi.hoisted(() => ({
  flags: {
    modelPlaza: false,
    userSubscriptions: true,
    subscription: true,
    checkin: true,
    payment: true,
  },
  route: {
    name: 'Dashboard',
    path: '/dashboard',
    params: {},
    meta: { titleKey: 'dashboard.title' },
  },
  router: {
    push: vi.fn(),
  },
  appStore: {
    siteName: 'Aivoza',
    siteLogo: '/flowai-logo-mark.svg',
    siteVersion: '0.2.27',
    currentVersion: '',
    fetchVersion: vi.fn().mockResolvedValue(null),
    mobileOpen: false,
    contactInfo: '',
    docUrl: '',
    cachedPublicSettings: { custom_menu_items: [] },
    toggleMobileSidebar: vi.fn(),
  },
  authStore: {
    user: {
      username: 'wallet-user',
      email: 'wallet@example.test',
      role: 'user',
      balance: 9.06,
      frozen_balance: 1.25,
      avatar_url: '',
    } as Record<string, unknown> | null,
    isSimpleMode: false,
    isAdmin: false,
    logout: vi.fn(),
  },
  onboardingStore: {
    replay: vi.fn(),
  },
  adminSettingsStore: {
    customMenuItems: [],
  },
  paymentStore: {
    configLoaded: true,
    configLoading: false,
    config: {
      enabled: true,
      balance_disabled: false,
    } as Record<string, unknown> | null,
    fetchConfig: vi.fn(),
  },
}))

vi.mock('vue-router', () => ({
  useRoute: () => state.route,
  useRouter: () => state.router,
}))

vi.mock('vue-i18n', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-i18n')>()
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string) => ({
        'common.actions': '常用操作',
        'common.availableBalance': '可用余额',
        'common.frozenBalance': '冻结金额',
        'common.totalBalance': '总余额',
        'nav.recharge': '在线充值',
        'nav.tickets': '工单支持',
        'common.contactSupport': '联系客服',
      })[key] ?? key,
    }),
  }
})

vi.mock('@/stores', () => ({
  useAppStore: () => state.appStore,
  useAuthStore: () => state.authStore,
  useOnboardingStore: () => state.onboardingStore,
  usePaymentStore: () => state.paymentStore,
}))

vi.mock('@/stores/adminSettings', () => ({
  useAdminSettingsStore: () => state.adminSettingsStore,
}))

vi.mock('@/utils/featureFlags', () => ({
  FeatureFlags: {
    modelPlaza: 'modelPlaza',
    userSubscriptions: 'userSubscriptions',
    subscription: 'subscription',
    checkin: 'checkin',
    payment: 'payment',
  },
  isFeatureFlagEnabled: (flag: keyof typeof state.flags) => state.flags[flag],
  resolveFeatureFlag: (_settings: unknown, flag: keyof typeof state.flags) => state.flags[flag],
}))

const RouterLinkStub = defineComponent({
  name: 'RouterLink',
  inheritAttrs: true,
  props: {
    to: {
      type: [String, Object],
      required: true,
    },
  },
  computed: {
    href(): string {
      return typeof this.to === 'string'
        ? this.to
        : String((this.to as { path?: string }).path ?? '')
    },
  },
  template: '<a :href="href"><slot /></a>',
})

const childStubs = {
  Transition: true,
  AnnouncementBell: defineComponent({ template: '<span data-testid="announcement-stub" />' }),
  SubscriptionProgressMini: defineComponent({ template: '<span data-testid="subscription-stub" />' }),
  CheckinShortcut: defineComponent({ template: '<span data-testid="checkin-stub" />' }),
  LocaleSwitcher: defineComponent({ template: '<span data-testid="locale-stub" />' }),
  Icon: defineComponent({ template: '<span aria-hidden="true" />' }),
  RouterLink: RouterLinkStub,
}

let wrapper: VueWrapper | null = null

function mountHeader() {
  wrapper = mount(AppHeader, {
    attachTo: document.body,
    global: { plugins: [createPinia()], stubs: childStubs },
  })
  return wrapper
}

beforeEach(() => {
  state.appStore.siteLogo = '/flowai-logo-mark.svg'
  state.appStore.contactInfo = ''
  state.route.path = '/dashboard'
  state.flags.modelPlaza = false
  state.flags.userSubscriptions = true
  state.flags.checkin = true
  state.flags.payment = true
  state.authStore.user = {
    username: 'wallet-user',
    email: 'wallet@example.test',
    role: 'user',
    balance: 9.06,
    frozen_balance: 1.25,
    avatar_url: '',
  }
  state.authStore.isSimpleMode = false
  state.authStore.isAdmin = false
  state.paymentStore.configLoaded = true
  state.paymentStore.configLoading = false
  state.paymentStore.config = { enabled: true, balance_disabled: false }
  state.paymentStore.fetchConfig.mockReset()
  state.paymentStore.fetchConfig.mockResolvedValue(state.paymentStore.config)
  state.router.push.mockReset()
})

afterEach(() => {
  wrapper?.unmount()
  wrapper = null
  document.body.innerHTML = ''
  vi.restoreAllMocks()
})

describe('AppHeader branding', () => {
  it.each([false, true])('renders the A1 logo beside the site name and version (admin=%s)', (admin) => {
    state.authStore.isAdmin = admin
    const brand = mountHeader().get('.rose-header-brand')
    expect(brand.get('.rose-header-logo').attributes('src')).toBe('/home-art/aivoza.svg')
    expect(brand.get('.rose-header-name').text()).toBe('Aivoza')
    expect(brand.get('a').attributes('href')).toBe(admin ? '/admin/dashboard' : '/dashboard')
    expect(brand.get('[data-testid="header-version"]').text()).toContain('v0.2.27')
  })

  it('respects an uploaded site logo instead of the default', () => {
    state.appStore.siteLogo = '/uploads/flowai-logo-mark.svg'
    expect(mountHeader().get('.rose-header-logo').attributes('src')).toBe(state.appStore.siteLogo)
  })
})

describe('AppHeader wallet and recharge control', () => {
  it('keeps the admin version beside the single header brand and opens its details', async () => {
    state.authStore.isAdmin = true
    state.route.path = '/admin/dashboard'
    const mounted = mountHeader()
    await flushPromises()

    expect(mounted.findAll('.rose-header-brand')).toHaveLength(1)
    expect(mounted.findAll('.rose-header-name')).toHaveLength(1)
    const version = mounted.get('.rose-header-brand [data-testid="header-version"]')
    const trigger = version.get('button')
    expect(trigger.text()).toContain('v0.2.27')
    await trigger.trigger('click')
    expect(trigger.attributes('aria-expanded')).toBe('true')
    expect(version.text()).toContain('version.currentVersion')
  })

  it('does not add the admin version control to the regular user header', () => {
    const version = mountHeader().get('[data-testid="header-version"]')
    expect(version.text()).toBe('v0.2.27')
    expect(version.find('button').exists()).toBe(false)
  })

  it('keeps recharge hidden while payment configuration is loading or failed', async () => {
    let finishRequest: (value: null) => void = () => undefined
    state.paymentStore.configLoaded = false
    state.paymentStore.config = null
    state.paymentStore.fetchConfig.mockReturnValue(new Promise<null>((resolve) => {
      finishRequest = resolve
    }))

    const mounted = mountHeader()

    expect(state.paymentStore.fetchConfig).toHaveBeenCalledOnce()
    await mounted.get('[data-testid="header-balance"]').trigger('click')
    expect(mounted.find('#header-balance-details a[href="/purchase"]').exists()).toBe(false)

    finishRequest(null)
    await flushPromises()

    expect(mounted.find('#header-balance-details a[href="/purchase"]').exists()).toBe(false)
  })

  it.each([
    ['the global payment flag is disabled', { paymentFlag: false }],
    ['payment configuration is not loaded', { configLoaded: false }],
    ['the payment system is disabled', { enabled: false }],
    ['balance recharge is disabled', { balanceDisabled: true }],
    ['the account uses simple mode', { simpleMode: true }],
  ])('hides recharge when %s', async (_description, override) => {
    state.flags.payment = override.paymentFlag ?? true
    state.paymentStore.configLoaded = override.configLoaded ?? true
    state.paymentStore.config = {
      enabled: override.enabled ?? true,
      balance_disabled: override.balanceDisabled ?? false,
    }
    state.authStore.isSimpleMode = override.simpleMode ?? false

    const mounted = mountHeader()

    await mounted.get('[data-testid="header-balance"]').trigger('click')
    expect(mounted.find('#header-balance-details a[href="/purchase"]').exists()).toBe(false)
  })

  it('shows online recharge only inside the expanded wallet', async () => {
    const wallet = mountHeader().get('[data-testid="header-wallet"]')
    expect(wallet.attributes('aria-label')).toBe('可用余额: $9.06')
    expect(wallet.find('a[href="/purchase"]').exists()).toBe(false)
    await wallet.get('[data-testid="header-balance"]').trigger('click')
    const recharge = wallet.get('#header-balance-details a[href="/purchase"]')
    expect(recharge.text()).toBe('在线充值')
    expect(recharge.classes()).toContain('min-h-11')
  })

  it('prefers the HD deposit route while preserving the legacy USDT shortcut fallback', async () => {
    const mounted = mountHeader()
    const trigger = mounted.get('[data-testid="header-balance"]')
    const methods = { usdt_polygon: { available: true } }
    for (const [data, expectedRoute] of [
      [{ methods: {}, balance_disabled: false, crypto_deposit_enabled: true }, '/usdt-deposit'],
      [{ methods, balance_disabled: false }, '/purchase?method=usdt'],
      [{ methods, balance_disabled: false, crypto_deposit_enabled: true }, '/usdt-deposit'],
      [{ methods: { wxpay: {} }, balance_disabled: false }, null],
      [{ methods, balance_disabled: true, crypto_deposit_enabled: true }, null],
      [{ methods: { wxpay: {} }, balance_disabled: false }, null],
    ] as const) {
      getWalletCheckout.mockResolvedValueOnce({ data })
      await trigger.trigger('click')
      await flushPromises()
      const links = mounted.get('#header-balance-details').findAll('a').map(link => link.attributes('href'))
      expect(links.filter(link => link?.includes('method=usdt') || link === '/usdt-deposit')).toEqual(
        expectedRoute ? [expectedRoute] : [],
      )
      expect(links).toEqual(expect.arrayContaining(['/redeem', '/orders']))
      await trigger.trigger('click')
    }
  })

  it('toggles the labelled balance details and reports disclosure state', async () => {
    const mounted = mountHeader()
    const trigger = mounted.get('[data-testid="header-balance"]')

    expect(trigger.attributes('aria-expanded')).toBe('false')
    expect(trigger.attributes('aria-controls')).toBe('header-balance-details')
    expect(mounted.find('#header-balance-details').exists()).toBe(false)

    await trigger.trigger('click')

    expect(trigger.attributes('aria-expanded')).toBe('true')
    const details = mounted.get('#header-balance-details')
    expect(details.attributes('role')).toBe('region')
    expect(details.attributes('aria-labelledby')).toBe('header-balance-trigger')
    expect(details.text()).toContain('$9.06')
    expect(details.text()).toContain('$1.25')
    expect(details.text()).toContain('$10.31')

    await trigger.trigger('click')
    expect(trigger.attributes('aria-expanded')).toBe('false')
    expect(mounted.find('#header-balance-details').exists()).toBe(false)
  })

  it('closes balance details with Escape and restores focus to the trigger', async () => {
    vi.spyOn(window, 'requestAnimationFrame').mockImplementation((callback) => {
      callback(0)
      return 1
    })
    const mounted = mountHeader()
    const trigger = mounted.get<HTMLButtonElement>('[data-testid="header-balance"]')

    await trigger.trigger('click')
    const details = mounted.get('#header-balance-details')
    await details.trigger('keydown', { key: 'Escape' })
    await nextTick()

    expect(mounted.find('#header-balance-details').exists()).toBe(false)
    expect(trigger.attributes('aria-expanded')).toBe('false')
    expect(document.activeElement).toBe(trigger.element)
  })
})


describe('AppHeader support navigation', () => {
  it('preserves the standalone contact trigger on profile and redemption pages', async () => {
    wrapper = mount(SupportContact, {
      props: { contactInfo: 'support@example.test' },
      attachTo: document.body,
      global: { plugins: [createPinia()], stubs: childStubs },
    })
    await wrapper.get('[data-testid="header-contact"]').trigger('click')
    await flushPromises()
    expect(document.body.querySelector('[role="dialog"]')?.textContent).toContain('support@example.test')
  })

  it('keeps ticket support in the primary row with an active route label', () => {
    state.route.path = '/tickets'
    const mounted = mountHeader()
    const link = mounted.get('[data-testid="header-ticket-support"]')

    expect(link.attributes('href')).toBe('/tickets')
    expect(link.attributes('aria-current')).toBe('page')
    expect(link.attributes('aria-label')).toBe('工单支持')
    expect(mounted.get('[data-testid="header-primary-actions"]').element.contains(link.element)).toBe(true)
  })

  it.each([false, true])('opens contact support from the avatar menu and restores focus (admin=%s)', async (admin) => {
    state.authStore.isAdmin = admin
    state.appStore.contactInfo = 'support@example.test'
    const mounted = mountHeader()
    const avatar = mounted.get('#app-user-menu-trigger')

    expect(mounted.find('[data-testid="header-contact"]').exists()).toBe(false)
    await avatar.trigger('click')
    const menu = mounted.get('#app-user-menu')
    const items = menu.findAll('a, button')
    const keysAt = items.findIndex(item => item.attributes('href') === '/keys')
    expect(items[keysAt + 1].attributes('data-testid')).toBe('header-contact')

    await mounted.get('[data-testid="header-contact"]').trigger('click')
    await flushPromises()
    expect(mounted.find('#app-user-menu').exists()).toBe(false)
    const dialog = document.body.querySelector<HTMLElement>('[role="dialog"]')
    expect(dialog?.textContent).toContain('support@example.test')
    expect(dialog?.contains(document.activeElement)).toBe(true)

    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    await flushPromises()
    expect(document.body.querySelector('[role="dialog"]')).toBeNull()
    expect(document.activeElement).toBe(avatar.element)
  })
})
