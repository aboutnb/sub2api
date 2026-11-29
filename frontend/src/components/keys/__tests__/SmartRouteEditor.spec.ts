import { afterEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, mount } from '@vue/test-utils'
import SmartRouteEditor from '../SmartRouteEditor.vue'
import type { SmartRouteFormState } from '@/types/smart-routing'

vi.mock('vue-i18n', async original => ({
  ...await original<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key }),
}))
enableAutoUnmount(afterEach)

function mountEditor(mode: 'single' | 'smart' = 'smart', enabled = true) {
  const modelValue: SmartRouteFormState = {
    mode, group_id: null, candidate_group_ids: [], strategy: 'auto',
    weights: { price: 30, speed: 30, success: 40 },
    rate_guard: { enabled: false, max_rate_multiplier: 2, max_image_rate_multiplier: 3 },
    cross_platform: false, managed: false,
  }
  return mount(SmartRouteEditor, {
    props: { modelValue, groups: [], userGroupRates: {}, enabled },
    global: { stubs: { Select: true, GroupBadge: true, GroupOptionItem: true, Icon: true } },
  })
}

describe('smart route shared controls', () => {
  it('uses a labeled shared switch and preserves both rate limits when toggled', async () => {
    const wrapper = mountEditor()
    const guard = wrapper.get('[role="switch"][aria-label="smartRouting.rateGuard"]')
    expect(guard.attributes('aria-checked')).toBe('false')
    await guard.trigger('click')
    const next = wrapper.emitted('update:modelValue')![0][0] as SmartRouteFormState
    expect(next.rate_guard).toEqual({ enabled: true, max_rate_multiplier: 2, max_image_rate_multiplier: 3 })
    expect(wrapper.props('modelValue').rate_guard.enabled).toBe(false)
    await wrapper.setProps({ modelValue: next })
    expect(guard.attributes('aria-checked')).toBe('true')
    await guard.trigger('click')
    expect((wrapper.emitted('update:modelValue')![1][0] as SmartRouteFormState).rate_guard.enabled).toBe(false)
  })

  it('keeps unavailable smart mode disabled', async () => {
    const wrapper = mountEditor('single', false)
    const smart = wrapper.findAll('[role="radio"]')[1]
    expect(smart.classes()).toEqual(expect.arrayContaining(['btn', 'btn-ghost']))
    expect(smart.attributes('disabled')).toBeDefined()
    await smart.trigger('click')
    expect(wrapper.emitted('update:modelValue')).toBeUndefined()
  })

  it('updates a strategy through shared pressed buttons', async () => {
    const wrapper = mountEditor()
    const strategies = wrapper.findAll('button[aria-pressed]')
    expect(strategies).toHaveLength(5)
    for (const choice of strategies) expect(choice.classes()).toEqual(expect.arrayContaining(['btn', 'btn-ghost']))
    await strategies[1].trigger('click')
    const next = wrapper.emitted('update:modelValue')![0][0] as SmartRouteFormState
    expect(next.strategy).toBe('price')
    await wrapper.setProps({ modelValue: next })
    expect(strategies[1].attributes('aria-pressed')).toBe('true')
    expect(strategies[0].attributes('aria-pressed')).toBe('false')
  })
})
