import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import RequestCaptureView from '../RequestCaptureView.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import Select from '@/components/common/Select.vue'

const api = vi.hoisted(() => ({
  listTasks: vi.fn(), listRecords: vi.fn(), deleteTask: vi.fn(),
  canStreamExport: () => false, createTask: vi.fn(), stopTask: vi.fn(), exportCapture: vi.fn(),
}))
vi.mock('@/api/admin/requestCaptures', () => api)
vi.mock('@/api', () => ({ adminAPI: {
  users: { list: vi.fn().mockResolvedValue({ items: [{ id: 9, email: 'user@example.test' }], total: 1 }) },
  accounts: { list: vi.fn().mockResolvedValue({ items: [{ id: 12, name: 'Account' }], total: 1 }) },
} }))
vi.mock('@/stores/adminSettings', () => ({ useAdminSettingsStore: () => ({ setRequestCaptureEnabledLocal: vi.fn() }) }))
vi.mock('vue-router', () => ({ useRouter: () => ({ replace: vi.fn() }) }))
vi.mock('vue-i18n', async importOriginal => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key }),
}))

const task = (id: string) => ({ id, target_type: 'user', target_id: 9, target_name: `target-${id}`, status: 'completed', requests: 2, partial: 0, skipped: 0, bytes: 0 })
const wrappers: ReturnType<typeof mount>[] = []
function render() {
  const wrapper = mount(RequestCaptureView, { global: { stubs: {
    AppLayout: { template: '<div><slot /></div>' }, SmartOpsNav: true, ConfirmDialog: true,
  } } })
  wrappers.push(wrapper)
  return wrapper
}
function deletion(wrapper: ReturnType<typeof mount>, index = 0) {
  return wrapper.findAll('button').filter(button => button.text() === 'admin.requestCapture.delete')[index]!
}
beforeEach(() => {
  vi.clearAllMocks()
  api.listTasks.mockResolvedValue({ items: [task('first'), task('second')], has_more: false })
  api.listRecords.mockResolvedValue({ items: [], has_more: false })
  api.deleteTask.mockResolvedValue(undefined)
})
afterEach(() => { wrappers.splice(0).forEach(wrapper => wrapper.unmount()); vi.useRealTimers() })

describe('request capture delete confirmation', () => {
  it('clears the selected target on a type change and submits a numeric account ID', async () => {
    vi.useFakeTimers()
    api.createTask.mockResolvedValue(task('new'))
    const wrapper = render()
    await flushPromises()
    const selects = wrapper.findAllComponents(Select)
    selects[1].vm.$emit('update:modelValue', 9)
    await flushPromises()
    selects[0].vm.$emit('update:modelValue', 'account')
    await flushPromises()
    await vi.advanceTimersByTimeAsync(250)
    expect(selects[1].props('modelValue')).toBe(0)
    expect(selects[1].props('options')).toContainEqual({ value: 12, label: '#12 Account' })
    await wrapper.get('form').trigger('submit')
    expect(api.createTask).not.toHaveBeenCalled()
    selects[1].vm.$emit('update:modelValue', 12)
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(api.createTask).toHaveBeenCalledWith({ target_type: 'account', target_id: 12, duration_minutes: 10, save_media: false })
  })

  it('uses a shared task action and only loads records on selection', async () => {
    const wrapper = render()
    await flushPromises()
    const target = wrapper.findAll('button').find(button => button.text().includes('target-first'))!
    expect(target.classes()).toEqual(expect.arrayContaining(['btn', 'btn-ghost']))
    expect(target.attributes('type')).toBe('button')
    await target.trigger('click')
    await flushPromises()
    expect(api.listRecords).toHaveBeenCalled()
    expect(api.deleteTask).not.toHaveBeenCalled()
    expect(api.createTask).not.toHaveBeenCalled()
  })

  it('cancels without deleting and prevents replacing an open target', async () => {
    const wrapper = render()
    await flushPromises()
    await deletion(wrapper).trigger('click')
    await deletion(wrapper, 1).trigger('click')
    const dialog = wrapper.findComponent(ConfirmDialog)
    expect(dialog.props('show')).toBe(true)
    dialog.vm.$emit('cancel')
    await flushPromises()
    expect(dialog.props('show')).toBe(false)
    expect(api.deleteTask).not.toHaveBeenCalled()
    await deletion(wrapper).trigger('click')
    dialog.vm.$emit('confirm')
    await flushPromises()
    expect(api.deleteTask).toHaveBeenCalledWith('first')
  })

  it('locks duplicate confirmation and cancellation until the request settles', async () => {
    let finish!: () => void
    api.deleteTask.mockImplementation(() => new Promise<void>(resolve => { finish = resolve }))
    const wrapper = render()
    await flushPromises()
    await deletion(wrapper, 1).trigger('click')
    const dialog = wrapper.findComponent(ConfirmDialog)
    dialog.vm.$emit('confirm')
    await flushPromises()
    expect(dialog.props('pending')).toBe(true)
    dialog.vm.$emit('confirm')
    dialog.vm.$emit('cancel')
    await flushPromises()
    expect(api.deleteTask).toHaveBeenCalledTimes(1)
    expect(api.deleteTask).toHaveBeenCalledWith('second')
    expect(dialog.props('show')).toBe(true)
    finish()
    await flushPromises()
    expect(dialog.props('show')).toBe(false)
    expect(dialog.props('pending')).toBe(false)
  })

  it('reports failure and releases the action controls', async () => {
    api.deleteTask.mockRejectedValue(new Error('delete failed'))
    const wrapper = render()
    await flushPromises()
    await deletion(wrapper).trigger('click')
    wrapper.findComponent(ConfirmDialog).vm.$emit('confirm')
    await flushPromises()
    expect(wrapper.get('[role=alert]').text()).toBe('delete failed')
    expect(deletion(wrapper).attributes('disabled')).toBeUndefined()
  })
})
