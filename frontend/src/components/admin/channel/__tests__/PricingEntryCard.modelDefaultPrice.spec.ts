import { flushPromises, shallowMount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import PricingEntryCard from '../PricingEntryCard.vue'
import type { PricingFormEntry } from '../types'
import channelsAPI from '@/api/admin/channels'

vi.mock('@/api/admin/channels', () => ({
  default: { getModelDefaultPricing: vi.fn() },
}))

vi.mock('vue-i18n', async importOriginal => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key }),
}))

const getModelDefaultPricing = vi.mocked(channelsAPI.getModelDefaultPricing)

function createEntry(models: string[] = []): PricingFormEntry {
  return {
    models,
    billing_mode: 'token',
    input_price: null,
    output_price: null,
    cache_write_price: null,
    cache_read_price: null,
    fast_multiplier: null,
    flex_multiplier: null,
    ultrafast_multiplier: null,
    reasoning_effort_multipliers: null,
    image_input_price: null,
    image_output_price: null,
    per_request_price: null,
    intervals: [],
    time_pricing: {
      timezone: 'Asia/Shanghai',
      weekdays_only: false,
      periods: [],
    },
  }
}

function addModels(entry: PricingFormEntry, models: string[]) {
  const wrapper = shallowMount(PricingEntryCard, { props: { entry } })
  wrapper.findComponent({ name: 'ModelTagInput' }).vm.$emit('update:models', models)
  return wrapper
}

const emittedEntries = (wrapper: ReturnType<typeof shallowMount>) =>
  (wrapper.emitted('update') ?? []).map(e => e[0] as PricingFormEntry)

