import { flushPromises, mount, shallowMount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import PricingEntryCard from '../PricingEntryCard.vue'
import TimePricingSection from '../TimePricingSection.vue'
import { createDefaultTimePricingForm, type PricingFormEntry, type TimePricingFormEntry } from '../types'
import channelsAPI from '@/api/admin/channels'

vi.mock('@/api/admin/channels', () => ({
  default: { getModelDefaultPricing: vi.fn() },
}))
vi.mock('vue-i18n', async importOriginal => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key }),
}))

function entry(): PricingFormEntry {
  return {
    models: [], billing_mode: 'token', input_price: null, output_price: null,
    cache_write_price: null, cache_read_price: null, image_input_price: null, image_output_price: null,
    per_request_price: null, fast_multiplier: null, flex_multiplier: null, ultrafast_multiplier: null,
    reasoning_effort_multipliers: null, intervals: [], time_pricing: createDefaultTimePricingForm(),
  }
}

describe('upstream channel pricing contract', () => {
  it('fills a 0.6 unit price as 0.6, never as a customer discounted price', async () => {
    const response = {
      found: true, input_price: .6e-6, output_price: 4e-6,
      time_pricing: { timezone: 'UTC', periods: [{ start_time: '09:00', end_time: '12:00', multiplier: 2 }] },
    }
    vi.mocked(channelsAPI.getModelDefaultPricing).mockResolvedValue(response)
    const wrapper = shallowMount(PricingEntryCard, { props: { entry: entry(), enableTimePricing: true } })
    wrapper.findComponent({ name: 'ModelTagInput' }).vm.$emit('update:models', ['example'])
    await flushPromises()
    const updated = wrapper.emitted('update')!.at(-1)![0] as PricingFormEntry
    expect(updated.input_price).toBe(.6)
    expect(updated.output_price).toBe(4)
    expect(updated.time_pricing.periods).toEqual([])
    expect(updated.intervals).toEqual([])
  })

  it('adds a context tier without creating a time period or changing the base price', async () => {
    const value = { ...entry(), input_price: .6 }
    const wrapper = shallowMount(PricingEntryCard, { props: { entry: value, enableTimePricing: true } })
    const add = wrapper.findAll('button').find(button => button.text().includes('admin.channels.form.addInterval'))!
    await add.trigger('click')
    const updated = wrapper.emitted('update')!.at(-1)![0] as PricingFormEntry
    expect(updated.input_price).toBe(.6)
    expect(updated.intervals).toHaveLength(1)
    expect(updated.time_pricing).toEqual(value.time_pricing)
    expect(updated.intervals[0].input_price).toBeNull()
  })

  it('allows more than two time periods and removes only the selected period', async () => {
    const initial = createDefaultTimePricingForm()
    const wrapper = mount(TimePricingSection, {
      props: { modelValue: initial },
      global: { stubs: { Select: true, Icon: true } },
    })
    for (let i = 0; i < 3; i++) {
      await wrapper.get('[data-testid="add-time-period"]').trigger('click')
      const latest = wrapper.emitted('update:modelValue')!.at(-1)![0] as TimePricingFormEntry
      await wrapper.setProps({ modelValue: latest })
    }
    expect(wrapper.props('modelValue').periods).toHaveLength(3)
    expect(wrapper.findAll('input[type="number"]')).toHaveLength(3)
    expect(initial.periods).toHaveLength(0)
    await wrapper.get('[data-testid="remove-time-period-1"]').trigger('click')
    const updated = wrapper.emitted('update:modelValue')!.at(-1)![0] as TimePricingFormEntry
    expect(updated.periods).toHaveLength(2)
  })
})
