import { afterEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, mount } from '@vue/test-utils'
import AccountGroupsCell from '../AccountGroupsCell.vue'
import type { Group } from '@/types'

enableAutoUnmount(afterEach)
afterEach(() => vi.restoreAllMocks())

vi.mock('vue-i18n', async (importOriginal) => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key }),
}))

const groups = Array.from({ length: 6 }, (_, index) => ({
  id: index + 1,
  name: `Group ${index + 1}`,
  platform: 'openai',
}) as Group)

function render() {
  return mount(AccountGroupsCell, {
    attachTo: document.body,
    props: { groups },
    global: {
      stubs: { transition: true, GroupBadge: { props: ['name'], template: '<span>{{ name }}</span>' } },
    },
  })
}

describe('AccountGroupsCell', () => {
  it('opens all groups and returns focus on Escape', async () => {
    const wrapper = render()
    const trigger = wrapper.get('button')
    expect(trigger.text()).toBe('+3')
    expect(wrapper.text()).not.toContain('Group 6')
    await trigger.trigger('click')
    const panel = document.getElementById(trigger.attributes('aria-controls'))!
    expect(panel.textContent).toContain('Group 6')
    expect(trigger.attributes('aria-expanded')).toBe('true')
    expect(document.activeElement).toBe(panel.querySelector('button'))
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    await wrapper.vm.$nextTick()
    expect(trigger.attributes('aria-expanded')).toBe('false')
    expect(document.activeElement).toBe(trigger.element)
  })

  it('bounds the list on narrow screens and repositions when resized', async () => {
    const width = vi.spyOn(window, 'innerWidth', 'get').mockReturnValue(320)
    vi.spyOn(window, 'innerHeight', 'get').mockReturnValue(568)
    const wrapper = render()
    const trigger = wrapper.get('button')
    vi.spyOn(trigger.element, 'getBoundingClientRect').mockReturnValue({
      top: 480, bottom: 512, left: 280, right: 312, width: 32, height: 32,
    } as DOMRect)
    await trigger.trigger('click')
    const panel = document.getElementById(trigger.attributes('aria-controls'))!
    expect(panel.style.width).toBe('304px')
    expect(panel.style.left).toBe('8px')
    expect(panel.style.top).toBe('auto')
    expect(Number.parseInt(panel.style.maxHeight)).toBeLessThan(568)
    width.mockReturnValue(280)
    window.dispatchEvent(new Event('resize'))
    await wrapper.vm.$nextTick()
    expect(panel.style.width).toBe('264px')
    const close = panel.querySelector('button')!
    close.click()
    await wrapper.vm.$nextTick()
    expect(trigger.attributes('aria-expanded')).toBe('false')
    expect(document.activeElement).toBe(trigger.element)
  })

  it('closes when the overflow groups disappear', async () => {
    const wrapper = render()
    await wrapper.get('button').trigger('click')
    await wrapper.setProps({ groups: groups.slice(0, 2) })
    expect(wrapper.find('button').exists()).toBe(false)
    expect(document.querySelector('[role="region"]')).toBeNull()
  })
})
