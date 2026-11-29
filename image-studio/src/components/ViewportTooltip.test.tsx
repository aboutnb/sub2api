// @vitest-environment jsdom
import { act } from 'react'
import { createRoot } from 'react-dom/client'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import ViewportTooltip from './ViewportTooltip'
import { dismissAllTooltips } from '../lib/tooltipDismiss'

const host = document.createElement('div')
document.body.append(host)
let root = createRoot(host)

beforeEach(() => {
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true)
  vi.spyOn(window, 'innerWidth', 'get').mockReturnValue(320)
  vi.spyOn(window, 'innerHeight', 'get').mockReturnValue(300)
  const rect = new DOMRect(280, 150, 30, 30)
  vi.spyOn(HTMLElement.prototype, 'getClientRects').mockReturnValue({
    0: rect, length: 1, item: (index: number) => index === 0 ? rect : null,
    [Symbol.iterator]: () => [rect][Symbol.iterator](),
  })
  vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(function (this: HTMLElement) {
    return this.getAttribute('role') === 'tooltip'
      ? { width: 280, height: 200 } as DOMRect
      : { left: 280, right: 310, top: 150, bottom: 180, width: 30, height: 30 } as DOMRect
  })
  Object.defineProperty(document, 'elementFromPoint', {
    configurable: true,
    value: () => host.querySelector('button'),
  })
})

afterEach(() => {
  act(() => root.unmount())
  root = createRoot(host)
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

function render(visible = true) {
  act(() => root.render(<button>Details<ViewportTooltip visible={visible}>Long detail text</ViewportTooltip></button>))
}

it('clamps the detail surface within narrow viewport edges', () => {
  render()
  const tooltip = document.querySelector<HTMLElement>('[role="tooltip"]')!
  expect(tooltip.style.visibility).toBe('visible')
  expect(tooltip.style.left).toBe('32px')
  expect(tooltip.style.top).toBe('92px')
  expect(tooltip.classList.contains('studio-tooltip-surface')).toBe(true)
})

it('dismisses with Escape and permits a later opening cycle', () => {
  render()
  act(() => document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' })))
  expect(document.querySelector('[role="tooltip"]')).toBeNull()
  render(false)
  render()
  expect(document.querySelector('[role="tooltip"]')).not.toBeNull()
  act(() => dismissAllTooltips())
  expect(document.querySelector('[role="tooltip"]')).toBeNull()
})
