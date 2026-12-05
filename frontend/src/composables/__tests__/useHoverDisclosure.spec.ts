import { mount } from '@vue/test-utils'
import { defineComponent, ref } from 'vue'
import { describe, expect, it, vi } from 'vitest'
import { useHoverDisclosure } from '../useHoverDisclosure'

describe('hover disclosure', () => {
  it('opens for mouse, bridges the menu gap, and ignores touch', async () => {
    vi.useFakeTimers()
    const wrapper = mount(defineComponent({
      setup() {
        const open = ref(false)
        return { open, hover: useHoverDisclosure(open) }
      },
      template: '<div @pointerenter="hover.enter" @pointerleave="hover.leave">{{ open }}</div>',
    }))
    await wrapper.trigger('pointerenter', { pointerType: 'touch' })
    expect(wrapper.text()).toBe('false')
    await wrapper.trigger('pointerenter', { pointerType: 'mouse' })
    expect(wrapper.text()).toBe('true')
    await wrapper.trigger('pointerleave', { pointerType: 'mouse' })
    await vi.advanceTimersByTimeAsync(100)
    expect(wrapper.text()).toBe('true')
    await wrapper.trigger('pointerenter', { pointerType: 'mouse' })
    await vi.advanceTimersByTimeAsync(200)
    expect(wrapper.text()).toBe('true')
    await wrapper.trigger('pointerleave', { pointerType: 'mouse' })
    await vi.advanceTimersByTimeAsync(200)
    expect(wrapper.text()).toBe('false')
    wrapper.unmount()
    vi.useRealTimers()
  })
})
