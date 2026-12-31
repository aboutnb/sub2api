import { beforeAll, beforeEach, describe, expect, it, vi } from 'vitest'
import type { RouteRecordRaw } from 'vue-router'

type NavigationGuard = (
  to: Record<string, any>,
  from: Record<string, any>,
  next: ReturnType<typeof vi.fn>
) => Promise<void>

const routerHarness = vi.hoisted(() => ({
  guard: null as NavigationGuard | null,
  scroll: vi.fn(),
  routes: [] as RouteRecordRaw[],
}))

const authStore = vi.hoisted(() => ({
  checkAuth: vi.fn(),
  isAuthenticated: true,
  isAdmin: false,
  isSimpleMode: false,
  hasPendingAuthSession: false,
}))

const appStore = vi.hoisted(() => ({
  siteName: 'Sub2API',
  backendModeEnabled: false,
  publicSettingsLoaded: false,
  cachedPublicSettings: null as null | {
    payment_enabled?: boolean
    qq_transfer_enabled?: boolean
    lottery_enabled?: boolean
    risk_control_enabled?: boolean
    user_subscriptions_enabled?: boolean
    subscription_enabled?: boolean
    custom_menu_items?: []
  },
  fetchPublicSettings: vi.fn(),
}))

vi.mock('vue-router', () => ({
  createWebHistory: vi.fn(() => ({})),
  createRouter: vi.fn(({ routes, scrollBehavior }) => ({
    beforeEach: vi.fn((guard: NavigationGuard) => {
      routerHarness.guard = guard
      routerHarness.scroll = scrollBehavior
      routerHarness.routes = routes
    }),
    afterEach: vi.fn(),
    onError: vi.fn(),
  })),
}))

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => authStore,
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => appStore,
}))

vi.mock('@/stores/adminSettings', () => ({
  useAdminSettingsStore: () => ({ customMenuItems: [] }),
}))

vi.mock('@/stores/adminCompliance', () => ({
  useAdminComplianceStore: () => ({
    initialized: true,
    fetchStatus: vi.fn(),
    requireAcknowledgement: vi.fn(),
  }),
}))

vi.mock('@/composables/useNavigationLoading', () => ({
  useNavigationLoadingState: () => ({
    startNavigation: vi.fn(),
    endNavigation: vi.fn(),
    isLoading: { value: false },
  }),
}))

vi.mock('@/composables/useRoutePrefetch', () => ({
  useRoutePrefetch: () => ({
    triggerPrefetch: vi.fn(),
    cancelPendingPrefetch: vi.fn(),
    resetPrefetchState: vi.fn(),
  }),
}))

function createDeferred<T>() {
  let resolve!: (value: T | PromiseLike<T>) => void
  const promise = new Promise<T>((resolvePromise) => {
    resolve = resolvePromise
  })
  return { promise, resolve }
}

function runGuard(meta: Record<string, unknown>, path: string, query = {}, hash = '') {
  if (!routerHarness.guard) {
    throw new Error('router guard was not registered')
  }

  const next = vi.fn()
  const navigation = routerHarness.guard(
    {
      path,
      query,
      hash,
      fullPath: path,
      name: 'FeatureRoute',
      params: {},
      meta: { requiresAuth: true, ...meta },
    },
    {},
    next
  )
  return { navigation, next }
}

