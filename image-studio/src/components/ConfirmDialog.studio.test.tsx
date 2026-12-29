// @vitest-environment jsdom
import { act } from 'react'
import { createRoot } from 'react-dom/client'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import ConfirmDialog from './ConfirmDialog'

const state = vi.hoisted(() => ({
  confirmDialog: {
    title: 'Delete test item', message: 'This action cannot be undone.',
    confirmText: 'Delete', cancelText: 'Cancel', awaitAction: true,
    action: vi.fn<() => Promise<void | boolean>>(),
  },
  setConfirmDialog: vi.fn(),
}))
vi.mock('../store', () => ({ useStore: (selector: (value: typeof state) => unknown) => selector(state) }))

const host = document.createElement('div')
document.body.append(host)
for (const id of ['app-dialogs', 'confirm-dialogs']) {
  const layer = document.createElement('div')
  layer.id = id
  document.body.append(layer)
}
let root = createRoot(host)
beforeEach(() => {
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true)
  vi.clearAllMocks()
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

it('names the confirmation and initially focuses cancel', () => {
  act(() => root.render(<ConfirmDialog />))
  const dialog = document.querySelector('[role="alertdialog"]')!
  expect(dialog.getAttribute('aria-label')).toBe('Delete test item')
  expect(dialog.getAttribute('aria-modal')).toBe('true')
  expect(document.activeElement?.textContent).toBe('Cancel')
  expect(state.confirmDialog.action).not.toHaveBeenCalled()
  act(() => (document.activeElement as HTMLButtonElement).click())
  expect(state.setConfirmDialog).toHaveBeenCalledWith(null)
})

it('keeps the pending action guarded against repeated confirmation and Escape', async () => {
  let finish!: () => void
  state.confirmDialog.action.mockImplementation(() => new Promise<void>(resolve => { finish = resolve }))
  act(() => root.render(<ConfirmDialog />))
  const confirm = Array.from(document.querySelectorAll('button')).find(button => button.textContent === 'Delete')!
  act(() => confirm.click())
  expect(confirm.disabled).toBe(true)
  act(() => { confirm.click(); window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' })) })
  expect(state.confirmDialog.action).toHaveBeenCalledTimes(1)
  expect(state.setConfirmDialog).not.toHaveBeenCalled()
  await act(async () => finish())
  expect(state.setConfirmDialog).toHaveBeenCalledWith(null)
})
