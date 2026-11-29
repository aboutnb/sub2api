import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import HelpTooltip from '@/components/common/HelpTooltip.vue'
import { i18n, loadLocaleMessages } from '@/i18n'

function getTooltipElement(): HTMLDivElement {
  const tooltip = document.body.querySelector('[role="tooltip"]')
  if (!(tooltip instanceof HTMLDivElement)) {
    throw new Error('tooltip element not found')
  }
  return tooltip
}

describe('HelpTooltip', () => {
  beforeEach(async () => {
    await loadLocaleMessages('zh')
    i18n.global.locale.value = 'zh'
  })
  afterEach(() => {
    vi.restoreAllMocks()
    vi.unstubAllGlobals()
    document.body.innerHTML = ''
  })

  it('keeps fixed positioning in viewport coordinates and flips near the top edge', async () => {
    vi.stubGlobal('innerWidth', 390)
    vi.stubGlobal('innerHeight', 844)
    vi.stubGlobal('scrollY', 500)
    const wrapper = mount(HelpTooltip, { global: { plugins: [i18n] }, attachTo: document.body, props: { content: 'details' } })
    const trigger = wrapper.get('.group')
    const tooltip = getTooltipElement()
    expect(tooltip.classList.contains('bg-surface')).toBe(true)
    expect(tooltip.classList.contains('shadow-lg')).toBe(false)
    expect(trigger.classes()).toContain('help-tooltip-trigger')
    vi.spyOn(trigger.element, 'getBoundingClientRect').mockReturnValue({
      left: 360, top: 5, bottom: 37, width: 32, height: 32,
    } as DOMRect)
    vi.spyOn(tooltip, 'getBoundingClientRect').mockReturnValue({ width: 256, height: 100 } as DOMRect)
    await trigger.trigger('focus')
    await nextTick()
    expect(tooltip.style.left).toBe('126px')
    expect(tooltip.style.top).toBe('45px')
    expect(trigger.attributes('aria-describedby')).toBe(tooltip.id)
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    await nextTick()
    expect(tooltip.style.display).toBe('none')
    wrapper.unmount()
  })

  it('keeps the existing hover interaction by default', async () => {
    const wrapper = mount(HelpTooltip, {
      attachTo: document.body,
      props: {
        content: 'hover details',
      },
      global: { plugins: [i18n] },
    })

    const trigger = wrapper.get('.group')
    const tooltip = getTooltipElement()

    expect(tooltip.style.display).toBe('none')

    await trigger.trigger('mouseenter')
    await nextTick()
    expect(tooltip.style.display).not.toBe('none')

    await trigger.trigger('mouseleave')
    await nextTick()
    expect(tooltip.style.display).toBe('none')

    wrapper.unmount()
  })

  it('keeps a hover tooltip open while the pointer moves between the trigger and the tooltip', async () => {
    const wrapper = mount(HelpTooltip, {
      attachTo: document.body,
      props: {
        content: 'copyable details',
      },
      global: { plugins: [i18n] },
    })

    const trigger = wrapper.get('.group')
    const tooltip = getTooltipElement()

    await trigger.trigger('mouseenter')
    await nextTick()
    expect(tooltip.style.display).not.toBe('none')

    await trigger.trigger('mouseleave', { relatedTarget: tooltip })
    await nextTick()
    expect(tooltip.style.display).not.toBe('none')

    tooltip.dispatchEvent(new MouseEvent('mouseleave', { relatedTarget: trigger.element }))
    await nextTick()
    expect(tooltip.style.display).not.toBe('none')

    tooltip.dispatchEvent(new MouseEvent('mouseleave', { relatedTarget: null }))
    await nextTick()
    expect(tooltip.style.display).toBe('none')

    wrapper.unmount()
  })

  it('supports click-to-toggle details and closes on outside click', async () => {
    const wrapper = mount(HelpTooltip, {
      attachTo: document.body,
      props: {
        content: 'click details',
        trigger: 'click',
      },
      global: { plugins: [i18n] },
    })

    const trigger = wrapper.get('.group')
    const tooltip = getTooltipElement()

    expect(tooltip.style.display).toBe('none')

    await trigger.trigger('click')
    await nextTick()
    expect(tooltip.style.display).not.toBe('none')
    expect(tooltip.textContent).toContain('click details')

    const closeButton = tooltip.querySelector('button[aria-label="关闭"]')
    if (!(closeButton instanceof HTMLButtonElement)) {
      throw new Error('close button not found')
    }
    expect([...closeButton.classList]).toEqual(expect.arrayContaining(['btn', 'btn-ghost', 'btn-icon']))
    expect(closeButton.type).toBe('button')
    expect(tooltip.querySelector('.help-tooltip-click-content')).not.toBeNull()
    closeButton.focus()
    closeButton.click()
    await nextTick()
    expect(tooltip.style.display).toBe('none')
    expect(document.activeElement).toBe(trigger.element)

    await trigger.trigger('click')
    await nextTick()
    expect(tooltip.style.display).not.toBe('none')

    closeButton.focus()
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    await nextTick()
    expect(tooltip.style.display).toBe('none')
    expect(document.activeElement).toBe(trigger.element)

    await trigger.trigger('click')
    document.body.dispatchEvent(new MouseEvent('click', { bubbles: true }))
    await nextTick()
    expect(tooltip.style.display).toBe('none')

    wrapper.unmount()
  })

  it('updates icon-only labels when the active language changes', async () => {
    const wrapper = mount(HelpTooltip, { global: { plugins: [i18n] }, attachTo: document.body, props: { trigger: 'click' } })
    expect(wrapper.get('.group').attributes('aria-label')).toBe('更多')
    expect(getTooltipElement().querySelector('button')?.getAttribute('aria-label')).toBe('关闭')
    await loadLocaleMessages('en')
    i18n.global.locale.value = 'en'
    await nextTick()
    expect(wrapper.get('.group').attributes('aria-label')).toBe('More')
    expect(getTooltipElement().querySelector('button')?.getAttribute('aria-label')).toBe('Close')
    wrapper.unmount()
    i18n.global.locale.value = 'zh'
  })
})
