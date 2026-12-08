import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, shallowMount } from '@vue/test-utils'
import ProxiesView from '../ProxiesView.vue'

const { listProxies, getAllWithCount, copyToClipboard } = vi.hoisted(() => ({
  listProxies: vi.fn(),
  getAllWithCount: vi.fn(),
  copyToClipboard: vi.fn()
}))

vi.mock('@/composables/useClipboard', () => ({ useClipboard: () => ({ copyToClipboard }) }))

vi.mock('@/api/admin', () => ({
  adminAPI: { proxies: { list: listProxies, getAllWithCount, getProjectMihomo: vi.fn().mockResolvedValue({}) } }
}))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showError: vi.fn() }) }))
vi.mock('vue-i18n', async () => ({
  ...await vi.importActual<typeof import('vue-i18n')>('vue-i18n'),
  useI18n: () => ({ t: (key: string) => key })
}))

const mountView = () => shallowMount(ProxiesView, {
  attachTo: document.body,
  global: {
    stubs: {
      Teleport: false,
      AppLayout: { template: '<div><slot /></div>' },
      TablePageLayout: {
        template: '<div><slot name="filters" /><slot name="table" /><slot name="pagination" /></div>'
      },
      DataTable: {
        props: ['data'],
        template: '<div><span data-test="rows">{{ data.map(row => row.name).join(",") }}</span><template v-for="row in data"><slot name="cell-address" :row="row" /><slot name="cell-auth" :row="row" /></template></div>'
      },
      Pagination: {
        props: ['page'],
        emits: ['update:page'],
        template: '<button data-test="page" @click="$emit(\'update:page\', 2)">{{ page }}</button>'
      },
      Select: {
        props: ['modelValue', 'options', 'placeholder'],
        emits: ['update:modelValue', 'change'],
        template: `<select :data-filter="placeholder" :value="modelValue"
          @change="$emit('update:modelValue', $event.target.value); $emit('change', $event.target.value)">
          <option v-for="option in options" :key="option.value" :value="option.value">{{ option.label }}</option>
        </select>`
      }
    }
  }
})

let wrapper: ReturnType<typeof mountView>

beforeEach(() => {
  vi.clearAllMocks()
  getAllWithCount.mockResolvedValue([])
  listProxies.mockResolvedValue({ items: [], total: 100, pages: 5 })
})

afterEach(() => wrapper?.unmount())

