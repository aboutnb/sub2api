import { describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import PaymentCouponsPanel from '../PaymentCouponsPanel.vue'
import Select from '@/components/common/Select.vue'

const listTemplates = vi.hoisted(() => vi.fn())
const saveTemplate = vi.hoisted(() => vi.fn())
const issue = vi.hoisted(() => vi.fn())

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string, values?: Record<string, unknown>) => values ? `${key}:${JSON.stringify(values)}` : key }) }))
vi.mock('@/api/admin/paymentCoupons', () => ({
  paymentCouponsAdminAPI: { listTemplates, saveTemplate, issue },
}))

describe('PaymentCouponsPanel', () => {
  it('deduplicates recipient IDs and reuses request ID after an ambiguous issue failure', async () => {
    listTemplates.mockReset().mockResolvedValue({ data: [{
      id: 4, name: 'Recharge', kind: 'fixed', currency: 'USD', min_amount: 20, value: 5,
      max_discount: 0, valid_days: 30, stackable: false, enabled: true, max_issues: 0,
      per_user_limit: 0, issued_count: 0,
    }] })
    issue.mockReset()
      .mockRejectedValueOnce(new Error('temporary network error'))
      .mockResolvedValueOnce({ data: { coupon_ids: [81, 82] } })

    const wrapper = mount(PaymentCouponsPanel)
    await flushPromises()
    await wrapper.get('textarea').setValue('7, 8,7')
    const issueForm = wrapper.findAll('form')[1]
    await issueForm.trigger('submit')
    await flushPromises()
    expect(issue).not.toHaveBeenCalled()
    expect(wrapper.get('[role="alert"]').text()).toBe('admin.settings.coupons.chooseTemplate')
    wrapper.findAllComponents(Select)[2].vm.$emit('update:modelValue', 4)
    await flushPromises()
    expect(issue).not.toHaveBeenCalled()
    await issueForm.trigger('submit')
    await flushPromises()
    await issueForm.trigger('submit')
    await flushPromises()

    expect(issue).toHaveBeenCalledTimes(2)
    const first = issue.mock.calls[0][0]
    const second = issue.mock.calls[1][0]
    expect(first).toMatchObject({ template_id: 4, user_ids: [7, 8], quantity: 1 })
    expect(second).toEqual(first)
    expect(first.request_id.length).toBeGreaterThanOrEqual(16)
    expect(wrapper.text()).toContain('81, 82')
    expect((wrapper.get('textarea').element as HTMLTextAreaElement).value).toBe('')
    wrapper.unmount()
  })
})
