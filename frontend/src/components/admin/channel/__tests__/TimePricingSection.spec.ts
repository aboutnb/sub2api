import { mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import TimePricingSection from '../TimePricingSection.vue'
import { apiTimePricingToForm, createDefaultTimePricingForm, formTimePricingToAPI, validateTimePricing, type TimePricingFormEntry } from '../types'

vi.mock('vue-i18n', async importOriginal => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key }),
}))

const SelectStub = {
  name: 'Select',
  props: ['modelValue', 'options'],
  emits: ['update:modelValue'],
  template: '<button type="button" v-bind="$attrs" />',
}

describe('TimePricingSection', () => {
  it('creates complementary peak/off-peak periods only after explicit apply, preserving scope', async () => {
    const value = { ...createDefaultTimePricingForm(), timezone: 'Europe/London', weekdays_only: true }
    const wrapper = mount(TimePricingSection, {
      props: { modelValue: value }, global: { stubs: { Select: SelectStub, Icon: true } },
    })
    await wrapper.get('[data-testid="peak-valley-setup"]').trigger('click')
    expect(wrapper.emitted('update:modelValue')).toBeUndefined()
    await wrapper.get('[data-testid="peak-valley-start"]').setValue('22:00')
    await wrapper.get('[data-testid="peak-valley-end"]').setValue('02:00')
    await wrapper.get('[data-testid="peak-valley-peak"]').setValue('1.50')
    await wrapper.get('[data-testid="peak-valley-valley"]').setValue('0.60')
    await wrapper.get('[data-testid="apply-peak-valley"]').trigger('click')
    const result = wrapper.emitted('update:modelValue')![0][0] as TimePricingFormEntry
    expect(result).toEqual({ ...value, periods: [
      { start_time: '22:00:00', end_time: '02:00:00', multiplier: '1.50' },
      { start_time: '02:00:00', end_time: '22:00:00', multiplier: '0.60' },
    ] })
    expect(validateTimePricing(result, key => key)).toBeNull()
    expect(apiTimePricingToForm(formTimePricingToAPI(result))).toEqual(result)
    expect(value.periods).toEqual([])
    await wrapper.setProps({ modelValue: result })
    await wrapper.get('[data-testid="peak-valley-setup"]').trigger('click')
    expect((wrapper.get('[data-testid="peak-valley-peak"]').element as HTMLInputElement).value).toBe('1.50')
    expect((wrapper.get('[data-testid="peak-valley-start"]').element as HTMLInputElement).value).toBe('22:00:00')
  })

  it('blocks equal times and invalid rates, and permits midnight endpoints', async () => {
    const wrapper = mount(TimePricingSection, {
      props: { modelValue: createDefaultTimePricingForm() }, global: { stubs: { Select: SelectStub, Icon: true } },
    })
    await wrapper.get('[data-testid="peak-valley-setup"]').trigger('click')
    await wrapper.get('[data-testid="peak-valley-end"]').setValue('09:00')
    expect(wrapper.get('[data-testid="apply-peak-valley"]').attributes('disabled')).toBeDefined()
    expect(wrapper.get('[role="alert"]').text()).toContain('range')
    await wrapper.get('[data-testid="peak-valley-end"]').setValue('00:00')
    expect(wrapper.get('[data-testid="apply-peak-valley"]').attributes('disabled')).toBeUndefined()
    await wrapper.get('[data-testid="peak-valley-valley"]').setValue('0')
    expect(wrapper.get('[data-testid="apply-peak-valley"]').attributes('disabled')).toBeDefined()
    expect(wrapper.get('[role="alert"]').text()).toContain('multiplier')
    expect(wrapper.emitted('update:modelValue')).toBeUndefined()
  })

  it('does not replace custom schedules on cancel and clears pricing explicitly', async () => {
    const value = { ...createDefaultTimePricingForm(), periods: [{ start_time: '12:00:00', end_time: '14:00:00', multiplier: '1.10' }] }
    const wrapper = mount(TimePricingSection, {
      props: { modelValue: value }, global: { stubs: { Select: SelectStub, Icon: true } },
    })
    await wrapper.get('[data-testid="peak-valley-setup"]').trigger('click')
    expect(wrapper.text()).toContain('peakValleyReplaceHint')
    await wrapper.findAll('button').find(button => button.text() === 'common.cancel')!.trigger('click')
    expect(wrapper.emitted('update:modelValue')).toBeUndefined()
    await wrapper.get('[data-testid="clear-time-pricing"]').trigger('click')
    const cleared = wrapper.emitted('update:modelValue')![0][0] as TimePricingFormEntry
    expect(formTimePricingToAPI(cleared)).toBeNull()
    expect(value.periods).toHaveLength(1)
  })

  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('offers every-day and weekdays-only scopes', async () => {
    const value = createDefaultTimePricingForm()
    const wrapper = mount(TimePricingSection, {
      props: { modelValue: value },
      global: { stubs: { Select: SelectStub, Icon: true } },
    })

    const selects = wrapper.findAllComponents(SelectStub)
    expect(selects).toHaveLength(2)
    expect(selects[1].props('modelValue')).toBe(false)
    expect(selects[1].props('options')).toEqual([
      { value: false, label: 'admin.channels.form.timePricingEveryDay' },
      { value: true, label: 'admin.channels.form.timePricingWeekdaysOnly' },
    ])

    selects[1].vm.$emit('update:modelValue', true)
    expect(wrapper.emitted('update:modelValue')?.[0]?.[0]).toEqual({
      ...value,
      weekdays_only: true,
    })
  })

  it('adds a neutral period immutably', async () => {
    const value = createDefaultTimePricingForm()
    const wrapper = mount(TimePricingSection, {
      props: { modelValue: value },
      global: { stubs: { Select: SelectStub, Icon: true } },
    })

    const addButton = wrapper.get('[data-testid="add-time-period"]')
    expect(addButton.classes()).toEqual(expect.arrayContaining(['btn', 'btn-ghost']))
    await addButton.trigger('click')

    expect(wrapper.emitted('update:modelValue')?.[0]?.[0]).toEqual({
      timezone: 'Asia/Shanghai',
      weekdays_only: false,
      periods: [{ start_time: '', end_time: '', multiplier: '1.00' }],
    })
    expect(value.periods).toHaveLength(0)
  })

  it('removes without mutating props', async () => {
    const value = {
      timezone: 'Asia/Shanghai',
      periods: [{ start_time: '09:00:00', end_time: '12:00:00', multiplier: '2.00' }],
    }
    const wrapper = mount(TimePricingSection, {
      props: { modelValue: value },
      global: { stubs: { Select: SelectStub, Icon: true } },
    })

    const removeButton = wrapper.get('[data-testid="remove-time-period-0"]')
    expect(removeButton.classes()).toEqual(expect.arrayContaining(['btn', 'btn-ghost', 'btn-icon', 'text-danger']))
    expect(removeButton.attributes('title')).toBe('admin.channels.form.removeTimePeriod')
    expect(removeButton.attributes('aria-label')).toBe('admin.channels.form.removeTimePeriod')
    await removeButton.trigger('click')

    expect(wrapper.emitted('update:modelValue')?.[0]?.[0]).toEqual({
      timezone: 'Asia/Shanghai',
      periods: [],
    })
    expect(value.periods).toHaveLength(1)
  })

  it('uses locale-independent 24-hour second inputs', () => {
    const value = {
      timezone: 'Asia/Shanghai',
      periods: [{ start_time: '09:00:00', end_time: '12:00:00', multiplier: '2.00' }],
    }
    const wrapper = mount(TimePricingSection, {
      props: { modelValue: value },
      global: { stubs: { Select: SelectStub, Icon: true } },
    })

    const timeInputs = wrapper.findAll('input[inputmode="numeric"]')
    expect(timeInputs).toHaveLength(2)
    expect(timeInputs.every(input => input.attributes('type') === 'text')).toBe(true)
    expect(timeInputs.every(input => input.attributes('maxlength') === '8')).toBe(true)
    expect(timeInputs.every(input => input.attributes('placeholder') === 'HH:mm:ss')).toBe(true)
  })

  it('updates the timezone and normalizes full-width colons immutably', async () => {
    const value = {
      timezone: 'Asia/Shanghai',
      periods: [{ start_time: '09:00:00', end_time: '12:00:00', multiplier: '2.00' }],
    }
    const wrapper = mount(TimePricingSection, {
      props: { modelValue: value },
      global: { stubs: { Select: SelectStub, Icon: true } },
    })

    wrapper.getComponent(SelectStub).vm.$emit('update:modelValue', 'Europe/London')
    await wrapper.get('input').setValue('10：30：15')

    expect(wrapper.emitted('update:modelValue')?.[0]?.[0]).toEqual({
      ...value,
      timezone: 'Europe/London',
    })
    expect(wrapper.emitted('update:modelValue')?.[1]?.[0]).toEqual({
      ...value,
      periods: [{ ...value.periods[0], start_time: '10:30:15' }],
    })
    expect(value).toEqual({
      timezone: 'Asia/Shanghai',
      periods: [{ start_time: '09:00:00', end_time: '12:00:00', multiplier: '2.00' }],
    })
  })

  it('normalizes 24:00:00 to 00:00:00', async () => {
    const value = {
      timezone: 'Asia/Shanghai',
      periods: [{ start_time: '09:00:00', end_time: '12:00:00', multiplier: '2.00' }],
    }
    const wrapper = mount(TimePricingSection, {
      props: { modelValue: value },
      global: { stubs: { Select: SelectStub, Icon: true } },
    })

    await wrapper.get('input').setValue('24:00:00')

    expect(wrapper.emitted('update:modelValue')?.[0]?.[0]).toEqual({
      ...value,
      periods: [{ ...value.periods[0], start_time: '00:00:00' }],
    })
  })

  it('formats only a valid positive multiplier on blur', async () => {
    const value = {
      timezone: 'Asia/Shanghai',
      periods: [{ start_time: '09:00:00', end_time: '12:00:00', multiplier: '2' }],
    }
    const wrapper = mount(TimePricingSection, {
      props: { modelValue: value },
      global: { stubs: { Select: SelectStub, Icon: true } },
    })

    const multiplier = wrapper.get('input[type="number"]')
    expect(multiplier.attributes('min')).toBe('0.01')
    expect(multiplier.attributes('step')).toBe('0.01')
    await multiplier.trigger('blur')

    expect(wrapper.emitted('update:modelValue')?.[0]?.[0]).toEqual({
      ...value,
      periods: [{ ...value.periods[0], multiplier: '2.00' }],
    })

  })

  it.each(['1.234', '1e2', '.5'])('keeps invalid multiplier %s unchanged on blur', async invalid => {
    const value = {
      timezone: 'Asia/Shanghai',
      periods: [{ start_time: '09:00:00', end_time: '12:00:00', multiplier: invalid }],
    }
    const wrapper = mount(TimePricingSection, {
      props: { modelValue: value },
      global: { stubs: { Select: SelectStub, Icon: true } },
    })

    await wrapper.get('input[type="number"]').trigger('blur')

    expect(wrapper.emitted('update:modelValue')).toBeUndefined()
    expect(value.periods[0].multiplier).toBe(invalid)
  })

  it('uses unique input ids across component instances', () => {
    const value = {
      timezone: 'Asia/Shanghai',
      periods: [{ start_time: '09:00:00', end_time: '12:00:00', multiplier: '2.00' }],
    }
    const wrapper = mount({
      components: { TimePricingSection },
      data: () => ({ first: value, second: value }),
      template: `
        <div>
          <TimePricingSection v-model="first" />
          <TimePricingSection v-model="second" />
        </div>
      `,
    }, {
      global: { stubs: { Select: SelectStub, Icon: true } },
    })

    const ids = wrapper.findAll('input').map(input => input.attributes('id'))
    expect(ids).toHaveLength(6)
    expect(new Set(ids).size).toBe(ids.length)
  })
})
