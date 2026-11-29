// @vitest-environment jsdom
import { act, useRef, useState } from 'react'
import { createRoot } from 'react-dom/client'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { useModalFocus } from './useModalFocus'
import { useCloseOnEscape } from './useCloseOnEscape'

const host = document.createElement('div')
document.body.append(host)
let root = createRoot(host)

beforeEach(() => {
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true)
  const rect = new DOMRect(0, 0, 100, 40)
  vi.spyOn(HTMLElement.prototype, 'getClientRects').mockReturnValue({
    0: rect, length: 1, item: (index: number) => index === 0 ? rect : null,
    [Symbol.iterator]: () => [rect][Symbol.iterator](),
  })
})
afterEach(() => {
  act(() => root.unmount())
  root = createRoot(host)
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

function Harness() {
  const [open, setOpen] = useState(false)
  const [parentClosed, setParentClosed] = useState(false)
  const ref = useRef<HTMLDivElement>(null)
  useCloseOnEscape(!parentClosed, () => setParentClosed(true))
  useCloseOnEscape(open, () => setOpen(false))
  useModalFocus(open, ref)
  return <>
    <button id="opener" onClick={() => setOpen(true)}>Open details</button>
    <span>{parentClosed ? 'Parent closed' : 'Parent open'}</span>
    {open && <div ref={ref} role="dialog" tabIndex={-1}>
      <button id="first">Copy</button>
      <button id="last" onClick={() => setOpen(false)}>Close</button>
    </div>}
  </>
}

function openDialog() {
  act(() => root.render(<Harness />))
  const opener = host.querySelector<HTMLButtonElement>('#opener')!
  act(() => { opener.focus(); opener.click() })
  return opener
}

it('cycles focus within the detail dialog and restores its opener', () => {
  const opener = openDialog()
  const first = host.querySelector<HTMLButtonElement>('#first')!
  const last = host.querySelector<HTMLButtonElement>('#last')!
  expect(document.activeElement).toBe(first)
  act(() => first.dispatchEvent(new KeyboardEvent('keydown', { key: 'Tab', shiftKey: true, bubbles: true, cancelable: true })))
  expect(document.activeElement).toBe(last)
  act(() => last.dispatchEvent(new KeyboardEvent('keydown', { key: 'Tab', bubbles: true, cancelable: true })))
  expect(document.activeElement).toBe(first)
  act(() => opener.focus())
  expect(document.activeElement).toBe(first)
  act(() => last.click())
  expect(document.activeElement).toBe(opener)
})

it('closes only the nested dialog on the first Escape', () => {
  const opener = openDialog()
  act(() => window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' })))
  expect(host.querySelector('[role="dialog"]')).toBeNull()
  expect(host.textContent).toContain('Parent open')
  expect(document.activeElement).toBe(opener)
  act(() => window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' })))
  expect(host.textContent).toContain('Parent closed')
})
