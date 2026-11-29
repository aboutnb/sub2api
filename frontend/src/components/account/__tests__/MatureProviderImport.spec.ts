import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import MatureProviderImport from '../MatureProviderImport.vue'
import Select from '@/components/common/Select.vue'

const mocks = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn(), list: vi.fn() }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('@/api/client', () => ({ default: { get: mocks.get, post: mocks.post } }))
vi.mock('@/api/admin/matureProviders', () => ({ listProviders: mocks.list, refreshProvider: vi.fn() }))

describe('MatureProviderImport dialog', () => {
  const wrappers: ReturnType<typeof mount>[] = []
  beforeEach(() => {
    vi.clearAllMocks()
    mocks.list.mockResolvedValue({ items: [{ id: 1, name: 'Supplier', has_credential: true, revision: 7 }], total: 1 })
    mocks.get.mockImplementation((url: string) => Promise.resolve({ data: url.endsWith('/groups')
      ? { groups: [{ id: 'g1', name: 'Group', key_name: 'Generated key' }] }
      : { keys: [] } }))
  })
  afterEach(() => { wrappers.splice(0).forEach(wrapper => wrapper.unmount()) })

  async function open() {
    const wrapper = mount(MatureProviderImport, { props: { platform: 'openai' }, attachTo: document.body, global: { stubs: { teleport: true } } })
    wrappers.push(wrapper)
    await flushPromises()
    const provider = wrapper.findComponent(Select)
    provider.vm.$emit('update:modelValue', 1)
    provider.vm.$emit('change', 1)
    await flushPromises()
    for (const testId of ['provider-choice', 'provider-key-choice']) {
      const trigger = wrapper.get(`[data-testid="${testId}"] [role="combobox"]`)
      expect(trigger.attributes('aria-label')).toBeTruthy()
      expect(trigger.attributes('type')).toBe('button')
    }
    await wrapper.get('[data-testid="provider-key-new"]').trigger('click')
    await flushPromises()
    return wrapper
  }

  it('opens a named shared dialog and closes on Escape without creating a key', async () => {
    const wrapper = await open()
    const dialog = wrapper.get('[role="dialog"]')
    expect(wrapper.get(`#${dialog.attributes('aria-labelledby')}`).text()).toBe('matureProviders.createKey')
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    await flushPromises()
    expect(wrapper.find('[role="dialog"]').exists()).toBe(false)
    expect(mocks.post).not.toHaveBeenCalled()
  })

  it('requires confirmation and prevents Escape dismissal during creation', async () => {
    const wrapper = await open()
    let resolve!: (value: unknown) => void
    mocks.post.mockReturnValue(new Promise(done => { resolve = done }))
    const create = wrapper.findAll('button').find(button => button.text() === 'matureProviders.create')!
    expect(create.attributes('disabled')).toBeDefined()
    const group = wrapper.findAllComponents(Select).find(s => s.attributes('data-testid') === 'provider-group-choice')!
    group.vm.$emit('update:modelValue', 'g1')
    group.vm.$emit('change', 'g1')
    await wrapper.get('input[type="checkbox"]').setValue(true)
    await create.trigger('click')
    expect(mocks.post).toHaveBeenCalledWith('/admin/providers/1/keys', { group_id: 'g1', revision: 7, confirm: true }, expect.any(Object))
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    await flushPromises()
    expect(wrapper.get('[role="dialog"]').attributes('aria-busy')).toBe('true')
    resolve({ data: { key_id: 'key1' } })
    await flushPromises()
    expect(wrapper.find('[role="dialog"]').exists()).toBe(false)
  })
})
