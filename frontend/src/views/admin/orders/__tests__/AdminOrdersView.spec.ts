import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import AdminOrdersView from '../AdminOrdersView.vue'

const api = vi.hoisted(() => ({
  getOrders: vi.fn(), getOrder: vi.fn(), cancelOrder: vi.fn(),
  retryRecharge: vi.fn(), queryRefund: vi.fn(), refundOrder: vi.fn(),
}))
vi.mock('@/api/admin/payment', () => ({ adminPaymentAPI: api, default: api }))
vi.mock('vue-i18n', async (importOriginal) => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key }),
}))

const order = {
  id: 42, user_id: 1, amount: 100, pay_amount: 108, currency: 'CNY',
  fee_rate: 8, status: 'COMPLETED', payment_type: 'alipay', order_type: 'balance',
  out_trade_no: 'long-order-number-1234567890',
  created_at: '2026-11-27T10:00:00Z', expires_at: '2026-11-27T11:00:00Z',
}

async function render(status = 'COMPLETED') {
  api.getOrders.mockResolvedValue({ data: { items: [{ ...order, status }], total: 1 } })
  const wrapper = mount(AdminOrdersView, {
    global: {
      plugins: [createPinia()],
      stubs: {
        AppLayout: { template: '<main><slot /></main>' },
        OrderTable: { props: ['orders'], template: '<section><div v-for="row in orders" :key="row.id"><slot name="actions" :row="row" /></div></section>' },
        BaseDialog: { props: ['show'], template: '<article v-if="show"><slot /></article>' },
        AdminRefundDialog: true, Select: true, Pagination: true, Icon: true, OrderStatusBadge: true,
      },
    },
  })
  await flushPromises()
  return wrapper
}

describe('AdminOrdersView controls', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    api.getOrder.mockResolvedValue({ data: { order, audit_logs: [] } })
  })

  it.each([
    ['PENDING', 'payment.orders.cancel'],
    ['FAILED', 'payment.admin.retry'],
    ['REFUND_REQUESTED', 'payment.admin.approveRefund'],
    ['REFUND_FAILED', 'payment.admin.retryRefund'],
    ['REFUND_PENDING', 'payment.admin.queryRefundStatus'],
    ['COMPLETED', 'payment.admin.refund'],
    ['PARTIALLY_REFUNDED', 'payment.admin.refund'],
  ])('keeps the correct action for %s', async (status, action) => {
    const wrapper = await render(status)
    const buttons = wrapper.findAll('section button')
    expect(buttons.map(button => button.text())).toEqual(['common.view', action])
    expect(wrapper.get('div.flex.flex-wrap.items-center.gap-1').exists()).toBe(true)
    for (const button of buttons) {
      expect(button.attributes('type')).toBe('button')
      expect(button.classes()).toContain('btn-ghost')
    }
  })

  it('opens the actual inline detail with both accounting currencies intact', async () => {
    const wrapper = await render()
    await wrapper.get('section button').trigger('click')
    await flushPromises()
    expect(api.getOrder).toHaveBeenCalledWith(42)
    expect(wrapper.get('article').text()).toContain(order.out_trade_no)
    expect(wrapper.get('article').text()).toContain('$100.00')
    expect(wrapper.get('article').text()).toContain('¥108.00')
    expect(wrapper.get('input').attributes('aria-label')).toBe('payment.admin.searchOrders')
    expect(api.refundOrder).not.toHaveBeenCalled()
  })
})