describe('PricingEntryCard default price auto-fill', () => {
  it('keeps publication opt-in and switching does not modify price amounts', async () => {
    const entry = { ...createEntry(['preview-model']), input_price: 2, output_price: 8 }
    const wrapper = shallowMount(PricingEntryCard, { props: { entry, enablePublicPricing: true } })
    const toggle = wrapper.findComponent({ name: 'Toggle' })
    expect(toggle.props('modelValue')).toBe(false)
    toggle.vm.$emit('update:modelValue', true)
    expect(emittedEntries(wrapper).at(-1)).toEqual({ ...entry, publish_custom_price: true })
    await wrapper.setProps({ entry: { ...entry, publish_custom_price: true } })
    expect(toggle.props('modelValue')).toBe(true)
    expect(wrapper.text()).toContain('admin.channels.form.publishCustomPriceOn')
    toggle.vm.$emit('update:modelValue', false)
    expect(emittedEntries(wrapper).at(-1)).toEqual({ ...entry, publish_custom_price: false })
    wrapper.unmount()
  })

  beforeEach(() => {
    vi.clearAllMocks()
    getModelDefaultPricing.mockResolvedValue({ found: true, input_price: 3e-6, output_price: 15e-6 })
  })

  it.each([
    ['deepseek-search', .005, 'perUnitRequest'], ['deepseek-fetch', .005, 'perUnitRequest'],
    ['deepseek-ocr', .0015, 'perUnitPage'], ['deepseek-tts', 300, 'perUnitMillionChars'], ['deepseek-asr', .78, 'perUnitHour'],
    ['search', .005, 'perUnitRequest'], ['fetch', .005, 'perUnitRequest'],
    ['ocr', .0015, 'perUnitPage'], ['tts', 300, 'perUnitMillionChars'], ['asr', .78, 'perUnitHour'],
  ] as const)('fills %s in its native unit and switches away from token billing', async (tool, price, suffix) => {
    getModelDefaultPricing.mockResolvedValue({ found: true, billing_mode: 'per_request', per_request_price: price })
    const wrapper = addModels(createEntry(), [tool.startsWith('deepseek-') ? tool : `deepseek-tools-${tool}`])
    await flushPromises()
    const updated = emittedEntries(wrapper).at(-1)!
    expect(updated).toMatchObject({ billing_mode: 'per_request', per_request_price: price, input_price: null, output_price: null })
    await wrapper.setProps({ entry: updated })
    expect(wrapper.text()).toContain(`modelPlaza.table.${suffix}`)
    expect(wrapper.text()).not.toContain('admin.channels.form.requestTiers')
    wrapper.unmount()
  })

  it.each([0, .02])('preserves an explicitly configured per-unit price of %s', async price => {
    const wrapper = addModels({ ...createEntry(), per_request_price: price, billing_mode: 'per_request' }, ['deepseek-tools-search'])
    await flushPromises()
    expect(getModelDefaultPricing).not.toHaveBeenCalled()
    expect(emittedEntries(wrapper).at(-1)?.per_request_price).toBe(price)
    wrapper.unmount()
  })

  it('ignores a lookup after the model is removed', async () => {
    let resolve!: (value: Awaited<ReturnType<typeof channelsAPI.getModelDefaultPricing>>) => void
    getModelDefaultPricing.mockReturnValue(new Promise(done => { resolve = done }))
    const wrapper = addModels(createEntry(), ['deepseek-tools-tts'])
    wrapper.findComponent({ name: 'ModelTagInput' }).vm.$emit('update:models', [])
    resolve({ found: true, billing_mode: 'per_request', per_request_price: 300 })
    await flushPromises()
    expect(emittedEntries(wrapper).at(-1)?.models).toEqual([])
    expect(emittedEntries(wrapper).at(-1)?.per_request_price).toBeNull()
    wrapper.unmount()
  })

  it('auto-fills the default price when a model is added to an empty entry', async () => {
    const wrapper = addModels(createEntry(), ['claude-opus-4-8'])
    await flushPromises()

    expect(getModelDefaultPricing).toHaveBeenCalledTimes(1)
    expect(getModelDefaultPricing).toHaveBeenCalledWith('claude-opus-4-8')
    expect(emittedEntries(wrapper).at(-1)).toMatchObject({
      models: ['claude-opus-4-8'],
      input_price: 3,
      output_price: 15,
    })
  })

  it('does not overwrite prices when appending a model to an entry that already has one', async () => {
    const entry = createEntry(['claude-opus-4-7'])
    const wrapper = addModels(entry, ['claude-opus-4-7', 'claude-opus-4-8'])
    await flushPromises()

    expect(getModelDefaultPricing).not.toHaveBeenCalled()
    expect(emittedEntries(wrapper).at(-1)).toMatchObject({
      models: ['claude-opus-4-7', 'claude-opus-4-8'],
    })
    for (const emitted of emittedEntries(wrapper)) {
      expect(emitted.input_price).toBeNull()
      expect(emitted.output_price).toBeNull()
      expect(emitted.cache_write_price).toBeNull()
      expect(emitted.cache_read_price).toBeNull()
    }
  })

  it('fills DeepSeek official numeric prices without exchange conversion or group discounts', async () => {
    getModelDefaultPricing.mockResolvedValue({
      found: true, input_price: 1e-6, output_price: 4e-6, cache_read_price: 2e-8,
    })
    const wrapper = addModels(createEntry(), ['deepseek-v4.1-flash'])
    await flushPromises()

    expect(emittedEntries(wrapper).at(-1)).toMatchObject({
      input_price: 1, output_price: 4, cache_read_price: 0.02,
      time_pricing: { timezone: 'Asia/Shanghai', weekdays_only: false, periods: [] },
    })
  })

  it('does not auto-fill a shared price when several models are added to an empty entry at once', async () => {
    const wrapper = addModels(createEntry(), ['claude-opus-4-7', 'claude-opus-4-8'])
    await flushPromises()

    expect(getModelDefaultPricing).not.toHaveBeenCalled()
    expect(emittedEntries(wrapper).at(-1)).toMatchObject({
      models: ['claude-opus-4-7', 'claude-opus-4-8'],
      input_price: null,
      output_price: null,
    })
  })

  it('keeps manual prices untouched when a model is appended', async () => {
    const entry = { ...createEntry(['claude-opus-4-7']), input_price: '1.5' }
    const wrapper = addModels(entry, ['claude-opus-4-7', 'claude-opus-4-8'])
    await flushPromises()

    expect(getModelDefaultPricing).not.toHaveBeenCalled()
    for (const emitted of emittedEntries(wrapper)) {
      expect(emitted.input_price).toBe('1.5')
    }
  })
})
