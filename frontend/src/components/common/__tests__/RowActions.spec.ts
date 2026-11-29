import { afterEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import RowActions from '../RowActions.vue'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
const wrappers: ReturnType<typeof mount>[] = []
afterEach(() => { wrappers.splice(0).forEach(wrapper => wrapper.unmount()); document.body.innerHTML = ''; vi.restoreAllMocks() })

function render() {
  const wrapper = mount(RowActions, {
    attachTo: document.body,
    slots: { default: '<button disabled>Disabled</button><button data-action>Copy</button><button>Delete</button>' },
  })
  wrappers.push(wrapper)
  return wrapper
}

describe('RowActions', () => {
  it('focuses an enabled action and restores the trigger on Escape', async () => {
    const wrapper = render()
    const focus = vi.spyOn(HTMLElement.prototype, 'focus')
    const trigger = wrapper.get('button')
    await trigger.trigger('click')
    await flushPromises()
    expect(document.activeElement).toBe(document.querySelector('[data-action]'))
    expect(focus).toHaveBeenLastCalledWith({ preventScroll: true })
    expect(trigger.attributes('aria-expanded')).toBe('true')
    document.activeElement?.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    await flushPromises()
    expect(trigger.attributes('aria-expanded')).toBe('false')
    expect(document.activeElement).toBe(trigger.element)
    expect(focus).toHaveBeenLastCalledWith({ preventScroll: true })
  })

  it('closes on selection and outside pointer interaction', async () => {
    const wrapper = render()
    const trigger = wrapper.get('button')
    await trigger.trigger('click')
    await flushPromises()
    ;(document.querySelector('[data-action]') as HTMLButtonElement).click()
    await flushPromises()
    expect(trigger.attributes('aria-expanded')).toBe('false')
    await trigger.trigger('click')
    await flushPromises()
    document.body.dispatchEvent(new Event('pointerdown', { bubbles: true }))
    await flushPromises()
    expect(trigger.attributes('aria-expanded')).toBe('false')
  })

  it('keeps panel scrolling local but dismisses on surrounding scroll', async () => {
    const wrapper = render()
    const trigger = wrapper.get('button')
    await trigger.trigger('click')
    await flushPromises()
    document.querySelector('.row-actions-panel')!.dispatchEvent(new Event('scroll'))
    expect(trigger.attributes('aria-expanded')).toBe('true')
    window.dispatchEvent(new Event('scroll'))
    await flushPromises()
    expect(trigger.attributes('aria-expanded')).toBe('false')
  })
})
