import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import ProviderCard from '../ProviderCard.vue'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

describe('ProviderCard controls', () => {
  const props = {
    provider: {
      id: 1, provider_key: 'easypay', name: 'Test provider', config: {},
      supported_types: ['alipay'], enabled: true, payment_mode: 'qrcode',
      refund_enabled: true, allow_user_refund: false, limits: '', sort_order: 0,
    },
    enabled: true,
    availableTypes: [{ value: 'alipay', label: 'Alipay' }],
  }

  it('preserves payment type and editing actions with accessible controls', async () => {
    const wrapper = mount(ProviderCard, { props })
    const paymentType = wrapper.get('button[aria-pressed]')
    expect(paymentType.attributes('aria-pressed')).toBe('true')
    await paymentType.trigger('click')
    expect(wrapper.emitted('toggleType')).toEqual([['alipay']])
    await wrapper.get('button[aria-label="common.edit Test provider"]').trigger('click')
    expect(wrapper.emitted('edit')).toHaveLength(1)
    wrapper.unmount()
  })

  it('disables all native controls when payment types are unavailable', () => {
    const wrapper = mount(ProviderCard, { props: { ...props, enabled: false }, attachTo: document.body })
    for (const button of wrapper.findAll('button')) {
      expect(button.element.matches(':disabled')).toBe(true)
      button.element.click()
    }
    expect(wrapper.emitted('edit')).toBeUndefined()
    expect(wrapper.emitted('delete')).toBeUndefined()
    expect(wrapper.emitted('toggleField')).toBeUndefined()
    wrapper.unmount()
  })

  it('keeps switch changes controlled by the parent and targets the intended payment field', async () => {
    const wrapper = mount(ProviderCard, { props })
    for (const [label, field, checked] of [
      ['common.enabled', 'enabled', 'true'],
      ['admin.settings.payment.refundEnabled', 'refund_enabled', 'true'],
      ['admin.settings.payment.allowUserRefund', 'allow_user_refund', 'false'],
    ]) {
      const control = wrapper.get(`button[role="switch"][aria-label="${label}"]`)
      expect(control.attributes('aria-checked')).toBe(checked)
      await control.trigger('click')
      expect(wrapper.emitted('toggleField')?.at(-1)).toEqual([field])
      expect(control.attributes('aria-checked')).toBe(checked)
    }
    await wrapper.setProps({ provider: { ...props.provider, refund_enabled: false } })
    expect(wrapper.get('button[aria-label="admin.settings.payment.refundEnabled"]').attributes('aria-checked')).toBe('false')
    expect(wrapper.find('button[aria-label="admin.settings.payment.allowUserRefund"]').exists()).toBe(false)
    wrapper.unmount()
  })
})
