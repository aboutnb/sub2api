import { mount, flushPromises } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import DataTable from '../DataTable.vue'
import Select from '../Select.vue'

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string) => key
  })
}))

const stubDesktopMatchMedia = () => {
  Object.defineProperty(window, 'matchMedia', {
    writable: true,
    value: vi.fn().mockImplementation((query: string) => ({
      matches: true,
      media: query,
      onchange: null,
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
      addListener: vi.fn(),
      removeListener: vi.fn(),
      dispatchEvent: vi.fn()
    }))
  })
}

const stubMobileMatchMedia = () => {
  Object.defineProperty(window, 'matchMedia', {
    writable: true,
    value: vi.fn().mockImplementation((query: string) => ({
      matches: false,
      media: query,
      onchange: null,
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
      addListener: vi.fn(),
      removeListener: vi.fn(),
      dispatchEvent: vi.fn()
    }))
  })
}

describe('DataTable', () => {
  it('keeps scroll-mode empty feedback outside a wide table and preserves sorting on reload', async () => {
    const wrapper = mount(DataTable, {
      props: {
        columns: [{ key: 'name', label: 'Name', sortable: true }],
        data: [{ id: 1, name: 'Alpha' }],
        responsiveMode: 'scroll',
        defaultSortKey: 'name',
        defaultSortOrder: 'asc',
      },
      slots: { empty: '<p data-test="empty-feedback">No matching records</p>' },
    })
    await wrapper.get('th button').trigger('click')
    await wrapper.setProps({ data: [] })
    expect(wrapper.find('table').exists()).toBe(false)
    expect(wrapper.get('[role="region"] [data-test="empty-feedback"]').exists()).toBe(true)
    await wrapper.setProps({ loading: true })
    expect(wrapper.find('table').exists()).toBe(true)
    expect(wrapper.find('[data-test="empty-feedback"]').exists()).toBe(false)
    await wrapper.setProps({ loading: false, data: [{ id: 2, name: 'Beta' }] })
    expect(wrapper.get('th').attributes('aria-sort')).toBe('descending')
    expect(wrapper.get('tbody').text()).toContain('Beta')
    wrapper.unmount()
  })

  beforeEach(() => {
    stubDesktopMatchMedia()
    localStorage.clear()
  })

  it('renders paired sort arrows and highlights the active direction', async () => {
    const wrapper = mount(DataTable, {
      props: {
        columns: [
          { key: 'name', label: 'Name', sortable: true },
          { key: 'created_at', label: 'Created', sortable: true }
        ],
        data: [
          { id: 1, name: 'Beta', created_at: '2026-01-02T00:00:00Z' },
          { id: 2, name: 'Alpha', created_at: '2026-01-01T00:00:00Z' }
        ],
        defaultSortKey: 'name',
        defaultSortOrder: 'asc'
      },
      slots: {
        'header-name': '<span data-test="custom-name-header">Name</span>'
      }
    })

    await wrapper.vm.$nextTick()

    const nameHeader = wrapper.findAll('th')[0]
    expect(nameHeader.find('[data-test="custom-name-header"]').exists()).toBe(true)
    expect(nameHeader.attributes('aria-sort')).toBe('ascending')
    expect(nameHeader.findAll('svg')).toHaveLength(2)
    expect(nameHeader.findAll('svg')[0].classes()).toContain('text-primary-600')
    expect(nameHeader.findAll('svg')[1].classes()).toContain('text-ink-muted')

    const sortButton = nameHeader.get('button')
    expect(sortButton.attributes('type')).toBe('button')
    await sortButton.trigger('click')
    await wrapper.vm.$nextTick()

    expect(nameHeader.attributes('aria-sort')).toBe('descending')
    expect(nameHeader.findAll('svg')[0].classes()).toContain('text-ink-muted')
    expect(nameHeader.findAll('svg')[1].classes()).toContain('text-primary-600')
  })

  it('uses the shared 1024px table/card breakpoint', () => {
    const matchMedia = vi.mocked(window.matchMedia)
    const wrapper = mount(DataTable, {
      props: { columns: [{ key: 'name', label: 'Name' }], data: [] }
    })

    expect(matchMedia).toHaveBeenCalledWith('(min-width: 1024px)')
    wrapper.unmount()
  })

  it('uses restrained semantic surfaces and typography for desktop rows', async () => {
    const wrapper = mount(DataTable, {
      props: {
        columns: [{ key: 'name', label: 'Name' }],
        data: [{ id: 1, name: 'Alpha' }]
      }
    })

    await wrapper.vm.$nextTick()

    const header = wrapper.get('thead th')
    const body = wrapper.get('tbody')
    const cell = wrapper.get('tbody tr[data-index] td')

    expect(header.classes()).toContain('font-medium')
    expect(header.classes()).not.toContain('uppercase')
    expect(body.classes()).toContain('bg-surface')
    expect(cell.classes()).toContain('py-3')
    expect(cell.classes()).toContain('text-ink-strong')
  })

  it('keeps mobile row labels quiet and empty states free of a heavy card frame', async () => {
    stubMobileMatchMedia()

    const populated = mount(DataTable, {
      props: {
        columns: [{ key: 'name', label: 'Name' }],
        data: [{ id: 1, name: 'Alpha' }]
      }
    })
    await populated.vm.$nextTick()

    const fieldLabel = populated.get('[data-field="name"] > span')
    expect(fieldLabel.classes()).toContain('font-medium')
    expect(fieldLabel.classes()).not.toContain('uppercase')
    expect(fieldLabel.classes()).not.toContain('tracking-wider')

    const empty = mount(DataTable, {
      props: { columns: [{ key: 'name', label: 'Name' }], data: [] }
    })
    await empty.vm.$nextTick()

    const emptyState = empty.get('[role="region"] > div')
    expect(emptyState.classes()).toContain('py-8')
    expect(emptyState.classes()).not.toContain('rounded-xl')
    expect(emptyState.classes()).not.toContain('bg-surface')

    populated.unmount()
    empty.unmount()
  })

  it('keeps sortable headers keyboard reachable through a native button', async () => {
    const wrapper = mount(DataTable, {
      props: {
        columns: [{ key: 'name', label: 'Name', sortable: true }],
        data: [
          { id: 1, name: 'Beta' },
          { id: 2, name: 'Alpha' }
        ],
        defaultSortKey: 'name',
        defaultSortOrder: 'asc'
      }
    })

    const header = wrapper.get('th[aria-sort]')
    const button = header.get('button')

    await wrapper.vm.$nextTick()

    expect(header.attributes('aria-sort')).toBe('ascending')
    expect(button.element.tagName).toBe('BUTTON')

    await button.trigger('click')
    await wrapper.vm.$nextTick()

    expect(header.attributes('aria-sort')).toBe('descending')
  })

  it('renders every row with no virtual padding spacer for small datasets (virtualization off)', async () => {
    const data = Array.from({ length: 8 }, (_, i) => ({ id: i + 1, name: `Row ${i + 1}` }))
    const wrapper = mount(DataTable, {
      props: {
        columns: [{ key: 'name', label: 'Name' }],
        data
      }
    })

    await wrapper.vm.$nextTick()

    // Virtualization is OFF for a small list…
    expect((wrapper.vm as any).shouldVirtualize).toBe(false)
    // …every row is in the DOM…
    expect(wrapper.findAll('tbody tr[data-index]')).toHaveLength(data.length)
    // …and there are no aria-hidden virtual padding spacer rows.
    expect(wrapper.findAll('tbody tr[aria-hidden="true"]')).toHaveLength(0)
  })

  it('switches to windowed rendering once row count exceeds virtualizeThreshold', async () => {
    const data = Array.from({ length: 12 }, (_, i) => ({ id: i + 1, name: `Row ${i + 1}` }))
    const wrapper = mount(DataTable, {
      props: {
        columns: [{ key: 'name', label: 'Name' }],
        data,
        virtualizeThreshold: 3
      }
    })

    await wrapper.vm.$nextTick()

    // Virtualization is ON: the mode-switch decision flipped…
    expect((wrapper.vm as any).shouldVirtualize).toBe(true)
    // …and the virtualizer drives off the full row count.
    const exposed = (wrapper.vm as any).virtualizer
    const instance = exposed?.value ?? exposed
    expect(instance.options.count).toBe(data.length)
  })

  it('keys the virtualizer size cache by row identity, not index (avoids stale heights on sort/filter)', async () => {
    const data = Array.from({ length: 12 }, (_, i) => ({ id: 100 + i, name: `Row ${i + 1}` }))
    const wrapper = mount(DataTable, {
      props: {
        columns: [{ key: 'name', label: 'Name' }],
        data,
        rowKey: 'id',
        virtualizeThreshold: 3
      }
    })

    await wrapper.vm.$nextTick()

    const exposed = (wrapper.vm as any).virtualizer
    const instance = exposed?.value ?? exposed
    // getItemKey must resolve to the row's stable key (id), not the positional index.
    expect(instance.options.getItemKey(0)).toBe(100)
    expect(instance.options.getItemKey(5)).toBe(105)
  })

  it('clears stale row and element caches when pagination replaces the row ID set', async () => {
    const firstPage = Array.from({ length: 100 }, (_, i) => ({ id: i + 1, name: `First ${i + 1}` }))
    const secondPage = Array.from({ length: 100 }, (_, i) => ({ id: i + 101, name: `Second ${i + 1}` }))
    const wrapper = mount(DataTable, {
      props: {
        columns: [{ key: 'name', label: 'Name' }],
        data: firstPage,
        rowKey: 'id',
        virtualizeThreshold: 1
      }
    })

    await wrapper.vm.$nextTick()

    const exposed = (wrapper.vm as any).virtualizer
    const instance = exposed?.value ?? exposed
    const firstPageIDs = firstPage.map(row => row.id)
    ;(instance as any).itemSizeCache = new Map(firstPageIDs.map(id => [id, 156]))
    instance.elementsCache.clear()
    for (const id of firstPageIDs) {
      instance.elementsCache.set(id, document.createElement('tr'))
    }
    const measureElementSpy = vi.spyOn(instance, 'measureElement')

    await wrapper.setProps({ data: secondPage })
    await wrapper.vm.$nextTick()

    const sizeCache = (instance as any).itemSizeCache as Map<number, number>
    expect(sizeCache.size).toBeLessThanOrEqual(secondPage.length)
    expect(instance.elementsCache.size).toBeLessThanOrEqual(secondPage.length)
    expect(firstPageIDs.some(id => sizeCache.has(id))).toBe(false)
    expect(firstPageIDs.some(id => instance.elementsCache.has(id))).toBe(false)
    expect(measureElementSpy.mock.calls.some(([node]) => node === null)).toBe(true)
  })

  it('clears stale caches when equal-length pages replace rows without stable keys', async () => {
    const firstPage = Array.from({ length: 12 }, (_, i) => ({ name: `First ${i + 1}` }))
    const secondPage = Array.from({ length: 12 }, (_, i) => ({ name: `Second ${i + 1}` }))
    const wrapper = mount(DataTable, {
      props: {
        columns: [{ key: 'name', label: 'Name' }],
        data: firstPage,
        virtualizeThreshold: 1
      }
    })

    await wrapper.vm.$nextTick()

    const exposed = (wrapper.vm as any).virtualizer
    const instance = exposed?.value ?? exposed
    const measureElementSpy = vi.spyOn(instance, 'measureElement')

    await wrapper.setProps({ data: secondPage })
    await wrapper.vm.$nextTick()

    expect(measureElementSpy.mock.calls.some(([node]) => node === null)).toBe(true)
  })

  it('conservatively clears caches when duplicate row-key multiplicity changes', async () => {
    const firstPage = [
      { id: 1, name: 'First A' },
      { id: 1, name: 'First B' },
      { id: 2, name: 'First C' }
    ]
    const secondPage = [
      { id: 1, name: 'Second A' },
      { id: 2, name: 'Second B' },
      { id: 2, name: 'Second C' }
    ]
    const wrapper = mount(DataTable, {
      props: {
        columns: [{ key: 'name', label: 'Name' }],
        data: firstPage,
        rowKey: 'id',
        virtualizeThreshold: 1
      }
    })

    await wrapper.vm.$nextTick()

    const exposed = (wrapper.vm as any).virtualizer
    const instance = exposed?.value ?? exposed
    const measureElementSpy = vi.spyOn(instance, 'measureElement')

    await wrapper.setProps({ data: secondPage })
    await wrapper.vm.$nextTick()

    expect(measureElementSpy.mock.calls.some(([node]) => node === null)).toBe(true)
  })

  it('preserves cache when rows without stable keys only reorder the same objects', async () => {
    const data = Array.from({ length: 12 }, (_, i) => ({ name: `Row ${i + 1}` }))
    const wrapper = mount(DataTable, {
      props: {
        columns: [{ key: 'name', label: 'Name' }],
        data,
        virtualizeThreshold: 1
      }
    })

    await wrapper.vm.$nextTick()

    const exposed = (wrapper.vm as any).virtualizer
    const instance = exposed?.value ?? exposed
    const measureSpy = vi.spyOn(instance, 'measure')

    await wrapper.setProps({ data: [...data].reverse() })
    await wrapper.vm.$nextTick()

    expect(measureSpy).not.toHaveBeenCalled()
  })

  it('preserves stable row height cache when the same row IDs are only reordered', async () => {
    const data = Array.from({ length: 100 }, (_, i) => ({ id: i + 1, name: `Row ${i + 1}` }))
    const wrapper = mount(DataTable, {
      props: {
        columns: [{ key: 'name', label: 'Name' }],
        data,
        rowKey: 'id',
        virtualizeThreshold: 1
      }
    })

    await wrapper.vm.$nextTick()

    const exposed = (wrapper.vm as any).virtualizer
    const instance = exposed?.value ?? exposed
    ;(instance as any).itemSizeCache = new Map(data.map(row => [row.id, 156]))
    const measureSpy = vi.spyOn(instance, 'measure')

    await wrapper.setProps({ data: [...data].reverse() })
    await wrapper.vm.$nextTick()

    const sizeCache = (instance as any).itemSizeCache as Map<number, number>
    expect(measureSpy).not.toHaveBeenCalled()
    expect(sizeCache.size).toBe(100)
  })

  it('emits controlled current-page selection while preserving off-page keys', async () => {
    const wrapper = mount(DataTable, {
      props: {
        columns: [{ key: 'name', label: 'Name' }],
        data: [
          { id: 1, name: 'One' },
          { id: 2, name: 'Two' }
        ],
        rowKey: 'id',
        selectable: true,
        selectedKeys: [99]
      }
    })

    await wrapper.get('[data-test="select-all"]').setValue(true)

    const selectedAll = wrapper.emitted('update:selectedKeys')?.at(-1)?.[0]
    expect(selectedAll).toEqual([99, 1, 2])

    await wrapper.setProps({ selectedKeys: selectedAll as number[] })
    const rowCheckboxes = wrapper.findAll<HTMLInputElement>('[data-test="select-row"]')
    expect(rowCheckboxes.every((checkbox) => checkbox.element.checked)).toBe(true)

    await rowCheckboxes[0].setValue(false)

    expect(wrapper.emitted('update:selectedKeys')?.at(-1)?.[0]).toEqual([99, 2])
    expect(wrapper.emitted('selectionChange')?.at(-1)?.[0]).toEqual([99, 2])
  })

  it('keeps the single usage field shrinkable in a 320px mobile card', () => {
    stubMobileMatchMedia()
    const viewport = document.createElement('div')
    viewport.style.width = '320px'
    document.body.appendChild(viewport)
    const wrapper = mount(DataTable, {
      attachTo: viewport,
      props: {
        columns: [{ key: 'usage', label: 'Usage' }],
        data: [{ id: 1, usage: 'snapshot' }],
        rowKey: 'id'
      },
      slots: {
        'cell-usage': '<div data-test="usage-cell">snapshot</div>'
      }
    })

    expect(viewport.style.width).toBe('320px')
    expect(wrapper.findAll('[data-field="usage"]')).toHaveLength(1)
    expect(wrapper.find('[data-field="ollama_cloud_usage"]').exists()).toBe(false)
    const field = wrapper.get('[data-field="usage"]')
    expect(field.classes()).toContain('min-w-0')
    expect(field.get('div').classes()).toEqual(expect.arrayContaining(['min-w-0', 'max-w-full']))
    expect(wrapper.findAll('[data-test="usage-cell"]')).toHaveLength(1)

    wrapper.unmount()
    viewport.remove()
  })

  it('offers current-page select all in the mobile card layout', async () => {
    stubMobileMatchMedia()
    const wrapper = mount(DataTable, {
      props: {
        columns: [{ key: 'name', label: 'Name' }],
        data: [
          { id: 1, name: 'One' },
          { id: 2, name: 'Two' }
        ],
        rowKey: 'id',
        selectable: true,
        selectedKeys: [99]
      }
    })

    await wrapper.get('[data-test="select-all-mobile"]').setValue(true)

    expect(wrapper.emitted('update:selectedKeys')?.at(-1)?.[0]).toEqual([99, 1, 2])
  })

  it('lets dense tables opt into a locally scrollable table below 1024px', () => {
    stubMobileMatchMedia()
    const wrapper = mount(DataTable, {
      props: {
        columns: [{ key: 'message', label: 'Message' }],
        data: [{ id: 1, message: 'A very long log line' }],
        responsiveMode: 'scroll',
        ariaLabel: 'Audit log'
      }
    })

    const region = wrapper.get('.table-wrapper')
    expect(region.attributes('role')).toBe('region')
    expect(region.attributes('aria-label')).toBe('Audit log')
    expect(region.attributes('tabindex')).toBe('0')
    expect(wrapper.find('table').exists()).toBe(true)
    expect(wrapper.find('[data-field="message"]').exists()).toBe(false)
  })

  it('sorts mobile cards with the shared selector and direction button', async () => {
    stubMobileMatchMedia()
    const wrapper = mount(DataTable, {
      props: {
        columns: [{ key: 'name', label: 'Name', sortable: true }],
        data: [{ id: 1, name: 'Beta' }, { id: 2, name: 'Alpha' }],
        ariaLabel: 'Accounts'
      }
    })

    const sortButton = wrapper.get('[data-test="mobile-sort-direction"]')
    expect(sortButton.attributes('disabled')).toBeDefined()
    wrapper.findComponent(Select).vm.$emit('update:modelValue', 'name')
    await flushPromises()
    expect(sortButton.attributes('disabled')).toBeUndefined()
    expect(wrapper.findAll('[data-field="name"]').map(field => field.text())).toEqual(['NameAlpha', 'NameBeta'])
    await sortButton.trigger('click')
    expect(wrapper.findAll('[data-field="name"]').map(field => field.text())).toEqual(['NameBeta', 'NameAlpha'])
  })

  it('keeps mobile sorting controls mounted and focused across server refreshes', async () => {
    stubMobileMatchMedia()
    const wrapper = mount(DataTable, {
      attachTo: document.body,
      props: {
        columns: [{ key: 'name', label: 'Name', sortable: true }],
        data: [{ id: 1, name: 'Alpha' }],
        defaultSortKey: 'name',
        serverSideSort: true
      }
    })
    await flushPromises()
    const direction = wrapper.get<HTMLButtonElement>('[data-test="mobile-sort-direction"]').element
    const selector = wrapper.findComponent(Select).element
    direction.focus()
    await wrapper.setProps({ loading: true })
    expect(document.activeElement).toBe(direction)
    expect(wrapper.findComponent(Select).element).toBe(selector)
    expect(wrapper.find('[aria-busy="true"]').exists()).toBe(true)
    await wrapper.setProps({ loading: false, data: [{ id: 2, name: 'Beta' }] })
    expect(document.activeElement).toBe(direction)
    expect(wrapper.findComponent(Select).element).toBe(selector)
    wrapper.unmount()
  })

  it('keeps all mobile server-sort fields in one selector and emits both directions', async () => {
    stubMobileMatchMedia()
    const columns = Array.from({ length: 9 }, (_, index) => ({ key: `field${index}`, label: `Field ${index}`, sortable: true }))
    const wrapper = mount(DataTable, { props: { columns, data: [{ id: 1 }], serverSideSort: true, ariaLabel: 'Users' } })
    const controls = wrapper.get('[role="group"]')
    const selector = wrapper.findComponent(Select)
    expect(selector.props('options')).toHaveLength(9)
    expect(selector.props('ariaLabel')).toBe('common.tableSortBy')
    selector.vm.$emit('update:modelValue', 'field8')
    await flushPromises()
    expect(wrapper.emitted('sort')?.at(-1)).toEqual(['field8', 'asc'])
    await controls.get('[data-test="mobile-sort-direction"]').trigger('click')
    expect(wrapper.emitted('sort')?.at(-1)).toEqual(['field8', 'desc'])
    selector.vm.$emit('update:modelValue', 'field1')
    await flushPromises()
    expect(wrapper.emitted('sort')?.at(-1)).toEqual(['field1', 'asc'])
  })

  it('makes clickable mobile cards keyboard operable', async () => {
    stubMobileMatchMedia()
    const row = { id: 7, name: 'Keyboard row' }
    const wrapper = mount(DataTable, {
      props: {
        columns: [{ key: 'name', label: 'Name' }],
        data: [row],
        clickableRows: true,
        rowClickLabel: (item: any) => `Open ${item.name}`
      }
    })

    const card = wrapper.get('[role="button"]')
    expect(card.attributes('tabindex')).toBe('0')
    expect(card.attributes('aria-label')).toBe('Open Keyboard row')
    await card.trigger('keydown', { key: 'Enter' })
    expect(wrapper.emitted('rowClick')?.at(-1)?.[0]).toEqual(row)
  })

  it('does not activate a mobile row from nested checkbox or action keys', async () => {
    stubMobileMatchMedia()
    const wrapper = mount(DataTable, {
      props: {
        columns: [
          { key: 'name', label: 'Name' },
          { key: 'actions', label: 'Actions' }
        ],
        data: [{ id: 1, name: 'One' }],
        rowKey: 'id',
        selectable: true,
        clickableRows: true
      },
      slots: {
        'cell-actions': '<button type="button" data-test="nested-action">Edit</button>'
      }
    })

    await wrapper.get('[data-test="select-row"]').trigger('keydown', { key: ' ' })
    await wrapper.get('[data-test="nested-action"]').trigger('keydown', { key: 'Enter' })
    await wrapper.get('[data-test="nested-action"]').trigger('click')

    expect(wrapper.emitted('rowClick')).toBeUndefined()
  })

  it('does not activate a desktop row from a nested action key', async () => {
    const wrapper = mount(DataTable, {
      props: {
        columns: [
          { key: 'name', label: 'Name' },
          { key: 'actions', label: 'Actions' }
        ],
        data: [{ id: 1, name: 'One' }],
        clickableRows: true
      },
      slots: {
        'cell-actions': '<button type="button" data-test="nested-action">Edit</button>'
      }
    })

    await wrapper.get('[data-test="nested-action"]').trigger('keydown', { key: 'Enter' })
    await wrapper.get('[data-test="nested-action"]').trigger('click')

    expect(wrapper.emitted('rowClick')).toBeUndefined()
  })
})
