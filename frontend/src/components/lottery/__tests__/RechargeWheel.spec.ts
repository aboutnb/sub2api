import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import RechargeWheel from '../RechargeWheel.vue'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

describe('RechargeWheel sector colors', () => {
  it('renders square, aspect-preserving shared gift icons', () => {
    const wrapper = mount(RechargeWheel, { props: { prizes: [{ id: 1, name: 'Prize' }] } })
    const icon = wrapper.get('svg.gift')
    expect(icon.attributes('viewBox')).toBe('0 0 24 24')
    expect(icon.attributes('width')).toBe('24')
    expect(icon.attributes('height')).toBe('24')
    expect(icon.attributes('preserveAspectRatio')).toBe('xMidYMid meet')
    wrapper.unmount()
  })
  it.each(Array.from({ length: 23 }, (_, i) => i + 2))('separates every adjacent sector, including the seam, for %i prizes', count => {
    const wrapper = mount(RechargeWheel, {
      props: { prizes: Array.from({ length: count }, (_, id) => ({ id, name: `Prize ${id}` })) },
    })
    const colors = wrapper.findAll('path.sector').map(sector => sector.classes().find(name => /^sector-\d$/.test(name)))
    expect(colors).toHaveLength(count)
    colors.forEach((color, i) => {
      expect(color).toBeDefined()
      expect(color).not.toBe(colors[(i + 1) % count])
    })
    wrapper.unmount()
  })
})
