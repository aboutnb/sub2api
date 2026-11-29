import { defineComponent } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Channel, CreateChannelRequest, UpdateChannelRequest } from '@/api/admin/channels'
import ChannelsView from '@/views/admin/ChannelsView.vue'
import PricingEntryCard from '@/components/admin/channel/PricingEntryCard.vue'

const { list, create, update, getGroups, showError } = vi.hoisted(() => ({
  list: vi.fn(), create: vi.fn(), update: vi.fn(), getGroups: vi.fn(), showError: vi.fn()
}))

vi.mock('@/api/admin', () => ({
  adminAPI: {
    channels: { list, create, update },
    groups: { getAll: getGroups },
    settings: { getWebSearchEmulationConfig: vi.fn().mockResolvedValue({ enabled: false }) }
  }
}))
vi.mock('@/api/admin/channels', () => ({
  default: { getModelDefaultPricing: vi.fn().mockResolvedValue({ found: false }) }
}))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showSuccess: vi.fn(), showError }) }))
vi.mock('vue-i18n', async () => ({
  ...await vi.importActual<typeof import('vue-i18n')>('vue-i18n'),
  useI18n: () => ({ t: (key: string) => key })
}))

function mountView() {
  return mount(ChannelsView, {
    global: {
      stubs: {
        AppLayout: defineComponent({ template: '<main><slot /></main>' }),
        TablePageLayout: defineComponent({
          template: '<section><slot name="filters" /><slot name="table" /><slot name="pagination" /></section>'
        }),
        BaseDialog: defineComponent({
          props: ['show'], template: '<section v-if="show"><slot /><slot name="footer" /></section>'
        }),
        DataTable: defineComponent({
          props: ['data'],
          template: '<div v-for="row in data" :key="row.id"><slot name="cell-actions" :row="row" /></div>'
        }),
        Pagination: true, ConfirmDialog: true, EmptyState: true,
        Select: true, Icon: true, PlatformIcon: true
      }
    }
  })
}

type View = ReturnType<typeof mountView>

async function clickButton(wrapper: View, text: string) {
  const button = wrapper.findAll('button').find(button => button.text() === text)
  expect(button).toBeDefined()
  await button!.trigger('click')
  await flushPromises()
}

function multiplierInput(wrapper: View) {
  return wrapper.findAll('label')
    .find(label => label.text() === 'admin.channels.form.ultrafastMultiplier')!
    .element.parentElement!.querySelector('input')!
}

function makeChannel(): Channel {
  return {
    id: 1, name: 'Ultra Fast channel', description: '', status: 'active',
    billing_model_source: 'channel_mapped', restrict_models: false,
    features_config: {}, group_ids: [22], model_pricing: [], model_mapping: {},
    apply_pricing_to_account_stats: false, account_stats_pricing_rules: [],
    created_at: '2026-01-01T00:00:00Z', updated_at: '2026-01-01T00:00:00Z'
  }
}

