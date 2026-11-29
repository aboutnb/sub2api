import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import EmptyState from '../EmptyState.vue'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

describe('EmptyState', () => {
  it('renders the supplied empty-list message without an empty description', () => {
    const wrapper = mount(EmptyState, { props: { message: 'No requests in this period' } })
    expect(wrapper.get('h3').text()).toBe('No requests in this period')
    expect(wrapper.find('p').exists()).toBe(false)
  })

  it('prefers an explicit title and keeps its description', () => {
    const wrapper = mount(EmptyState, {
      props: { title: 'No results', message: 'Fallback', description: 'Try changing the filter' },
    })
    expect(wrapper.get('h3').text()).toBe('No results')
    expect(wrapper.get('p').text()).toBe('Try changing the filter')
  })

  it('emits its action without submitting the surrounding form', async () => {
    const wrapper = mount(EmptyState, { props: { actionText: 'Create', actionIcon: false } })
    const button = wrapper.get('button')
    expect(button.attributes('type')).toBe('button')
    await button.trigger('click')
    expect(wrapper.emitted('action')).toHaveLength(1)
  })
})
