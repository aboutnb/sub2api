import { afterEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, mount } from '@vue/test-utils'
import PlazaFilterBar from '../PlazaFilterBar.vue'
import Select from '@/components/common/Select.vue'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
enableAutoUnmount(afterEach)

function render() {
  return mount(PlazaFilterBar, {
    props: {
      platforms: ['openai', 'anthropic'],
      groups: [
        { id: 1, name: 'Default', platform: 'openai', rate: 1 },
        { id: 2, name: 'Other', platform: 'anthropic', rate: 2 }
      ],
      rates: [1, 2], platform: 'openai', groupId: 'all', rate: 'all', search: 'gpt'
    },
    global: { stubs: { Icon: true, PlatformIcon: true, Select: true } }
  })
}

describe('PlazaFilterBar', () => {
  it('uses shared query styling and keeps search full-width on mobile', () => {
    const wrapper = render()
    expect(wrapper.get('.plaza-filter-controls').classes()).toContain('query-controls')
    expect(wrapper.get('input').element.parentElement?.classList.contains('max-sm:col-span-2')).toBe(true)
    expect(wrapper.get('.plaza-clear').classes()).toContain('h-full')
    expect(wrapper.findAllComponents(Select)).toHaveLength(2)
  })

  it('preserves dependent filters and emits selected values', async () => {
    const wrapper = render()
    const button = (text: string) => wrapper.findAll('button').find(b => b.text() === text)!
    expect(button('openai').attributes('aria-pressed')).toBe('true')
    expect(button('anthropic').attributes('aria-pressed')).toBe('false')
    const [groups, rates] = wrapper.findAllComponents(Select)
    expect(groups!.props('options')[2].disabled).toBe(true)
    expect(rates!.props('options')[2].disabled).toBe(true)
    groups!.vm.$emit('update:modelValue', 1)
    rates!.vm.$emit('update:modelValue', 1)
    await button('anthropic').trigger('click')
    expect(wrapper.emitted('update:groupId')).toEqual([[1]])
    expect(wrapper.emitted('update:rate')).toEqual([[1]])
    expect(wrapper.emitted('update:platform')).toEqual([['anthropic']])
    await wrapper.setProps({ platform: 'all', groupId: 1 })
    expect(button('anthropic').attributes('disabled')).toBeDefined()
    await wrapper.setProps({ groupId: 'all' })
    expect(groups!.props('options')[2].disabled).toBe(false)
    expect(rates!.props('options')[2].disabled).toBe(false)
    expect(button('anthropic').attributes('disabled')).toBeUndefined()
  })

  it('labels search and clears text without changing other filters', async () => {
    const wrapper = render()
    const input = wrapper.get('input')
    expect(input.attributes('aria-label')).toBe('modelPlaza.filters.searchPlaceholder')
    await input.setValue('claude')
    await wrapper.get('button[aria-label="common.clear"]').trigger('click')
    expect(wrapper.emitted('update:search')).toEqual([['claude'], ['']])
    expect(wrapper.emitted('update:platform')).toBeUndefined()
    await wrapper.setProps({ search: '' })
    expect(wrapper.find('button[aria-label="common.clear"]').exists()).toBe(false)
  })
})
