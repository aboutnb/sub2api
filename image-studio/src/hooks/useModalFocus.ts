import { useEffect, type RefObject } from 'react'

const activeDialogs: symbol[] = []
const focusableSelector = 'button:not(:disabled), a[href], input:not(:disabled), select:not(:disabled), textarea:not(:disabled), [tabindex]:not([tabindex="-1"])'

export function useModalFocus(active: boolean, dialogRef: RefObject<HTMLElement | null>) {
  useEffect(() => {
    const dialog = dialogRef.current
    if (!active || !dialog) return
    const previous = document.activeElement instanceof HTMLElement ? document.activeElement : null
    const id = Symbol('dialog')
    activeDialogs.push(id)
    const isTop = () => activeDialogs[activeDialogs.length - 1] === id
    const controls = () => Array.from(dialog.querySelectorAll<HTMLElement>(focusableSelector))
      .filter(element => element.tabIndex >= 0 && element.getClientRects().length > 0)
    const focusFirst = () => (controls()[0] ?? dialog).focus()
    focusFirst()

    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key !== 'Tab' || !isTop()) return
      const elements = controls()
      const first = elements[0]
      const last = elements[elements.length - 1]
      const current = document.activeElement
      if (!first || !last) {
        event.preventDefault()
        dialog.focus()
      } else if (!dialog.contains(current) || (event.shiftKey ? current === first || current === dialog : current === last)) {
        event.preventDefault()
        ;(event.shiftKey ? last : first).focus()
      }
    }
    const onFocus = (event: FocusEvent) => {
      if (isTop() && event.target instanceof Node && !dialog.contains(event.target)) focusFirst()
    }
    document.addEventListener('keydown', onKeyDown)
    document.addEventListener('focusin', onFocus)
    return () => {
      const wasTop = isTop()
      const index = activeDialogs.indexOf(id)
      if (index !== -1) activeDialogs.splice(index, 1)
      document.removeEventListener('keydown', onKeyDown)
      document.removeEventListener('focusin', onFocus)
      if (wasTop && previous?.isConnected) previous.focus()
    }
  }, [active, dialogRef])
}
