import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import EmailBroadcastsView from '../EmailBroadcastsView.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import Select from '@/components/common/Select.vue'

const api = vi.hoisted(() => ({
  list: vi.fn(), estimate: vi.fn(), create: vi.fn(), cancel: vi.fn(), retryFailed: vi.fn(),
}))
vi.mock('@/api/admin', () => ({ adminAPI: { emailBroadcasts: api, groups: { getAll: async () => [] } } }))
vi.mock('@/stores', () => ({ useAppStore: () => ({ showSuccess: vi.fn(), showError: vi.fn() }) }))
vi.mock('vue-i18n', async (importOriginal) => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key, locale: { value: 'zh' } }),
}))

function render() {
  return mount(EmailBroadcastsView, { global: { stubs: {
    AppLayout: { template: '<main><slot /></main>' },
    BaseDialog: { props: ['show'], template: '<div v-if="show"><slot /><slot name="footer" /></div>' },
    ConfirmDialog: true, Icon: true, Pagination: true, RouterLink: true,
  } } })
}

describe('email broadcast confirmations', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    api.list.mockResolvedValue({ items: [], total: 0 })
    api.estimate.mockResolvedValue({ eligible_recipients: 3 })
    api.create.mockResolvedValue({})
  })
  afterEach(() => vi.restoreAllMocks())

  it('updates preset and audience estimates without creating or sending a task', async () => {
    const wrapper = render()
    await flushPromises()
    await wrapper.findAll('button').find(button => button.text().includes('admin.emailBroadcasts.newTask'))!.trigger('click')
    await flushPromises()
    const choose = async (id: string, value: string) => {
      const select = wrapper.findAllComponents(Select).find(s => s.props('id') === id)!
      select.vm.$emit('update:modelValue', value)
      select.vm.$emit('change', value)
      await flushPromises()
    }
    await choose('broadcast-preset', 'reactivation')
    expect(api.estimate).toHaveBeenLastCalledWith(expect.objectContaining({ mode: 'inactive', inactive_days: 7 }))
    await choose('broadcast-audience-mode', 'role')
    await choose('broadcast-audience-role', 'admin')
    expect(api.estimate).toHaveBeenLastCalledWith({ mode: 'role', roles: ['admin'] })
    await choose('broadcast-test-locale', 'en')
    expect(wrapper.findAllComponents(Select).find(s => s.props('id') === 'broadcast-test-locale')!.props('modelValue')).toBe('en')
    expect(api.create).not.toHaveBeenCalled()
    expect(wrapper.getComponent(ConfirmDialog).props('show')).toBe(false)
    wrapper.unmount()
  })

  it.each(['cancel', 'retry'] as const)('confirms %s for the selected task only', async (action) => {
    api.list.mockResolvedValue({ items: [{
      id: 42, title: 'Reviewed task', variables: {},
      status: action === 'cancel' ? 'scheduled' : 'partially_failed',
      failed_count: 1, sent_count: 0, total_recipients: 3,
      scheduled_at: '2026-11-28T00:00:00Z', audience: { mode: 'all' },
    }], total: 1 })
    api.cancel.mockResolvedValue({})
    api.retryFailed.mockResolvedValue({ retried_recipients: 1 })
    const wrapper = render()
    await flushPromises()
    const label = action === 'cancel' ? 'cancel' : 'retryFailed'
    await wrapper.get(`[aria-label="admin.emailBroadcasts.${label}"]`).trigger('click')
    const dialog = wrapper.getComponent(ConfirmDialog)
    expect(dialog.props('message')).toContain('Reviewed task')
    expect(dialog.props('danger')).toBe(action === 'cancel')
    const operation = action === 'cancel' ? api.cancel : api.retryFailed
    expect(operation).not.toHaveBeenCalled()
    dialog.vm.$emit('confirm')
    await flushPromises()
    expect(operation).toHaveBeenCalledWith(42)
    expect(dialog.props('show')).toBe(false)
    wrapper.unmount()
  })

  it('does not create a task before confirmation or after cancelling', async () => {
    const wrapper = render()
    await flushPromises()
    const createButton = wrapper.findAll('button').find(button => button.text().includes('admin.emailBroadcasts.newTask'))!
    await createButton.trigger('click')
    await flushPromises()
    await wrapper.get('form').trigger('submit')
    const dialog = wrapper.getComponent(ConfirmDialog)
    expect(dialog.props('show')).toBe(true)
    expect(api.create).not.toHaveBeenCalled()
    dialog.vm.$emit('cancel')
    await flushPromises()
    expect(dialog.props('show')).toBe(false)
    expect(api.create).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('runs a confirmed task once and locks cancellation while pending', async () => {
    let resolve!: () => void
    api.create.mockImplementation(() => new Promise<void>(done => { resolve = done }))
    const wrapper = render()
    await flushPromises()
    await wrapper.findAll('button').find(button => button.text().includes('admin.emailBroadcasts.newTask'))!.trigger('click')
    await flushPromises()
    await wrapper.get('form').trigger('submit')
    const dialog = wrapper.getComponent(ConfirmDialog)
    dialog.vm.$emit('confirm')
    await flushPromises()
    expect(dialog.props('pending')).toBe(true)
    dialog.vm.$emit('confirm')
    dialog.vm.$emit('cancel')
    await flushPromises()
    expect(dialog.props('show')).toBe(true)
    expect(api.create).toHaveBeenCalledTimes(1)
    expect(api.create.mock.calls[0][0]).toMatchObject({ audience: { mode: 'all' }, event: 'system.broadcast' })
    resolve()
    await flushPromises()
    expect(dialog.props('show')).toBe(false)
    expect(wrapper.find('form').exists()).toBe(false)
    wrapper.unmount()
  })
})
