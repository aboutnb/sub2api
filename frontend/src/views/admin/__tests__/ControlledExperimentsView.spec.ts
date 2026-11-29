import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import ControlledExperimentsView from '../ControlledExperimentsView.vue'
import Select from '@/components/common/Select.vue'

const api = vi.hoisted(() => ({ catalog: vi.fn(), list: vi.fn(), create: vi.fn(), start: vi.fn() }))
vi.mock('@/api/admin/controlledExperiments', () => ({ controlledExperimentsAPI: api }))
vi.mock('@/api/admin/accounts', async importOriginal => ({
  ...await importOriginal<typeof import('@/api/admin/accounts')>(),
  list: vi.fn().mockResolvedValue({ items: [{ id: 42, name: 'Test account' }], total: 1 }),
}))
vi.mock('vue-i18n', async importOriginal => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key, te: () => false }),
}))
let wrapper: VueWrapper
beforeEach(() => {
  vi.clearAllMocks()
  api.catalog.mockResolvedValue({ tasks: [
    { id: 'screen-task', split: 'screen', max_turns: 2, category: 'reasoning', family: 'test', prompt: 'Question' },
    { id: 'confirm-task', split: 'confirm', max_turns: 3, category: 'reasoning', family: 'test', prompt: 'Question' },
  ] })
  api.list.mockResolvedValue([])
  api.create.mockRejectedValue(new Error('offline'))
})
afterEach(() => wrapper?.unmount())
async function render() {
  wrapper = mount(ControlledExperimentsView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' }, SmartOpsNav: true } } })
  await flushPromises()
  return wrapper
}
describe('controlled experiment configuration', () => {
  it('prevents creating a draft without an account', async () => {
    const view = await render()
    expect(view.get('[data-testid="experiment-create"]').attributes('disabled')).toBeDefined()
    await view.get('form').trigger('submit')
    expect(api.create).not.toHaveBeenCalled()
  })
  it('switches task sets and preserves numeric account IDs without starting a run', async () => {
    const view = await render()
    view.getComponent('[data-testid="experiment-account"]').vm.$emit('update:modelValue', 42)
    view.getComponent('[data-testid="experiment-split"]').vm.$emit('update:modelValue', 'confirm')
    const channel = view.findAllComponents(Select).find(control => control.props('ariaLabel') === 'controlledExperiments.channel 1')!
    channel.vm.$emit('update:modelValue', 'native_ws')
    await flushPromises()
    expect(view.get('[data-testid="experiment-ws-prerequisite"]').exists()).toBe(true)
    await view.get('form').trigger('submit')
    await flushPromises()
    expect(api.create).toHaveBeenCalledWith(expect.objectContaining({
      split: 'confirm', task_ids: ['confirm-task'], routes: [{ account_id: 42, channel: 'native_ws' }],
    }))
    expect(api.start).not.toHaveBeenCalled()
    expect(view.get('[role="alert"]').text()).toBe('offline')
    expect(view.getComponent('[data-testid="experiment-account"]').props('modelValue')).toBe(42)
  })
})