describe('proxy list filter pagination', () => {
  it('uses shared compact sizing for list and Mihomo actions', async () => {
    wrapper = mountView()
    await flushPromises()
    expect(wrapper.get('.proxy-list-actions').classes()).toContain('table-page-actions')
    expect(wrapper.get('.filter-actions').text()).toContain('admin.proxies.projectMihomo.manage')
  })
  it('exposes password visibility without changing the stored credential', async () => {
    listProxies.mockResolvedValue({ items: [{ id: 1, name: 'proxy', protocol: 'http', host: 'proxy.example.test', port: 8080, password: 'test-secret' }], total: 1, pages: 1 })
    wrapper = mountView()
    await flushPromises()
    const toggle = wrapper.get('button[aria-label="auth.showPassword"]')
    expect(toggle.attributes('aria-pressed')).toBe('false')
    expect(wrapper.text()).not.toContain('test-secret')
    await toggle.trigger('click')
    expect(toggle.attributes('aria-label')).toBe('auth.hidePassword')
    expect(toggle.attributes('aria-pressed')).toBe('true')
    expect(wrapper.text()).toContain('test-secret')
    await toggle.trigger('click')
    expect(wrapper.text()).not.toContain('test-secret')
  })

  it('opens copy formats outside the table and restores focus after Escape or copying', async () => {
    listProxies.mockResolvedValue({ items: [{ id: 1, name: 'proxy', protocol: 'http', host: 'proxy.example.test', port: 8080 }], total: 1, pages: 1 })
    wrapper = mountView()
    await flushPromises()
    const trigger = wrapper.get('button[aria-haspopup="dialog"]')
    await trigger.trigger('click')
    await flushPromises()
    let panel = document.getElementById(trigger.attributes('aria-controls'))!
    expect(panel).not.toBeNull()
    expect(panel.classList.contains('workspace-options')).toBe(true)
    expect(panel.querySelector('button')!.classList.contains('workspace-option')).toBe(true)
    expect(wrapper.element.contains(panel)).toBe(false)
    expect(document.activeElement).toBe(panel.querySelector('button'))
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    await flushPromises()
    expect(trigger.attributes('aria-expanded')).toBe('false')
    expect(document.activeElement).toBe(trigger.element)

    await trigger.trigger('click')
    await flushPromises()
    panel = document.getElementById(trigger.attributes('aria-controls'))!
    panel.querySelector('button')!.click()
    await flushPromises()
    expect(copyToClipboard).toHaveBeenCalledWith('http://proxy.example.test:8080', 'admin.proxies.urlCopied')
    expect(trigger.attributes('aria-expanded')).toBe('false')
    expect(document.activeElement).toBe(trigger.element)
  })

  it('dismisses copy formats when focus moves outside', async () => {
    listProxies.mockResolvedValue({ items: [{ id: 1, name: 'proxy', protocol: 'http', host: 'proxy.example.test', port: 8080 }], total: 1, pages: 1 })
    wrapper = mountView()
    await flushPromises()
    const trigger = wrapper.get('button[aria-haspopup="dialog"]')
    await trigger.trigger('click')
    await flushPromises()
    document.body.dispatchEvent(new FocusEvent('focusin', { bubbles: true }))
    await flushPromises()
    expect(trigger.attributes('aria-expanded')).toBe('false')
  })

  it.each([
    ['protocol', 'admin.proxies.allProtocols', 'socks5', ''],
    ['protocol', 'admin.proxies.allProtocols', '', 'http'],
    ['status', 'admin.proxies.allStatus', 'expired', ''],
    ['status', 'admin.proxies.allStatus', '', 'active']
  ])('starts at page one when changing %s through %s to "%s"', async (field, placeholder, value, initial) => {
    wrapper = mountView()
    await flushPromises()
    const filter = wrapper.get(`select[data-filter="${placeholder}"]`)
    if (initial) {
      await filter.setValue(initial)
      await flushPromises()
    }
    await wrapper.get('[data-test="page"]').trigger('click')
    await flushPromises()
    expect(listProxies.mock.lastCall?.[0]).toBe(2)
    const [, pageSize, previousFilters] = listProxies.mock.lastCall!
    listProxies.mockImplementation(async (page) => ({
      items: page === 1 ? [{ id: 1, name: 'matching-proxy' }] : [],
      total: 1,
      pages: 1
    }))

    await filter.setValue(value)
    await flushPromises()

    expect(listProxies).toHaveBeenLastCalledWith(
      1, pageSize, { ...previousFilters, [field]: value || undefined },
      { signal: expect.any(AbortSignal) }
    )
    expect(wrapper.get('[data-test="page"]').text()).toBe('1')
    expect(wrapper.get('[data-test="rows"]').text()).toBe('matching-proxy')
  })

  it('keeps the current page when refreshing the same filter', async () => {
    wrapper = mountView()
    await flushPromises()
    await wrapper.get('[data-test="page"]').trigger('click')
    await flushPromises()

    await wrapper.get('button[title="common.refresh"]').trigger('click')
    await flushPromises()

    expect(listProxies.mock.lastCall?.[0]).toBe(2)
    expect(wrapper.get('[data-test="page"]').text()).toBe('2')
  })

  it('resets to page one and passes trimmed search query when searching by IP', async () => {
    vi.useFakeTimers()
    try {
      wrapper = mountView()
      await flushPromises()
      await wrapper.get('[data-test="page"]').trigger('click')
      await flushPromises()
      expect(listProxies.mock.lastCall?.[0]).toBe(2)

      listProxies.mockResolvedValueOnce({
        items: [{ id: 10, name: 'ip-matched-proxy' }],
        total: 1,
        pages: 1
      })

      const searchInput = wrapper.get('input[placeholder="admin.proxies.searchProxies"]')
      await searchInput.setValue('  192.168.1.10  ')
      await vi.advanceTimersByTimeAsync(300)
      await flushPromises()

      expect(listProxies).toHaveBeenLastCalledWith(
        1,
        expect.any(Number),
        expect.objectContaining({ search: '192.168.1.10' }),
        { signal: expect.any(AbortSignal) }
      )
      expect(wrapper.get('[data-test="page"]').text()).toBe('1')
      expect(wrapper.get('[data-test="rows"]').text()).toBe('ip-matched-proxy')

      await searchInput.setValue('   ')
      await vi.advanceTimersByTimeAsync(300)
      await flushPromises()

      expect(listProxies).toHaveBeenLastCalledWith(
        1,
        expect.any(Number),
        expect.objectContaining({ search: undefined }),
        { signal: expect.any(AbortSignal) }
      )
    } finally {
      vi.useRealTimers()
    }
  })
})