describe('ChannelsView Ultra Fast pricing', () => {
  let stored: Channel[]

  beforeEach(() => {
    vi.clearAllMocks()
    localStorage.clear()
    stored = []
    list.mockImplementation(async () => ({ items: stored, total: stored.length }))
    getGroups.mockResolvedValue([{ id: 22, name: 'OpenAI group', platform: 'openai', rate_multiplier: 1 }])
    create.mockImplementation(async (request: CreateChannelRequest) => {
      stored = [{ ...makeChannel(), ...request } as Channel]
      return stored[0]
    })
    update.mockImplementation(async (_id: number, request: UpdateChannelRequest) => {
      stored = [{ ...stored[0], ...request } as Channel]
      return stored[0]
    })
  })

  async function createPricingForm() {
    const wrapper = mountView()
    await flushPromises()
    await clickButton(wrapper, 'admin.channels.createChannel')
    await wrapper.get('input[required]').setValue('Ultra Fast channel')
    await wrapper.findAll('label').find(label => label.text() === 'admin.groups.platforms.openai')!
      .get('input[type="checkbox"]').setValue(true)
    await clickButton(wrapper, 'admin.groups.platforms.openai')
    await wrapper.findAll('label').find(label => label.text().includes('OpenAI group'))!
      .get('input[type="checkbox"]').setValue(true)
    await wrapper.get('[data-testid="add-channel-pricing"]').trigger('click')
    await flushPromises()
    const modelInput = wrapper.get('input[placeholder="admin.channels.form.modelsPlaceholder"]')
    await modelInput.setValue('gpt-6-astra')
    await modelInput.trigger('keydown', { key: 'Enter' })
    await flushPromises()
    return wrapper
  }

  async function setMultiplier(wrapper: View, value: string) {
    multiplierInput(wrapper).value = value
    multiplierInput(wrapper).dispatchEvent(new Event('input', { bubbles: true }))
    await flushPromises()
  }

  it('validates and round-trips CNY prices and peak periods through the channel form', async () => {
    const wrapper = await createPricingForm()
    await clickButton(wrapper, 'admin.channels.form.basicSettings')
    const currency = wrapper.findAllComponents({ name: 'Select' }).find(select => select.attributes('aria-label') === 'admin.channels.form.billingCurrency')!
    expect(currency).toBeDefined()
    currency.vm.$emit('update:modelValue', 'CNY')
    await flushPromises()
    await wrapper.get('#channel-form').trigger('submit')
    await flushPromises()
    expect(create).not.toHaveBeenCalled()
    expect(showError).toHaveBeenCalledWith('admin.channels.form.cnyPriceRequired')
    showError.mockClear()
    await clickButton(wrapper, 'admin.groups.platforms.openai')
    const card = wrapper.findComponent(PricingEntryCard)
    expect(card.props('currency')).toBe('CNY')
    card.vm.$emit('update', { ...card.props('entry'), input_price: 10, output_price: 20, cache_write_price: 0, cache_read_price: 1,
      time_pricing: { timezone: 'Asia/Shanghai', periods: [{ start_time: '22:00:00', end_time: '02:00:00', multiplier: '1.20' }] } })
    await flushPromises()
    await wrapper.get('#channel-form').trigger('submit')
    await flushPromises()
    expect(showError).not.toHaveBeenCalled()
    expect(create).toHaveBeenCalledOnce()
    expect(create.mock.lastCall![0].features_config.billing_currency).toBe('CNY')
    expect(create.mock.lastCall![0].model_pricing[0].input_price).toBe(10e-6)
    await clickButton(wrapper, 'common.edit')
    await clickButton(wrapper, 'admin.groups.platforms.openai')
    const reopened = wrapper.findComponent(PricingEntryCard)
    expect(reopened.props('currency')).toBe('CNY')
    expect(reopened.props('entry').input_price).toBe(10)
    expect(reopened.props('entry').time_pricing?.periods[0].multiplier).toBe('1.20')
    await wrapper.get('#channel-form').trigger('submit')
    await flushPromises()
    expect(update.mock.lastCall![1].features_config.billing_currency).toBe('CNY')
    expect(update.mock.lastCall![1].model_pricing[0].time_pricing.periods[0].multiplier).toBe(1.2)
    wrapper.unmount()
  })

  it('keeps the compact statistics rule editor editable and removable', async () => {
    const wrapper = await createPricingForm()
    await clickButton(wrapper, '+ admin.channels.form.addRule')
    const name = wrapper.get('input[aria-label="admin.channels.form.ruleName"]')
    await name.setValue('Reporting rate')
    expect((name.element as HTMLInputElement).value).toBe('Reporting rate')
    expect(wrapper.get('input[aria-label="admin.channels.form.searchAccountPlaceholder"]').exists()).toBe(true)
    const rule = name.element.parentElement!.parentElement!
    const group = rule.querySelector<HTMLInputElement>('input[type="checkbox"]')!
    expect(group).not.toBeNull()
    group.checked = true
    group.dispatchEvent(new Event('change', { bubbles: true }))
    await flushPromises()
    expect(group.closest('label')!.classList.contains('bg-primary-50')).toBe(true)
    group.checked = false
    group.dispatchEvent(new Event('change', { bubbles: true }))
    await flushPromises()
    expect(group.closest('label')!.classList.contains('bg-primary-50')).toBe(false)
    await clickButton(wrapper, 'common.delete')
    expect(wrapper.find('input[aria-label="admin.channels.form.ruleName"]').exists()).toBe(false)
    expect(create).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('renders channel groups as open, touch-friendly options', async () => {
    const wrapper = await createPricingForm()
    const picker = wrapper.get('[data-testid="channel-group-picker"]')
    const group = wrapper.findAll('label').find(label => label.text().includes('OpenAI group'))!

    expect(picker.classes()).toContain('border-t')
    expect(picker.classes()).not.toContain('rounded-lg')
    expect(picker.classes()).not.toContain('bg-gray-50')
    expect(group.classes()).toContain('min-h-9')
    expect(group.classes()).not.toContain('border')
    expect(group.get('input').classes()).toContain('h-4')
    expect(group.classes()).toContain('bg-primary-50')

    await group.get('input').setValue(false)
    expect(group.classes()).not.toContain('bg-primary-50')
    wrapper.unmount()
  })

  it('persists, reopens, updates and clears the multiplier through the real pricing card', async () => {
    const wrapper = await createPricingForm()
    await setMultiplier(wrapper, '3')
    await wrapper.get('#channel-form').trigger('submit')
    await flushPromises()
    expect(showError).not.toHaveBeenCalled()
    expect(create).toHaveBeenCalledOnce()
    expect(create.mock.calls[0][0].model_pricing[0].ultrafast_multiplier).toBe(3)

    for (const [previous, next] of [['3', '1.25'], ['1.25', '']]) {
      await clickButton(wrapper, 'common.edit')
      await clickButton(wrapper, 'admin.groups.platforms.openai')
      expect(multiplierInput(wrapper).value).toBe(previous)
      await setMultiplier(wrapper, next)
      await wrapper.get('#channel-form').trigger('submit')
      await flushPromises()
      expect(showError).not.toHaveBeenCalled()
      expect(update.mock.lastCall![1].model_pricing[0].ultrafast_multiplier).toBe(next ? Number(next) : null)
    }
    await clickButton(wrapper, 'common.edit')
    await clickButton(wrapper, 'admin.groups.platforms.openai')
    expect(multiplierInput(wrapper).value).toBe('')
    wrapper.unmount()
  })

  it.each(['0', '-1'])('rejects a non-positive multiplier %s before sending a request', async value => {
    const wrapper = await createPricingForm()
    await setMultiplier(wrapper, value)
    await wrapper.get('#channel-form').trigger('submit')
    await flushPromises()
    expect(showError).toHaveBeenCalledWith(expect.stringContaining('admin.channels.form.multiplierPositive'))
    expect(create).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('shows Ultra Fast only for OpenAI channel pricing', async () => {
    const wrapper = await createPricingForm()
    const entry = wrapper.findComponent(PricingEntryCard).props('entry')
    for (const [platform, enabled, visible] of [
      ['openai', true, true], ['anthropic', true, false], ['openai', false, false]
    ] as const) {
      const card = mount(PricingEntryCard, { props: { entry, platform, enableTierMultipliers: enabled } })
      expect(card.text().includes('admin.channels.form.ultrafastMultiplier')).toBe(visible)
      card.unmount()
    }
    wrapper.unmount()
  })
})
