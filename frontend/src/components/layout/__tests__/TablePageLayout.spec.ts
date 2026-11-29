import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

import { describe, expect, it } from 'vitest'

const componentPath = resolve(dirname(fileURLToPath(import.meta.url)), '../TablePageLayout.vue')
const componentSource = readFileSync(componentPath, 'utf8')
const roseShellPath = resolve(dirname(fileURLToPath(import.meta.url)), '../../../styles/rose-shell.css')
const roseShellSource = readFileSync(roseShellPath, 'utf8')
const workspaceStylePath = resolve(dirname(fileURLToPath(import.meta.url)), '../../../styles/workspaces.css')
const workspaceStyleSource = readFileSync(workspaceStylePath, 'utf8')

describe('TablePageLayout responsive table scrolling', () => {
  it('sizes the desktop table viewport from the active shell dimensions', () => {
    const layoutBlock = componentSource.match(/\.table-page-layout\s*\{([^{}]*)\}/)?.[1]

    expect(layoutBlock).toContain('var(--rose-header-height, 64px)')
    expect(layoutBlock).toContain('var(--rose-main-vertical-space, 4rem)')
    expect(layoutBlock).not.toContain('100vh - 64px - 4rem')
    expect(roseShellSource).toContain('--rose-main-vertical-space:64px')
    expect(roseShellSource).toContain('--rose-main-vertical-space:48px')
    expect(roseShellSource).toContain('--rose-main-vertical-space:32px')
  })

  it('does not disable the table horizontal scroll container in mobile mode', () => {
    const tableWrapperBlocks = Array.from(
      componentSource.matchAll(/([^{}]*:deep\(\.table-wrapper\)[^{}]*)\{([^{}]*)\}/g)
    )

    expect(tableWrapperBlocks.length).toBeGreaterThan(0)

    const baseBlock = tableWrapperBlocks.find(([selector]) => !selector.includes('.mobile-mode'))
    const mobileBlocks = tableWrapperBlocks.filter(([selector]) => selector.includes('.mobile-mode'))

    expect(baseBlock?.[2]).toContain('overflow-x-auto')
    expect(mobileBlocks.every(([, , declarations]) => !declarations.includes('overflow-visible'))).toBe(
      true
    )
  })

  it('keeps listing filters and actions on a shared responsive toolbar', () => {
    expect(workspaceStyleSource).toContain('.app-main .filter-toolbar { display: flex; flex-direction: row; flex-wrap: wrap;')
    expect(workspaceStyleSource).toContain('.app-main .filter-toolbar > .filter-grid { flex: 1 1 36rem; width: auto; }')
    expect(workspaceStyleSource).toContain('@media (max-width: 767px) {\n  .app-main .filter-toolbar { flex-direction: column; align-items: stretch; }')
    expect(workspaceStyleSource).toContain('.app-main .filter-toolbar > .filter-actions { justify-content: flex-start; margin-left: 0; }')
  })

  it('keeps row action styling scoped to desktop and mobile action regions', () => {
    expect(workspaceStyleSource).toContain('.app-main :is(.table-actions-cell, .mobile-table-actions) > div { display: flex; flex-wrap: wrap;')
    expect(workspaceStyleSource).toContain('.app-main :is(.table-actions-cell, .mobile-table-actions) button.flex.flex-col.items-center { flex-direction: row;')
    expect(workspaceStyleSource).toContain('@media (pointer: coarse) { .app-main :is(.table-actions-cell, .mobile-table-actions) button.flex.flex-col.items-center { min-height: 44px; } }')
    expect(workspaceStyleSource).toContain('@media (pointer: coarse) { .channel-group-picker label, .channel-platform-options label { min-height: 44px; } }')
    expect(workspaceStyleSource).not.toContain('.app-main td button.flex.flex-col.items-center')
  })
})