describe('feature route guard', () => {
  beforeAll(async () => {
    await import('@/router')
  })

  beforeEach(() => {
    authStore.isAuthenticated = true
    authStore.isAdmin = false
    authStore.isSimpleMode = false
    appStore.publicSettingsLoaded = false
    appStore.cachedPublicSettings = null
    appStore.fetchPublicSettings.mockReset()
  })

  it('reserves the compact header clearance when jumping back to the client strip', () => {
    const strip = document.createElement('section')
    strip.id = 'av-models'
    strip.style.scrollMarginTop = '78px'
    document.body.appendChild(strip)
    try {
      const home = { name: 'Home', hash: '#av-models' }
      expect(routerHarness.scroll(home, {}, null)).toEqual({ el: '#av-models', top: 78 })
      expect(routerHarness.scroll(home, {}, { top: 240 })).toEqual({ top: 240 })
    } finally {
      strip.remove()
    }
  })

  it('restores history before following known homepage anchors and ignores hashes on other routes', () => {
    const scroll = routerHarness.scroll
    const home = { name: 'Home', hash: '#av-quickstart' }
    expect(scroll(home, {}, null)).toEqual({ el: '#av-quickstart' })
    expect(scroll({ ...home, hash: '#av-models' }, {}, null)).toEqual({ el: '#av-models' })
    expect(scroll(home, {}, { top: 125, left: 0 })).toEqual({ top: 125, left: 0 })
    expect(scroll({ ...home, name: 'Dashboard' }, {}, null)).toEqual({ top: 0 })
    expect(scroll({ ...home, hash: '#unknown' }, {}, null)).toEqual({ top: 0 })
  })

  it('keeps lottery routes without standalone activity management', () => {
    const paths = routerHarness.routes.map(item => item.path)
    expect(paths).toContain('/lottery')
    expect(paths).toContain('/admin/lottery')
    expect(paths).not.toContain('/lottery-activities')
    expect(paths).not.toContain('/admin/lottery-activities')
  })

  it('keeps QQ coupon management admin-only and independent of checkout and QQ transfer flags', async () => {
    const path = '/admin/qqbot/coupons'
    const route = routerHarness.routes.find(item => item.path === path)
    expect(route?.meta).toMatchObject({ requiresAuth: true, requiresAdmin: true, titleKey: 'coupon.adminTitle' })
    expect(routerHarness.routes.find(item => item.path === '/admin/payment/coupons')?.redirect).toBe(path)
    appStore.publicSettingsLoaded = true
    appStore.cachedPublicSettings = { payment_enabled: false, qq_transfer_enabled: false }

    authStore.isAuthenticated = false
    const guest = runGuard(route!.meta!, path)
    await guest.navigation
    expect(guest.next).toHaveBeenCalledWith({ path: '/login', query: { redirect: path } })
    authStore.isAuthenticated = true
    const user = runGuard(route!.meta!, path)
    await user.navigation
    expect(user.next).toHaveBeenCalledWith('/dashboard')
    authStore.isAdmin = true
    authStore.isSimpleMode = true
    const admin = runGuard(route!.meta!, path)
    await admin.navigation
    expect(admin.next).toHaveBeenCalledWith()
  })

  it.each([
    [{ tab: 'coupons' }, '', true],
    [{ tab: 'payment', section: 'coupons' }, '', true],
    [{ tab: 'payment' }, '#coupon-enabled', true],
    [{ tab: 'payment' }, '', false],
    [{ tab: 'payment' }, '#providers', false],
  ] as const)('only redirects explicit coupon bookmarks: %o %s', async (query, hash, redirects) => {
    authStore.isAdmin = true
    const { navigation, next } = runGuard({ requiresAdmin: true }, '/admin/settings', query, hash)
    await navigation
    if (redirects) expect(next).toHaveBeenCalledWith({ path: '/admin/qqbot/coupons', replace: true })
    else expect(next).toHaveBeenCalledWith()
  })

  it.each([
    ['/qq-community/transfer', 'qq_transfer_enabled'],
    ['/lottery', 'lottery_enabled'],
  ])('refreshes and gates %s using its independent switch', async (path, key) => {
    for (const enabled of [undefined, false, true]) {
      appStore.fetchPublicSettings.mockImplementation(async () => {
        appStore.cachedPublicSettings = { [key]: enabled }
        return appStore.cachedPublicSettings
      })
      const { navigation, next } = runGuard({}, path)
      await navigation
      expect(appStore.fetchPublicSettings).toHaveBeenCalledWith(true)
      if (enabled) expect(next).toHaveBeenCalledWith()
      else expect(next).toHaveBeenCalledWith('/dashboard')
    }
  })

  it('waits for the first public-settings request before deciding payment access', async () => {
    const deferred = createDeferred<{ payment_enabled: boolean }>()
    appStore.fetchPublicSettings.mockImplementation(async () => {
      const settings = await deferred.promise
      appStore.cachedPublicSettings = settings
      appStore.publicSettingsLoaded = true
      return settings
    })

    const { navigation, next } = runGuard({ requiresPayment: true }, '/purchase')

    await vi.waitFor(() => expect(appStore.fetchPublicSettings).toHaveBeenCalledTimes(1))
    expect(next).not.toHaveBeenCalled()

    deferred.resolve({ payment_enabled: true })
    await navigation
    expect(next).toHaveBeenCalledOnce()
    expect(next).toHaveBeenCalledWith()
  })

  it.each([
    ['payment', { requiresPayment: true }, '/purchase'],
    ['risk control', { requiresRiskControl: true }, '/admin/risk-control'],
    ['user subscriptions', { requiresUserSubscriptions: true }, '/subscriptions'],
    ['subscription', { requiresSubscription: true }, '/subscriptions'],
  ])('does not treat a failed %s settings load as explicitly disabled', async (_name, meta, path) => {
    authStore.isAdmin = meta.requiresRiskControl === true
    appStore.fetchPublicSettings.mockResolvedValue(null)

    const { navigation, next } = runGuard(meta, path)
    await navigation

    expect(appStore.publicSettingsLoaded).toBe(false)
    expect(next).toHaveBeenCalledOnce()
    expect(next).toHaveBeenCalledWith()
  })

  it.each([
    ['payment', { requiresPayment: true }, { payment_enabled: false }, '/dashboard'],
    [
      'risk control',
      { requiresRiskControl: true },
      { risk_control_enabled: false },
      '/admin/settings',
    ],
    [
      'user subscriptions',
      { requiresUserSubscriptions: true },
      { user_subscriptions_enabled: false },
      '/dashboard',
    ],
    ['subscription', { requiresSubscription: true }, { subscription_enabled: false }, '/dashboard'],
  ])('redirects when loaded settings explicitly disable %s', async (_name, meta, settings, target) => {
    authStore.isAdmin = meta.requiresRiskControl === true
    appStore.cachedPublicSettings = settings
    appStore.publicSettingsLoaded = true

    const { navigation, next } = runGuard(meta, '/feature')
    await navigation

    expect(appStore.fetchPublicSettings).not.toHaveBeenCalled()
    expect(next).toHaveBeenCalledOnce()
    expect(next).toHaveBeenCalledWith(target)
  })
})


describe('subscription route guard (opt-out flag)', () => {
  beforeEach(() => {
    authStore.isAdmin = false
    authStore.isSimpleMode = false
    appStore.publicSettingsLoaded = true
    appStore.fetchPublicSettings.mockReset()
  })

  it.each([
    ['missing key', {}],
    ['explicit true', { subscription_enabled: true }],
  ])('lets /subscriptions through when the flag is %s', async (_name, settings) => {
    appStore.cachedPublicSettings = settings

    const { navigation, next } = runGuard({ requiresSubscription: true }, '/subscriptions')
    await navigation

    expect(next).toHaveBeenCalledOnce()
    expect(next).toHaveBeenCalledWith()
  })

  it('sends admins to the admin dashboard when subscriptions are disabled', async () => {
    authStore.isAdmin = true
    appStore.cachedPublicSettings = { subscription_enabled: false }

    const { navigation, next } = runGuard({ requiresSubscription: true }, '/subscriptions')
    await navigation

    expect(next).toHaveBeenCalledWith('/admin/dashboard')
  })
})
