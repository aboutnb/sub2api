import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import MonitorAdvancedRequestConfig from '../MonitorAdvancedRequestConfig.vue'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

const prefix = 'admin.channelMonitor.advanced.'
function render() {
  return mount(MonitorAdvancedRequestConfig, {
    props: { extraHeaders: {}, bodyOverrideMode: 'merge', bodyOverride: null },
  })
}

describe('advanced monitor request controls', () => {
  it('uses shared mode buttons and clears the override when turning it off', async () => {
    const wrapper = render()
    const modes = wrapper.findAll('button[aria-pressed]')
    expect(modes).toHaveLength(3)
    expect(modes.every(button => button.classes().includes('btn-ghost'))).toBe(true)
    await modes.find(button => button.text() === prefix + 'bodyModeOff')!.trigger('click')
    expect(wrapper.emitted('update:bodyOverrideMode')?.at(-1)).toEqual(['off'])
    expect(wrapper.emitted('update:bodyOverride')?.at(-1)).toEqual([null])
    await wrapper.setProps({ bodyOverrideMode: 'off' })
    expect(wrapper.get('button[aria-pressed="true"]').text()).toBe(prefix + 'bodyModeOff')
    expect(wrapper.find('textarea').exists()).toBe(false)
    wrapper.unmount()
  })

  it('labels header rows distinctly and preserves header editing/removal', async () => {
    const wrapper = render()
    await wrapper.findAll('button').find(b => b.text().includes('headerAddRow'))!.trigger('click')
    const inputs = wrapper.findAll('input')
    expect(new Set(inputs.map(input => input.attributes('aria-label'))).size).toBe(4)
    await inputs[0].setValue('X-Test')
    await inputs[1].setValue('example')
    await inputs[1].trigger('blur')
    expect(wrapper.emitted('update:extraHeaders')?.at(-1)).toEqual([{ 'X-Test': 'example' }])
    await wrapper.find('button[aria-label]').trigger('click')
    expect(wrapper.emitted('update:extraHeaders')?.at(-1)).toEqual([{}])
    wrapper.unmount()
  })

  it('exposes header validation without emitting invalid headers', async () => {
    const wrapper = render()
    await wrapper.find('input').setValue('Invalid:Name')
    await wrapper.find('input').trigger('blur')
    expect(wrapper.find('input').attributes('aria-invalid')).toBe('true')
    expect(wrapper.find('[role="alert"]').text()).toBe(prefix + 'headerNameInvalid')
    expect(wrapper.emitted('update:extraHeaders')).toBeUndefined()
    wrapper.unmount()
  })

  it('exposes selected mode and clears JSON error after valid input', async () => {
    const wrapper = render()
    expect(wrapper.findAll('button[aria-pressed="true"]')).toHaveLength(1)
    const body = wrapper.find('textarea')
    expect(body.attributes('aria-label')).toBe(prefix + 'bodyJson')
    await body.setValue('[]')
    await body.trigger('blur')
    expect(body.attributes('aria-invalid')).toBe('true')
    expect(wrapper.find('[role="alert"]').exists()).toBe(true)
    await body.setValue('{"max_tokens":100}')
    await body.trigger('blur')
    expect(body.attributes('aria-invalid')).toBe('false')
    expect(wrapper.emitted('update:bodyOverride')?.at(-1)).toEqual([{ max_tokens: 100 }])
    wrapper.unmount()
  })
})
