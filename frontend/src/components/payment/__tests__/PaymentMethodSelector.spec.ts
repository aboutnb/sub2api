import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import PaymentMethodSelector from '@/components/payment/PaymentMethodSelector.vue'

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string, fallback?: string) => fallback ?? key,
  }),
}))

describe('PaymentMethodSelector', () => {
  it('wraps large custom method collections without letting labels widen the selector', () => {
    const methods = Array.from({ length: 12 }, (_, index) => ({
      type: `custom_${index}`,
      display_name: `CUSTOM_PAYMENT_METHOD_${index}`,
      fee_rate: 0,
      available: true,
    }))

    const wrapper = mount(PaymentMethodSelector, {
      props: {
        selected: 'custom_0',
        methods,
      },
    })

    const grid = wrapper.get('[data-testid="payment-method-grid"]')
    expect(grid.classes()).toEqual(expect.arrayContaining(['grid', 'sm:grid-cols-3', 'lg:grid-cols-4']))
    expect(grid.classes()).not.toContain('sm:flex')

    const buttons = wrapper.findAll('button')
    expect(buttons).toHaveLength(methods.length)
    expect(buttons.every(button => button.classes().includes('min-w-0'))).toBe(true)
    expect(buttons.every((button, index) => button.attributes('title') === methods[index].display_name)).toBe(true)
    expect(wrapper.findAll('[data-testid="payment-method-label"]').every(label => label.classes().includes('[overflow-wrap:anywhere]'))).toBe(true)
  })

  it('shows the configured display name for custom EasyPay methods', () => {
    const wrapper = mount(PaymentMethodSelector, {
      props: {
        selected: 'ldc',
        methods: [{ type: 'ldc', display_name: 'LDC Pay', fee_rate: 0, available: true }],
      },
    })

    expect(wrapper.text()).toContain('LDC Pay')
    expect(wrapper.text()).not.toContain('ldc')
    expect(wrapper.text()).not.toContain('payment.methods.ldc')
  })

  it('uses the generic selected style for custom methods that contain built-in names', () => {
    const wrapper = mount(PaymentMethodSelector, {
      props: {
        selected: 'card_alipay',
        methods: [{ type: 'card_alipay', display_name: 'Card Pay', fee_rate: 0, available: true }],
      },
    })

    const button = wrapper.get('button')
    expect(button.classes()).toEqual(expect.arrayContaining(['btn', 'btn-ghost']))
    expect(button.attributes('aria-pressed')).toBe('true')
    expect(button.classes()).not.toContain('border-[#02A9F1]')
  })

  it('announces selection and only emits available payment methods', async () => {
    const wrapper = mount(PaymentMethodSelector, {
      props: {
        selected: 'alipay',
        methods: [
          { type: 'alipay', fee_rate: 0, available: true },
          { type: 'wxpay', fee_rate: 1, available: false },
          { type: 'stripe', fee_rate: 2, available: true },
        ],
      },
    })
    const selected = wrapper.get('button[title="alipay"]')
    const unavailable = wrapper.get('button[title="wxpay"]')
    expect(selected.attributes('aria-pressed')).toBe('true')
    expect(unavailable.attributes('disabled')).toBeDefined()
    await unavailable.trigger('click')
    expect(wrapper.emitted('select')).toBeUndefined()
    await wrapper.get('button[title="stripe"]').trigger('click')
    expect(wrapper.emitted('select')).toEqual([['stripe']])
    await wrapper.setProps({ selected: 'stripe' })
    expect(selected.attributes('aria-pressed')).toBe('false')
    expect(wrapper.get('button[title="stripe"]').attributes('aria-pressed')).toBe('true')
    wrapper.unmount()
  })

  it('keeps USDT methods in a separate menu without changing regular payment options', async () => {
    const wrapper = mount(PaymentMethodSelector, {
      props: {
        selected: 'alipay',
        methods: [
          { type: 'alipay', fee_rate: 0, available: true },
          { type: 'usdt.trc20', fee_rate: 0, available: true },
          { type: 'usdc.base', fee_rate: 0, available: true },
        ],
      },
    })

    expect(wrapper.findAll('[data-testid="payment-method-label"]')).toHaveLength(2)
    expect(wrapper.text()).toContain('payment.usdtPayments')
    await wrapper.get('[aria-label="payment.paymentCategory"] button:nth-child(2)').trigger('click')
    expect(wrapper.findAll('[data-testid="payment-method-label"]')).toHaveLength(1)
    expect(wrapper.text()).toContain('usdt.trc20')
    await wrapper.get('[aria-label="payment.paymentCategory"] button:nth-child(1)').trigger('click')
    expect(wrapper.findAll('[data-testid="payment-method-label"]')).toHaveLength(2)
  })
})
