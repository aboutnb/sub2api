import { afterEach, describe, expect, it } from 'vitest'
import { parse } from 'postcss'
import { readFileSync } from 'node:fs'

const theme = readFileSync('src/styles/flat-theme.css', 'utf8')
const workspaces = readFileSync('src/styles/workspaces.css', 'utf8')

afterEach(() => { document.head.innerHTML = ''; document.body.innerHTML = '' })

describe('shared action button styles', () => {
  it.each(['btn-primary', 'btn-secondary', 'btn-ghost', 'btn-danger', 'btn-icon', 'btn-overlay', 'btn-sm', 'btn-lg', 'btn-inline'])(
    'keeps %s typography and geometry consistent inside and outside dialogs', variant => {
      const style = document.createElement('style')
      style.textContent = theme
      document.head.append(style)
      document.body.innerHTML = `<main><button class="btn ${variant}">Action</button></main><div role="dialog"><button class="btn ${variant}">Confirm</button></div>`
      for (const button of document.querySelectorAll('button')) {
        const css = getComputedStyle(button)
        expect(css.fontSize).toBe('14px')
        expect(css.lineHeight).toBe('20px')
        expect(css.fontWeight).toBe('500')
        expect(css.borderRadius).toBe('8px')
        expect(css.boxShadow).toBe('none')
        expect(css.transform).toBe('none')
      }
    }
  )

  it('keeps touch targets and keyboard focus in the shared contract', () => {
    const css = parse(theme)
    const media = css.nodes.find(node => node.type === 'atrule' && node.params === '(pointer: coarse)')
    expect(media?.toString()).toContain('--av-button-height: 44px')
    expect(theme).toContain('.tab.tab:focus-visible { outline: 2px solid var(--av-color-focus-ring)')
    expect(theme).toContain('.tab.tab > svg { width: var(--av-button-icon-size)')
  })

  it('keeps media overlay contrast and its focus override after the shared rule', () => {
    const rules: string[] = []
    parse(theme).walkRules(rule => { rules.push(rule.selector) })
    expect(rules.indexOf('.btn.btn-overlay:focus-visible')).toBeGreaterThan(rules.indexOf('.btn.btn:focus-visible, .tab.tab:focus-visible'))
    expect(theme).toContain('.btn.btn-overlay { background: rgb(0 0 0 / 70%); color: #fff; }')
    expect(theme).toContain('.btn.btn-overlay:focus-visible { outline-color: #fff; }')
  })

  it('keeps pagination controls aligned without changing active-page weight', () => {
    const style = document.createElement('style')
    style.textContent = theme
    document.head.append(style)
    document.body.innerHTML = '<div class="pagination-bar"><nav><button class="btn btn-ghost btn-icon"><svg></svg></button><button class="btn btn-ghost" aria-current="page">1</button></nav></div>'
    for (const button of document.querySelectorAll('button')) {
      const css = getComputedStyle(button)
      expect(css.fontSize).toBe('14px')
      expect(css.fontWeight).toBe('500')
      expect(css.borderRadius).toBe('8px')
    }
    expect(getComputedStyle(document.querySelector('svg')!).width).toBe('var(--av-button-icon-size)')
  })

  it('does not give toolbar buttons a separate size contract', () => {
    parse(workspaces).walkRules(rule => {
      if (rule.selector.includes('.filter-actions') || rule.selector.includes('.table-page-actions')) {
        expect(rule.selector).not.toMatch(/\.btn\b/)
      }
    })
  })

  it('keeps chart tabs at the shared size despite legacy utility classes', () => {
    const style = document.createElement('style')
    style.textContent = '.text-xs { font-size: 12px; } .px-2 { padding-inline: 8px; }' + theme
    document.head.append(style)
    document.body.innerHTML = '<button class="tab text-xs px-2" aria-pressed="true"><svg></svg>Metric</button>'
    const css = getComputedStyle(document.querySelector('button')!)
    expect(css.fontSize).toBe('14px')
    expect(css.fontWeight).toBe('500')
    expect(css.padding).toBe('7px 12px')
    expect(css.borderRadius).toBe('8px')
    expect(css.boxShadow).toBe('none')
  })

  it.each([".btn.btn-ghost[aria-pressed='true']", ".btn.btn-ghost[role='radio'][aria-checked='true']"])(
    'keeps %s visibly selected after hover styling', selector => {
    const css = parse(theme)
    const selected = css.nodes.find(node => node.type === 'rule' && node.selectors.includes(selector))
    const hover = css.nodes.find(node => node.type === 'rule' && node.selectors.includes('.btn.btn-ghost:hover:not(:disabled)'))
    expect(hover).toBeDefined()
    expect(css.nodes.indexOf(selected!)).toBeGreaterThan(css.nodes.indexOf(hover!))
    expect(selected?.toString()).toContain('background: var(--av-color-brand-primary-soft)')
    expect(selected?.toString()).toContain('color: var(--av-color-brand-primary)')
  })

  it.each(['workspace-option', 'admin-users-menu-option'])(
    'keeps %s aligned with action buttons without resetting selection colors', variant => {
      const style = document.createElement('style')
      style.textContent = theme + workspaces
      document.head.append(style)
      document.body.innerHTML = `<div class="workspace-options"><button class="${variant}" style="background-color: rgb(250, 232, 240); color: rgb(160, 75, 105)"><svg></svg>Action</button></div>`
      const option = document.querySelector('button')!
      const css = getComputedStyle(option)
      expect(css.fontSize).toBe('14px')
      expect(css.lineHeight).toBe('20px')
      expect(css.fontWeight).toBe('500')
      expect(css.borderRadius).toBe('8px')
      expect(css.padding).toBe('7px 12px')
      expect(css.backgroundColor).toBe('rgb(250, 232, 240)')
      expect(css.color).toBe('rgb(160, 75, 105)')
      expect(getComputedStyle(option.querySelector('svg')!).width).toBe('18px')
    }
  )
})
