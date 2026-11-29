import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import QuotaLimitCard from '../QuotaLimitCard.vue'
import QuotaNotifyToggle from '../QuotaNotifyToggle.vue'
import QuotaDimensionRow from '../QuotaDimensionRow.vue'
import Select from '@/components/common/Select.vue'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

describe('quota controls', () => {
  it('initializes missing fixed reset fields without overwriting an existing schedule', async () => {
    const wrapper = mount(QuotaDimensionRow, { props: {
      dim: 'weekly', label: 'Weekly', limit: 100, quotaNotifyGlobalEnabled: false,
      notifyEnabled: null, notifyThreshold: null, notifyThresholdType: null,
      resetMode: null, resetHour: null, resetDay: null, resetTimezone: null,
      hintRolling: 'Rolling', hintFixed: 'Fixed', hourOptions: [0, 8, 23],
      dayOptions: [{ value: 1, key: 'monday' }, { value: 2, key: 'tuesday' }],
      timezoneOptions: ['UTC', 'Asia/Shanghai'],
    } })
    wrapper.getComponent(Select).vm.$emit('update:modelValue', 'fixed')
    expect(wrapper.emitted('update:resetMode')).toEqual([['fixed']])
    expect(wrapper.emitted('update:resetHour')).toEqual([[0]])
    expect(wrapper.emitted('update:resetDay')).toEqual([[1]])
    expect(wrapper.emitted('update:resetTimezone')).toEqual([['UTC']])
    await wrapper.setProps({ resetMode: 'fixed', resetHour: 8, resetDay: 2, resetTimezone: 'Asia/Shanghai' })
    const selects = wrapper.findAllComponents(Select)
    expect(selects.map(select => select.props('modelValue'))).toEqual(['fixed', 2, 8, 'Asia/Shanghai'])
    selects[0].vm.$emit('update:modelValue', 'rolling')
    selects[0].vm.$emit('update:modelValue', 'fixed')
    expect(wrapper.emitted('update:resetHour')).toHaveLength(1)
    expect(wrapper.emitted('update:resetDay')).toHaveLength(1)
    expect(wrapper.emitted('update:resetTimezone')).toHaveLength(1)
    selects[2].vm.$emit('update:modelValue', '23')
    expect(wrapper.emitted('update:resetHour')?.at(-1)).toEqual([23])
    wrapper.unmount()
  })

  it('collapses without clearing values, and only clears limits when disabled', async () => {
    const wrapper = mount(QuotaLimitCard, {
      props: {
        totalLimit: 100, dailyLimit: 10, weeklyLimit: 50,
        dailyResetMode: 'fixed', dailyResetHour: 8,
        weeklyResetMode: 'fixed', weeklyResetDay: 1, weeklyResetHour: 9,
        resetTimezone: 'Asia/Shanghai',
      },
      global: { stubs: { QuotaDimensionRow: true } },
    })
    const disclosure = wrapper.get('button[aria-expanded]')
    const toggle = wrapper.get('button[role="switch"]')
    expect(disclosure.attributes('aria-expanded')).toBe('true')
    await disclosure.trigger('click')
    expect(disclosure.attributes('aria-expanded')).toBe('false')
    expect(wrapper.emitted('update:totalLimit')).toBeUndefined()
    await disclosure.trigger('click')
    expect(disclosure.attributes('aria-expanded')).toBe('true')
    await toggle.trigger('click')
    expect(toggle.attributes('aria-checked')).toBe('false')
    expect(disclosure.attributes('disabled')).toBeDefined()
    for (const name of ['totalLimit', 'dailyLimit', 'weeklyLimit', 'dailyResetMode',
      'dailyResetHour', 'weeklyResetMode', 'weeklyResetDay', 'weeklyResetHour', 'resetTimezone']) {
      expect(wrapper.emitted(`update:${name}`)).toEqual([[null]])
    }
    wrapper.unmount()
  })

  it('exposes a named notification switch and retains threshold values when toggled', async () => {
    const wrapper = mount(QuotaNotifyToggle, {
      props: { label: 'Daily quota alert', enabled: null, threshold: 5, thresholdType: 'fixed' },
    })
    const toggle = wrapper.get('button[role="switch"]')
    expect(toggle.attributes('aria-label')).toBe('Daily quota alert')
    await toggle.trigger('click')
    expect(wrapper.emitted('update:enabled')).toEqual([[true]])
    expect(wrapper.emitted('update:threshold')).toBeUndefined()
    await wrapper.setProps({ enabled: true })
    expect(wrapper.get('input').element.value).toBe('5')
    wrapper.getComponent(Select).vm.$emit('update:modelValue', 'percentage')
    expect(wrapper.emitted('update:thresholdType')).toEqual([['percentage']])
    await wrapper.setProps({ thresholdType: 'percentage' })
    expect(wrapper.get('input').attributes('max')).toBe('100')
    await toggle.trigger('click')
    expect(wrapper.emitted('update:enabled')).toEqual([[true], [false]])
    wrapper.unmount()
  })
})
