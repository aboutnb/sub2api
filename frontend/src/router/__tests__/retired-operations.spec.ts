import { describe, expect, it, vi } from 'vitest'

vi.mock('@/stores/auth', () => ({ useAuthStore: () => ({ checkAuth: vi.fn(), isAuthenticated: false }) }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ siteName: 'Aivoza' }) }))
vi.mock('@/stores/adminSettings', () => ({ useAdminSettingsStore: () => ({ customMenuItems: [] }) }))

describe('retired operations routes', () => {
  it('removes direct access while retaining channel pricing and supplier management', async () => {
    const { default: router } = await import('@/router')
    const paths = router.getRoutes().map(route => route.path)
    for (const path of ['/admin/channel-operations', '/admin/priority-scheduling', '/admin/profit-operations']) {
      expect(paths).not.toContain(path)
    }
    for (const path of ['/admin/channels/pricing', '/admin/accounts', '/admin/upstream-channels']) {
      expect(paths).toContain(path)
    }
  })
})
