import { afterEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, mount } from '@vue/test-utils'
import Pagination from '../Pagination.vue'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
enableAutoUnmount(afterEach)

function mountPagination() {
  return mount(Pagination, {
    props: { total: 200, page: 1, pageSize: 20, showJump: true, showPageSizeSelector: false },
    global: { stubs: { Icon: true } }
  })
}

describe('pagination jump input', () => {
  it('keeps empty results on a single page with both directions disabled', async () => {
    const wrapper = mountPagination()
    await wrapper.setProps({ total: 0 })
    const mobileButtons = wrapper.findAll('button').slice(0, 2)
    mobileButtons.forEach(button => expect(button.attributes('disabled')).toBeDefined())
    expect(wrapper.findAll('nav button[aria-current="page"]')).toHaveLength(1)
    await wrapper.get('input').setValue('3')
    await wrapper.get('input').trigger('keyup', { key: 'Enter' })
    expect(wrapper.emitted('update:page')).toBeUndefined()
  })

  it('labels the jump input and prevents pagination buttons from submitting forms', () => {
    const wrapper = mountPagination()
    expect(wrapper.get('input').attributes('aria-label')).toBe('pagination.jumpTo')
    wrapper.findAll('button').forEach(button => expect(button.attributes('type')).toBe('button'))
  })

  it.each(['click', 'enter'])('jumps to the entered numeric page using %s', async (action) => {
    const wrapper = mountPagination()
    const input = wrapper.get('input[type="number"]')
    await input.setValue('3')
    if (action === 'click') await wrapper.findAll('button').find(button => button.text() === 'pagination.jumpAction')!.trigger('click')
    else await input.trigger('keyup', { key: 'Enter' })
    expect(wrapper.emitted('update:page')).toEqual([[3]])
    expect((input.element as HTMLInputElement).value).toBe('')
  })

  it('clamps an entered page to the last page', async () => {
    const wrapper = mountPagination()
    await wrapper.get('input').setValue('99')
    await wrapper.findAll('button').find(button => button.text() === 'pagination.jumpAction')!.trigger('click')
    expect(wrapper.emitted('update:page')).toEqual([[10]])
  })

  it('ignores an empty jump input', async () => {
    const wrapper = mountPagination()
    await wrapper.findAll('button').find(button => button.text() === 'pagination.jumpAction')!.trigger('click')
    expect(wrapper.emitted('update:page')).toBeUndefined()
  })

  it('uses borderless page controls with a quiet active state', () => {
    const wrapper = mountPagination()
    const nav = wrapper.get('nav')
    const activePage = wrapper.get('button[aria-current="page"]')

    expect(nav.classes()).not.toContain('rounded-xl')
    expect(nav.classes()).not.toContain('bg-surface-muted')
    expect(activePage.classes()).toEqual(['btn', 'btn-ghost'])
    expect(activePage.attributes('aria-current')).toBe('page')
    nav.findAll('button').forEach(button => expect(button.classes()).toContain('btn'))
    expect(nav.findAll('.btn-icon')).toHaveLength(2)
    expect(activePage.classes()).not.toContain('border')
  })

  it('uses shared mobile actions within the touch-target container', () => {
    const wrapper = mountPagination()
    const mobileButtons = wrapper.findAll('button').slice(0, 2)

    expect(mobileButtons).toHaveLength(2)
    mobileButtons.forEach((button) => {
      expect(button.classes()).toEqual(expect.arrayContaining(['btn', 'btn-ghost']))
      expect(button.element.parentElement?.classList.contains('pagination-mobile')).toBe(true)
    })
  })
})
