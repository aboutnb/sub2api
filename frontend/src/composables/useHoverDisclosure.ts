import { onBeforeUnmount, type Ref } from 'vue'

export function useHoverDisclosure(open: Ref<boolean>, allowed: () => boolean = () => true) {
  let timer: ReturnType<typeof setTimeout> | undefined
  function enter(event: PointerEvent) {
    clearTimeout(timer)
    if (event.pointerType === 'mouse' && allowed()) open.value = true
  }
  function leave(event: PointerEvent) {
    clearTimeout(timer)
    const root = event.currentTarget as HTMLElement
    timer = setTimeout(() => {
      if (!root.contains(document.activeElement)) open.value = false
    }, 180)
  }
  onBeforeUnmount(() => clearTimeout(timer))
  return { enter, leave }
}
