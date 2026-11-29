import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import HelpTooltip from '@/components/common/HelpTooltip.vue'
import { i18n, loadLocaleMessages } from '@/i18n'

enableAutoUnmount(afterEach)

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
      left: 360, right: 392, top: 5, bottom: 37, width: 32, height: 32,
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
  it.each([
    { scrollX: 120, scrollY: 0 },
    { scrollX: 0, scrollY: 240 },
    { scrollX: 120, scrollY: 240 },
  ])('uses viewport coordinates when opening with scroll ($scrollX, $scrollY)', async ({ scrollX, scrollY }) => {
    vi.stubGlobal('scrollX', scrollX)
    vi.stubGlobal('scrollY', scrollY)
    const wrapper = mount(HelpTooltip, {
      attachTo: document.body,
      props: { content: 'positioned details' },
      global: { plugins: [i18n] },
    })
    const trigger = wrapper.get('.group')
    vi.spyOn(trigger.element, 'getBoundingClientRect').mockReturnValue(new DOMRect(80, 160, 24, 24))

    await trigger.trigger('mouseenter')
    await nextTick()

    const tooltip = getTooltipElement()
    expect(tooltip.style.display).not.toBe('none')
    expect(tooltip.classList.contains('fixed')).toBe(true)
    expect(tooltip.style.left).toBe('92px')
    expect(tooltip.style.top).toBe('152px')
  })

  it('keeps the tooltip inside a narrow mobile viewport', async () => {
    vi.stubGlobal('innerWidth', 375)
    const wrapper = mount(HelpTooltip, {
      attachTo: document.body,
      props: { content: 'edge details' },
      global: { plugins: [i18n] },
    })
    const trigger = wrapper.get('.group')
    const tooltip = getTooltipElement()
    // 图标贴在视口左侧、靠近顶部：居中会向左溢出，上方也放不下
    vi.spyOn(trigger.element, 'getBoundingClientRect').mockReturnValue(new DOMRect(20, 40, 16, 16))
    vi.spyOn(tooltip, 'getBoundingClientRect').mockReturnValue(new DOMRect(0, 0, 256, 80))

    await trigger.trigger('mouseenter')
    await nextTick()

    expect(tooltip.style.left).toBe('8px')
    expect(tooltip.style.top).toBe('64px')
  })

  it.each(['window scroll', 'nested scroll', 'resize'] as const)(
    'recalculates viewport coordinates for an open tooltip on %s',
    async (change) => {
      const container = document.createElement('div')
      document.body.appendChild(container)
      const wrapper = mount(HelpTooltip, {
        attachTo: container,
        props: { content: 'moving details', trigger: 'click' },
        global: { plugins: [i18n] },
      })
      const trigger = wrapper.get('.group')
      const getBoundingClientRect = vi.spyOn(trigger.element, 'getBoundingClientRect')
        .mockReturnValue(new DOMRect(80, 160, 24, 24))

      await trigger.trigger('click')
      await nextTick()

      const tooltip = getTooltipElement()
      expect(tooltip.style.left).toBe('92px')
      expect(tooltip.style.top).toBe('152px')

      vi.stubGlobal('scrollX', 120)
      vi.stubGlobal('scrollY', 240)
      getBoundingClientRect.mockReturnValue(new DOMRect(40, 100, 32, 24))

      if (change === 'nested scroll') {
        container.dispatchEvent(new Event('scroll', { bubbles: false }))
      } else {
        window.dispatchEvent(new Event(change === 'resize' ? 'resize' : 'scroll'))
      }
      await nextTick()

      expect(tooltip.style.display).not.toBe('none')
      expect(getBoundingClientRect).toHaveBeenCalledTimes(2)
      expect(tooltip.style.left).toBe('56px')
      expect(tooltip.style.top).toBe('92px')
    },
  )
})
