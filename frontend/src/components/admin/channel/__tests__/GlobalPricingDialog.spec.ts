import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import GlobalPricingDialog from '../GlobalPricingDialog.vue'

const { getGlobalPricing, saveGlobalPricing, showSuccess } = vi.hoisted(() => ({
  getGlobalPricing: vi.fn(), saveGlobalPricing: vi.fn(), showSuccess: vi.fn()
}))
vi.mock('@/api/admin/channels', () => ({ default: { getGlobalPricing, saveGlobalPricing } }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showSuccess }) }))
vi.mock('vue-i18n', async original => ({ ...await original<typeof import('vue-i18n')>(), useI18n: () => ({ t: (key: string) => key }) }))

const price = () => ({ platform: '', models: ['private-model'], billing_mode: 'token', input_price: 2e-6, output_price: 8e-6,
  cache_read_price: 0, cache_write_price: null, image_input_price: null, image_output_price: null,
  per_request_price: null, intervals: [], time_pricing: null })
function render() {
  return mount(GlobalPricingDialog, { props: { show: true }, global: { stubs: { BaseDialog: {
    template: '<div><slot /><slot name="footer" /></div>'
  } } } })
}
beforeEach(() => {
  vi.clearAllMocks()
  getGlobalPricing.mockResolvedValue({ pricing: [price()] })
  saveGlobalPricing.mockResolvedValue({ pricing: [] })
})

describe('GlobalPricingDialog', () => {
  it('loads per-million units and saves without changing explicit zero or blank cache prices', async () => {
    const wrapper = render()
    await flushPromises()
    expect((wrapper.findAll('input[type="number"]')[0].element as HTMLInputElement).value).toBe('2')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(saveGlobalPricing).toHaveBeenCalledWith([expect.objectContaining({ input_price: 2e-6, output_price: 8e-6,
      cache_read_price: 0, cache_write_price: null })])
    expect(wrapper.emitted('close')).toBeTruthy()
  })
  it('blocks saving when loading failed', async () => {
    getGlobalPricing.mockRejectedValue(new Error('offline'))
    const wrapper = render()
    await flushPromises()
    expect(wrapper.get('[role="alert"]').exists()).toBe(true)
    expect(wrapper.get('button[type="submit"]').attributes('disabled')).toBeDefined()
    expect(saveGlobalPricing).not.toHaveBeenCalled()
  })
  it('rejects wildcard names and missing required prices', async () => {
    const wrapper = render()
    await flushPromises()
    await wrapper.get('input:not([type])').setValue('*')
    await wrapper.get('form').trigger('submit')
    expect(saveGlobalPricing).not.toHaveBeenCalled()
    expect(wrapper.get('[role="alert"]').text()).toContain('invalidModels')
    await wrapper.get('input:not([type])').setValue('valid-model')
    await wrapper.findAll('input[type="number"]')[0].setValue('')
    await wrapper.get('form').trigger('submit')
    expect(saveGlobalPricing).not.toHaveBeenCalled()
    expect(wrapper.get('[role="alert"]').text()).toContain('invalidPrices')
  })
  it('removes entries on save and preserves draft on server failure', async () => {
    const wrapper = render()
    await flushPromises()
    saveGlobalPricing.mockRejectedValueOnce({ response: { data: { message: 'Duplicate model' } } })
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(wrapper.get('[role="alert"]').text()).toBe('Duplicate model')
    expect(wrapper.emitted('close')).toBeUndefined()
    const remove = wrapper.get('button[aria-label^="common.delete "]')
    await remove.trigger('click')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(saveGlobalPricing).toHaveBeenLastCalledWith([])
  })
  it('keeps video prices per second instead of converting them to per-million', async () => {
    getGlobalPricing.mockResolvedValue({ pricing: [{ ...price(), billing_mode: 'video', per_request_price: .3 }] })
    const wrapper = render()
    await flushPromises()
    expect(wrapper.text()).toContain('perSecond')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(saveGlobalPricing).toHaveBeenCalledWith([expect.objectContaining({ billing_mode: 'video', per_request_price: .3, input_price: null })])
  })
})
