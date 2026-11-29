import { describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import SupplierCosts from '../SupplierCosts.vue'

const get = vi.hoisted(() => vi.fn())

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string, values?: Record<string, unknown>) => values ? `${key}:${values.count}` : key }) }))
vi.mock('@/api/client', () => ({ apiClient: { get } }))

describe('SupplierCosts', () => {
  it('ignores an old failure after the date changes and keeps the new report', async () => {
    get.mockReset()
    let rejectOld!: (error: Error) => void
    get.mockImplementationOnce(() => new Promise((_, reject) => { rejectOld = reject }))
    const wrapper = mount(SupplierCosts, { props: { channel: 3 } })
    await wrapper.get('button').trigger('click')
    expect(wrapper.get('button').attributes('aria-busy')).toBe('true')
    expect(wrapper.get('button').attributes('disabled')).toBeDefined()
    await wrapper.get('input[type="date"]').setValue('2026-11-20')
    expect(wrapper.get('button').attributes('disabled')).toBeUndefined()
    get.mockResolvedValueOnce({ data: [{ supplier: 'Current supplier', billed: '8' }] })
    await wrapper.get('button').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('Current supplier')
    rejectOld(new Error('old request failed'))
    await flushPromises()
    expect(wrapper.text()).toContain('Current supplier')
    expect(wrapper.text()).not.toContain('matureProviders.failed')
    expect(get).toHaveBeenLastCalledWith('/admin/channels/3/supplier-costs', { params: { day: '2026-11-20' } })
    wrapper.unmount()
  })

  it('clears the report and pending state when the channel changes', async () => {
    get.mockReset()
    let finish!: (value: unknown) => void
    get.mockImplementationOnce(() => new Promise(resolve => { finish = resolve }))
    const wrapper = mount(SupplierCosts, { props: { channel: 3 } })
    await wrapper.get('button').trigger('click')
    await wrapper.setProps({ channel: 4 })
    finish({ data: [{ supplier: 'Previous channel' }] })
    await flushPromises()
    expect(wrapper.text()).not.toContain('Previous channel')
    expect(wrapper.get('button').attributes('disabled')).toBeUndefined()
    wrapper.unmount()
  })

  it('warns when USD wallet spend differs from the default model-price estimate', async () => {
    get.mockResolvedValue({ data: [
      { supplier: 'Supplier A', billed: '12', estimate: '10', supplier_spend: '11', supplier_variance: '1', currency: 'USD', observed_at: '2026-11-26T00:00:00Z' },
      { supplier: 'Supplier B', billed: '5', estimate: '5', supplier_spend: '5', supplier_variance: '0', currency: 'USD', observed_at: '2026-11-26T00:00:00Z' },
      { supplier: 'Supplier C', billed: '5', estimate: '4', supplier_spend: '6', supplier_variance: '2', currency: 'CNY', observed_at: '2026-11-26T00:00:00Z' },
    ] })
    const wrapper = mount(SupplierCosts, { props: { channel: 3 } })
    await wrapper.get('button').trigger('click')
    await flushPromises()

    const warning = wrapper.findAll('[role="status"]').find(item => item.text().includes('varianceWarning:1'))
    expect(warning).toBeDefined()
    expect(warning!.text()).toContain('varianceWarningHint')
  })
})
