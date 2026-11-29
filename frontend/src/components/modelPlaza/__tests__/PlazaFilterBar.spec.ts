import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import PlazaFilterBar from '../PlazaFilterBar.vue'
import Select from '@/components/common/Select.vue'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

function render() {
  return mount(PlazaFilterBar, {
    props: {
      platforms: ['openai', 'anthropic'],
      groups: [
        { id: 1, name: 'Default', platform: 'openai', rate: 1 },
        { id: 2, name: 'Other', platform: 'anthropic', rate: 2 },
      ],
      rates: [1, 2],
      platform: 'openai',
      groupId: 'all',
      rate: 'all',
      search: 'gpt',
    },
    global: { stubs: { Icon: true, PlatformIcon: true, Select: true } },
  })
}

describe('PlazaFilterBar', () => {
  it('announces selected filters and preserves dependent option availability', async () => {
    const wrapper = render()
    const button = (text: string) => wrapper.findAll('button').find((b) => b.text() === text)!
    expect(button('openai').attributes('aria-pressed')).toBe('true')
    expect(button('anthropic').attributes('aria-pressed')).toBe('false')
    const [groups, rates] = wrapper.findAllComponents(Select)
    expect(groups.props('options')[2].disabled).toBe(true)
    expect(rates.props('options')[2].disabled).toBe(true)
    groups.vm.$emit('update:modelValue', 1)
    rates.vm.$emit('update:modelValue', 1)
    await button('anthropic').trigger('click')
    expect(wrapper.emitted('update:groupId')).toEqual([[1]])
    expect(wrapper.emitted('update:rate')).toEqual([[1]])
    expect(wrapper.emitted('update:platform')).toEqual([['anthropic']])
    await wrapper.setProps({ platform: 'all' })
    expect(groups.props('options')[2].disabled).toBe(false)
    expect(rates.props('options')[2].disabled).toBe(false)
    wrapper.unmount()
  })

  it('labels search and emits edits and clearing without mutating filters', async () => {
    const wrapper = render()
    const input = wrapper.get('input')
    expect(wrapper.get('label').attributes('for')).toBe(input.attributes('id'))
    await input.setValue('claude')
    await wrapper.get('button[aria-label="common.clear"]').trigger('click')
    expect(wrapper.emitted('update:search')).toEqual([['claude'], ['']])
    expect(wrapper.emitted('update:platform')).toBeUndefined()
    await wrapper.setProps({ search: '' })
    expect(wrapper.find('button[aria-label="common.clear"]').exists()).toBe(false)
    wrapper.unmount()
  })
})
