// @vitest-environment jsdom
import { act } from 'react'
import { createRoot } from 'react-dom/client'
import { afterEach, expect, it, vi } from 'vitest'
import Select from './Select'

const host = document.createElement('div')
document.body.append(host)
let root = createRoot(host)

afterEach(() => {
  act(() => root.unmount())
  root = createRoot(host)
  vi.unstubAllGlobals()
})

it('supports keyboard selection, Escape dismissal and disabled triggers', () => {
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true)
  const onChange = vi.fn()
  const options = [{ label: '全部', value: 'all' }, { label: '已完成', value: 'done' }]
  act(() => root.render(<Select value="all" options={options} onChange={onChange} />))
  const trigger = host.querySelector<HTMLButtonElement>('[data-select-trigger]')!
  act(() => trigger.click())
  expect(trigger.getAttribute('aria-expanded')).toBe('true')
  expect(host.querySelector('[data-option-value="all"]')?.getAttribute('aria-pressed')).toBe('true')
  const option = host.querySelector<HTMLElement>('[data-option-value="done"]')!
  expect(option.getAttribute('aria-pressed')).toBe('false')
  act(() => option.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true })))
  expect(onChange).toHaveBeenCalledExactlyOnceWith('done')
  expect(trigger.getAttribute('aria-expanded')).toBe('false')
  expect(document.activeElement).toBe(trigger)
  act(() => trigger.click())
  act(() => trigger.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true })))
  expect(host.querySelector('[data-option-value]')).toBeNull()
  act(() => root.render(<Select value="all" options={options} onChange={onChange} disabled />))
  act(() => trigger.click())
  expect(trigger.disabled).toBe(true)
  expect(host.querySelector('[data-option-value]')).toBeNull()
})

it('keeps option actions separate from value selection', () => {
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true)
  const onChange = vi.fn()
  const remove = vi.fn()
  act(() => root.render(<Select value="one" onChange={onChange} options={[
    { value: 'one', label: '配置一', actions: [{ label: '删除', variant: 'danger', onClick: remove }] },
  ]} />))
  act(() => host.querySelector<HTMLButtonElement>('[data-select-trigger]')!.click())
  act(() => host.querySelector<HTMLButtonElement>('button[aria-label="删除"]')!.click())
  expect(remove).toHaveBeenCalledOnce()
  expect(onChange).not.toHaveBeenCalled()
  expect(host.querySelector('[data-option-value]')).toBeNull()
})
