import { flushPromises, mount } from '@vue/test-utils'
import { reactive, nextTick } from 'vue'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import InfiniteCanvasView from '../InfiniteCanvasView.vue'

const mocks = vi.hoisted(() => ({ auth: null as unknown as { user: { id: number } | null; token: string | null } }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => mocks.auth }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('@/components/layout/AppLayout.vue', () => ({ default: { template: '<main><slot /></main>' } }))
type Host = Window & { aivozaCanvasRequest?: (request: Request, userID: number) => Promise<Response> }
const host = window as Host
const token = (id: number, signature = 'test') => `eyJhbGciOiJIUzI1NiJ9.${btoa(JSON.stringify({ user_id: id }))}.${signature}`
beforeEach(() => {
  mocks.auth = reactive({ user: { id: 1 }, token: 'session-1' })
  localStorage.setItem('auth_token', token(1))
  localStorage.setItem('auth_user', JSON.stringify({ id: 1 }))
  // jsdom does not yet implement the browser's AbortSignal.any.
  Object.defineProperty(AbortSignal, 'any', { configurable: true, value: (signals: AbortSignal[]) => {
    const controller = new AbortController()
    for (const signal of signals) {
      if (signal.aborted) controller.abort()
      else signal.addEventListener('abort', () => controller.abort(), { once: true })
    }
    return controller.signal
  } })
})
afterEach(() => { vi.unstubAllGlobals(); localStorage.clear() })

describe('Infinite canvas session bridge', () => {
  it('uses current session credentials only for the same user and site endpoint', async () => {
    const fetcher = vi.fn().mockResolvedValue(new Response('data: test\n\n'))
    vi.stubGlobal('fetch', fetcher)
    const wrapper = mount(InfiniteCanvasView)
    await flushPromises()
    const send = host.aivozaCanvasRequest!
    const request = new Request(`${location.origin}/api/v1/infinite-canvas/groups/7/v1/chat/completions`)
    expect(await (await send(request, 1)).text()).toBe('data: test\n\n')
    expect(fetcher.mock.calls[0][1].headers.get('Authorization')).toBe(`Bearer ${token(1)}`)
    mocks.auth.token = 'refreshed-session'
    localStorage.setItem('auth_token', token(1, 'refreshed'))
    await send(request, 1)
    expect(fetcher.mock.calls[1][1].headers.get('Authorization')).toBe(`Bearer ${token(1, 'refreshed')}`)
    await expect(send(request, 2)).rejects.toThrow('Canvas session changed')
    await expect(send(new Request(`${location.origin}/api/v1/admin/users`), 1)).rejects.toThrow()
    await expect(send(new Request('https://example.test/api/v1/infinite-canvas/bootstrap'), 1)).rejects.toThrow()
    expect(fetcher).toHaveBeenCalledTimes(2)
    const active = fetcher.mock.calls[0][1].signal as AbortSignal
    wrapper.unmount()
    expect(active.aborted).toBe(true)
    expect(host.aivozaCanvasRequest).toBeUndefined()
  })

  it('remounts for account changes and aborts active requests on logout', async () => {
    const fetcher = vi.fn().mockResolvedValue(new Response('{}'))
    vi.stubGlobal('fetch', fetcher)
    const wrapper = mount(InfiniteCanvasView)
    await flushPromises()
    const first = wrapper.get('iframe').element
    await host.aivozaCanvasRequest!(new Request(`${location.origin}/api/v1/infinite-canvas/bootstrap`), 1)
    const signal = fetcher.mock.calls[0][1].signal as AbortSignal
    mocks.auth.user = { id: 2 }
    localStorage.setItem('auth_user', JSON.stringify({ id: 2 }))
    localStorage.setItem('auth_token', token(2))
    expect(signal.aborted).toBe(true)
    await nextTick()
    expect(wrapper.get('iframe').element).not.toBe(first)
    expect(wrapper.get('iframe').attributes('name')).toBe('aivoza-canvas-2')
    await host.aivozaCanvasRequest!(new Request(`${location.origin}/api/v1/infinite-canvas/bootstrap`), 2)
    mocks.auth.token = null
    expect(fetcher.mock.calls[1][1].signal.aborted).toBe(true)
    await nextTick()
    expect(wrapper.find('iframe').exists()).toBe(false)
    wrapper.unmount()
  })

  it('ends the embedded session when another tab changes accounts', async () => {
    const wrapper = mount(InfiniteCanvasView)
    await flushPromises()
    localStorage.setItem('auth_user', JSON.stringify({ id: 2 }))
    window.dispatchEvent(new StorageEvent('storage', { key: 'auth_user' }))
    await nextTick()
    expect(wrapper.find('iframe').exists()).toBe(false)
    expect(wrapper.get('[role="status"]').text()).toContain('imageStudio.sessionChanged')
    wrapper.unmount()
  })
})
