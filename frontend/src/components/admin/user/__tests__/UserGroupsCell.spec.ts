import { afterEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import UserGroupsCell from '../UserGroupsCell.vue'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

const exclusive = [{ id: 7, name: 'Private group with a long descriptive name' }, { id: 8, name: 'Second group' }]
function create() {
  return mount(UserGroupsCell, {
    attachTo: document.body,
    props: { exclusive, publicGroups: [{ id: 9, name: 'Public group' }] },
    global: { stubs: { Icon: true, HelpTooltip: { template: '<div><slot name="trigger" /><slot /></div>' } } },
  })
}

afterEach(() => vi.restoreAllMocks())

describe('UserGroupsCell', () => {
  it('opens outside table clipping, focuses a choice and preserves the replacement target', async () => {
    const wrapper = create()
    try {
      const trigger = wrapper.get('button[aria-haspopup="dialog"]')
      await trigger.trigger('click')
      await flushPromises()
      const panel = document.querySelector<HTMLElement>('[role="dialog"]')!
      expect(wrapper.element.contains(panel)).toBe(false)
      expect(trigger.attributes('aria-controls')).toBe(panel.id)
      const choices = panel.querySelectorAll<HTMLButtonElement>('button')
      expect(document.activeElement).toBe(choices[0])
      choices[1].click()
      await flushPromises()
      expect(wrapper.emitted('replace')).toEqual([[exclusive[1]]])
      expect(document.querySelector('[role="dialog"]')).toBeNull()
      expect(document.activeElement).toBe(trigger.element)
    } finally { wrapper.unmount() }
  })

  it('clamps a near-edge menu and dismisses with Escape or outside focus', async () => {
    vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockReturnValue({ top: 700, bottom: 730, right: 1000 } as DOMRect)
    const wrapper = create()
    try {
      const trigger = wrapper.get('button[aria-haspopup="dialog"]')
      await trigger.trigger('click')
      await flushPromises()
      const panel = document.querySelector<HTMLElement>('[role="dialog"]')!
      expect(parseFloat(panel.style.left) + parseFloat(panel.style.width)).toBeLessThanOrEqual(window.innerWidth - 16)
      expect(panel.style.bottom).not.toBe('')
      document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
      await flushPromises()
      expect(trigger.attributes('aria-expanded')).toBe('false')
      expect(document.activeElement).toBe(trigger.element)
      await trigger.trigger('click')
      await flushPromises()
      document.body.dispatchEvent(new FocusEvent('focusin', { bubbles: true }))
      await flushPromises()
      expect(document.querySelector('[role="dialog"]')).toBeNull()
      expect(wrapper.emitted('replace')).toBeUndefined()
    } finally { wrapper.unmount() }
  })

  it('renders empty groups without an action and removes an open panel on unmount', async () => {
    const wrapper = create()
    await wrapper.get('button').trigger('click')
    await flushPromises()
    wrapper.unmount()
    expect(document.querySelector('[role="dialog"]')).toBeNull()
    const empty = mount(UserGroupsCell, { props: { exclusive: [], publicGroups: [] } })
    expect(empty.text()).toBe('-')
    expect(empty.find('button').exists()).toBe(false)
    empty.unmount()
  })
})
