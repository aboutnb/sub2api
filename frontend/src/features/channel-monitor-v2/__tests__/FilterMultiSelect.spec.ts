import { afterEach, describe, expect, it } from 'vitest'
import { enableAutoUnmount, mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import { createI18n } from 'vue-i18n'
import FilterMultiSelect from '../FilterMultiSelect.vue'

enableAutoUnmount(afterEach)

function mountFilter(compact = false) {
  return mount(FilterMultiSelect, {
    attachTo: document.body,
    props: {
      label: 'Platform', allLabel: 'All', modelValue: [], compact,
      options: [{ value: 'openai', label: 'OpenAI', count: 12 }, { value: 'claude', label: 'Claude' }],
    },
    global: { plugins: [createI18n({ legacy: false, locale: 'en', messages: {
      en: { channelMonitorV2: { filters: { labelValue: '{label}: {value}', selectedCount: '{count} selected' } } },
    } })] },
  })
}

function options() {
  return [...document.querySelectorAll<HTMLButtonElement>('[role="listbox"] [role="option"]')]
}

describe('monitor filter buttons', () => {
  it.each([false, true])('uses shared buttons in compact=%s and preserves multi-selection', async (compact) => {
    const wrapper = mountFilter(compact)
    const trigger = wrapper.get('button')
    expect(trigger.classes()).toEqual(expect.arrayContaining(['btn', 'btn-ghost']))
    await trigger.trigger('click')
    expect(trigger.attributes('aria-expanded')).toBe('true')
    expect(options()).toHaveLength(3)
    expect(options().every(option => option.classList.contains('workspace-option'))).toBe(true)
    expect(options()[0].getAttribute('aria-selected')).toBe('true')

    options()[1].click()
    expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual([['openai']])
    await wrapper.setProps({ modelValue: ['openai'] })
    expect(options()[1].getAttribute('aria-selected')).toBe('true')
    expect(options()[0].getAttribute('aria-selected')).toBe('false')
    options()[2].click()
    expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual([['openai', 'claude']])
    await wrapper.setProps({ modelValue: ['openai', 'claude'] })
    options()[1].click()
    expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual([['claude']])
    options()[0].click()
    expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual([[]])
    expect(trigger.attributes('aria-expanded')).toBe('true')
  })

  it('dismisses on Escape and outside clicks without changing selection', async () => {
    const wrapper = mountFilter()
    await wrapper.get('button').trigger('click')
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    await nextTick()
    expect(wrapper.get('button').attributes('aria-expanded')).toBe('false')
    await wrapper.get('button').trigger('click')
    document.body.dispatchEvent(new MouseEvent('mousedown', { bubbles: true }))
    await nextTick()
    expect(wrapper.get('button').attributes('aria-expanded')).toBe('false')
    expect(wrapper.emitted('update:modelValue')).toBeUndefined()
  })
})
