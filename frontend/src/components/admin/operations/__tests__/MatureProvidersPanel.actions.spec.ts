import { mount, flushPromises } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import MatureProvidersPanel from '../MatureProvidersPanel.vue'
import Select from '@/components/common/Select.vue'

const api = vi.hoisted(() => ({ listProviders: vi.fn(), saveProvider: vi.fn(), refreshProvider: vi.fn(), deleteProvider: vi.fn() }))
vi.mock('@/api/admin/matureProviders', () => api)
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

describe('Supplier action toolbar', () => {
  it('applies status on search and switches credential fields without saving the draft', async () => {
    api.listProviders.mockResolvedValue({ items: [], total: 0 })
    const wrapper = mount(MatureProvidersPanel, { props: { passive: true }, global: { stubs: {
      ProviderPricingCheck: true,
      BaseDialog: { props: ['show'], template: '<div v-if="show"><slot /><slot name="footer" /></div>' }
    } } })
    await flushPromises()
    const calls = api.listProviders.mock.calls.length
    wrapper.findComponent(Select).vm.$emit('update:modelValue', 'connected')
    await flushPromises()
    expect(api.listProviders).toHaveBeenCalledTimes(calls)
    await wrapper.get('form.query-controls').trigger('submit')
    await flushPromises()
    expect(api.listProviders.mock.lastCall?.[0]).toEqual(expect.objectContaining({ status: 'connected', page: 1 }))
    await wrapper.get('[data-testid="provider-add"]').trigger('click')
    const selects = wrapper.findAllComponents(Select)
    selects.find(s => s.props('ariaLabel') === 'matureProviders.siteType')!.vm.$emit('update:modelValue', 'newapi')
    await flushPromises()
    expect(wrapper.get('[data-testid="provider-save"]').text()).toContain('matureProviders.userID')
    selects.find(s => s.props('ariaLabel') === 'matureProviders.authMode')!.vm.$emit('update:modelValue', 'password')
    await flushPromises()
    const form = wrapper.get('[data-testid="provider-save"]')
    expect(form.text()).toContain('matureProviders.account')
    expect(form.text()).not.toContain('matureProviders.userID')
    expect(form.text()).not.toContain('matureProviders.refreshToken')
    expect(api.saveProvider).not.toHaveBeenCalled()
    wrapper.unmount()
  })
  it('locks editing and deletion while a supplier refresh is pending', async () => {
    const provider = { id: 7, name: 'Supplier', base_url: 'https://supplier.test', status: 'connected', has_credential: true, revision: 2, metrics: {}, site_type: 'sub2api' }
    api.listProviders.mockResolvedValue({ items: [provider], total: 1 })
    let finish!: () => void
    api.refreshProvider.mockImplementationOnce(() => new Promise<void>(resolve => { finish = resolve }))
    const wrapper = mount(MatureProvidersPanel, { props: { passive: true }, global: { stubs: { ProviderPricingCheck: true, BaseDialog: true } } })
    await flushPromises()
    const toolbar = wrapper.get('[role="group"][aria-label="Supplier"]')
    expect(toolbar.findAll('button')).toHaveLength(3)
    await toolbar.findAll('button')[0].trigger('click')
    expect(wrapper.get('[data-testid="provider-add"]').attributes('disabled')).toBeDefined()
    expect(wrapper.get('[data-testid="provider-7-edit"]').attributes('disabled')).toBeDefined()
    expect(toolbar.findAll('button')[2].attributes('disabled')).toBeDefined()
    expect(api.refreshProvider).toHaveBeenCalledTimes(1)
    finish()
    await flushPromises()
    expect(wrapper.get('[data-testid="provider-7-edit"]').attributes('disabled')).toBeUndefined()
    expect(api.deleteProvider).not.toHaveBeenCalled()
    wrapper.unmount()
  })
})
