import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

import { describe, expect, it } from 'vitest'

const componentPath = resolve(dirname(fileURLToPath(import.meta.url)), '../AppSidebar.vue')
const componentSource = readFileSync(componentPath, 'utf8')
const stylePath = resolve(dirname(fileURLToPath(import.meta.url)), '../../../style.css')
const styleSource = readFileSync(stylePath, 'utf8')
const workspaceStylePath = resolve(dirname(fileURLToPath(import.meta.url)), '../../../styles/workspaces.css')
const workspaceStyleSource = readFileSync(workspaceStylePath, 'utf8')
const roseShellStylePath = resolve(dirname(fileURLToPath(import.meta.url)), '../../../styles/rose-shell.css')
const roseShellStyleSource = readFileSync(roseShellStylePath, 'utf8')

describe('AppSidebar custom SVG styles', () => {
  it('gates the user transfer entry without hiding admin configuration', () => {
    const entry = componentSource.split('\n').find(line => line.includes("path: '/qq-community/transfer'"))
    expect(entry).toContain('makeSidebarFlag(FeatureFlags.qqTransfer)')
    const admin = componentSource.split('\n').find(line => line.includes("path: '/admin/qq-community'"))
    expect(admin).not.toContain('FeatureFlags.qqTransfer')
  })
  it('does not override uploaded SVG fill or stroke colors', () => {
    expect(componentSource).toContain('.sidebar-svg-icon {')
    expect(componentSource).toContain('color: currentColor;')
    expect(componentSource).toContain('display: block;')
    expect(componentSource).not.toContain('stroke: currentColor;')
    expect(componentSource).not.toContain('fill: none;')
  })
})

describe('AppSidebar scroll position persistence', () => {
  it('binds a template ref to the sidebar nav element', () => {
    expect(componentSource).toContain('ref="sidebarNavRef"')
    expect(componentSource).toContain('sidebar-nav')
  })

  it('declares sidebarNavRef in script setup', () => {
    expect(componentSource).toContain("const sidebarNavRef = ref<HTMLElement | null>(null)")
  })

  it('saves scroll position on beforeUnmount', () => {
    expect(componentSource).toContain('onBeforeUnmount')
    expect(componentSource).toContain('appStore.sidebarScrollTop')
    expect(componentSource).toContain('sidebarNavRef.value.scrollTop')
  })

  it('restores scroll position on mount', () => {
    expect(componentSource).toContain('onMounted')
    expect(componentSource).toContain('appStore.sidebarScrollTop')
    expect(componentSource).toContain('nextTick')
  })
})

describe('AppSidebar collapsible groups', () => {
  it('lets the user collapse a group even while a child route is active', () => {
    // The expand state must come from the user's override first, falling back
    // to the active-route heuristic only when the user has not clicked yet.
    expect(componentSource).toContain('const groupExpandOverrides = ref<Map<string, boolean>>(new Map())')
    expect(componentSource).not.toContain('expandedGroups.value.has(item.path) || isGroupActive(item)')
  })
})

describe('AppSidebar header styles', () => {
  it('does not clip the version badge dropdown', () => {
    const sidebarHeaderBlockMatch = styleSource.match(/\.sidebar-header\s*\{[\s\S]*?\n {2}\}/)
    const sidebarBrandBlockMatch = componentSource.match(/\.sidebar-brand\s*\{[\s\S]*?\n\}/)

    expect(sidebarHeaderBlockMatch).not.toBeNull()
    expect(sidebarBrandBlockMatch).not.toBeNull()
    expect(sidebarHeaderBlockMatch?.[0]).not.toContain('@apply overflow-hidden;')
    expect(sidebarBrandBlockMatch?.[0]).not.toContain('overflow: hidden;')
  })

  it('keeps the 44px version control beside the brand instead of above the viewport', () => {
    const sidebarBrandBlockMatch = componentSource.match(/\.sidebar-brand\s*\{[\s\S]*?\n\}/)

    expect(componentSource).toContain('class="sidebar-version"')
    expect(sidebarBrandBlockMatch?.[0]).toContain('display: flex;')
    expect(sidebarBrandBlockMatch?.[0]).toContain('align-items: center;')
    expect(componentSource).toContain('.sidebar-version {')
    expect(roseShellStyleSource).toContain('.rose-shell .sidebar-header { display:flex; }')
    expect(roseShellStyleSource).toContain('.rose-shell .sidebar-version { display:inline-flex; }')
  })

  it('keeps the brand mark at 44px in both expanded and 72px collapsed shells', () => {
    expect(componentSource).toContain('sidebar-logo flex h-11 w-11')
    expect(componentSource).toContain('flex: 0 0 2.75rem;')
    expect(componentSource).toContain('min-width: 2.75rem;')
    expect(componentSource).toContain('padding-left: 0.875rem;')
    expect(componentSource).toContain('padding-right: 0.875rem;')
  })
})

describe('AppSidebar edge collapse control', () => {
  it('anchors a visible, labeled handle to the sidebar edge', () => {
    expect(componentSource).toContain('class="sidebar-edge-toggle-label"')
    expect(componentSource).toContain("{{ t('nav.collapse') }}")
    expect(workspaceStyleSource).toContain('left: 234px;')
    expect(workspaceStyleSource).toContain('top: calc(var(--rose-header-height, 65px) + 10px)')
    expect(workspaceStyleSource).toContain('width: 44px; height: 44px;')
    expect(workspaceStyleSource).toContain('padding-bottom: max(16px, env(safe-area-inset-bottom))')
    expect(workspaceStyleSource).toContain('.sidebar-edge-toggle-collapsed { left: 50px; }')
    expect(roseShellStyleSource).toContain('--rose-tab:#f9e8ee;')
    expect(roseShellStyleSource).toContain('--rose-tab:#3b2933;')
  })
})

describe('AppSidebar user subscriptions feature flag', () => {
  it('binds My Subscriptions to the public feature switch', () => {
    expect(componentSource).toContain(
      "{ path: '/subscriptions', label: t('nav.mySubscriptions'), icon: CreditCardIcon, hideInSimpleMode: true, featureFlag: flagUserSubscriptions }",
    )
    expect(componentSource).toMatch(
      /const flagUserSubscriptions = \(\) =>\s+isFeatureFlagEnabled\(FeatureFlags\.userSubscriptions\) && isFeatureFlagEnabled\(FeatureFlags\.subscription\)/,
    )
  })
})

describe('AppSidebar personal entry locations', () => {
  it('leaves personal check-in and tickets in the header while preserving admin management', () => {
    expect(componentSource).not.toContain("path: '/checkin'")
    expect(componentSource).not.toContain("path: '/tickets'")
    expect(componentSource).toContain("path: '/admin/checkin'")
    expect(componentSource).toContain("path: '/admin/tickets'")
  })
})

describe('AppSidebar mobile accessibility', () => {
  it('keeps the off-canvas navigation out of the focus tree while closed', () => {
    expect(componentSource).toContain('id="app-sidebar"')
    expect(componentSource).toContain(':inert="!isDesktopViewport && !mobileOpen ? true : undefined"')
    expect(componentSource).toContain(':aria-hidden="!isDesktopViewport && !mobileOpen ? \'true\' : undefined"')
  })

  it('supports Escape, focus restoration, and a semantic backdrop control', () => {
    expect(componentSource).toContain("event.key === 'Escape'")
    expect(componentSource).toContain('closeMobile(true)')
    expect(componentSource).toContain('[aria-controls="app-sidebar"]')
    expect(componentSource).toContain('type="button"')
  })

  it('keeps keyboard focus inside the open mobile drawer', () => {
    expect(componentSource).toContain(':aria-modal="!isDesktopViewport && mobileOpen ? \'true\' : undefined"')
    expect(componentSource).toContain("if (event.key !== 'Tab') return")
    expect(componentSource).toContain('getMobileDialogFocusables()')
    expect(componentSource).toContain('lastFocusable.focus()')
    expect(componentSource).toContain('firstFocusable.focus()')
  })

  it('exposes collapsible navigation group state', () => {
    expect(componentSource).toContain(':aria-expanded="!sidebarCollapsed && isGroupExpanded(item)"')
    expect(componentSource).toContain(':aria-controls="groupPanelId(item.path)"')
    expect(componentSource).toContain(':id="groupPanelId(item.path)"')
  })
})

describe('AppSidebar security audit group', () => {
  const groupStart = componentSource.indexOf("path: '/admin/security-audit'")
  const groupEnd = componentSource.indexOf("{ path: '/admin/redeem'", groupStart)
  const groupSource = componentSource.slice(groupStart, groupEnd)

  it('groups login protection and audit logs under security audit', () => {
    expect(groupStart).toBeGreaterThan(-1)
    expect(groupEnd).toBeGreaterThan(groupStart)
    expect(groupSource).toContain("path: '/admin/auth-ip-bans'")
    expect(groupSource).toContain("path: '/admin/audit-logs'")
    expect(componentSource.match(/path: '\/admin\/auth-ip-bans'/g)).toHaveLength(1)
    expect(componentSource.match(/path: '\/admin\/audit-logs'/g)).toHaveLength(1)
  })

  it('keeps only login protection visible from the group in simple mode', () => {
    expect(groupSource).toContain(
      "{ path: '/admin/audit-logs', label: t('nav.auditLogs'), icon: ShieldIcon, hideInSimpleMode: true }",
    )
    expect(componentSource).toContain(
      'children: item.children.filter(child => !child.hideInSimpleMode)',
    )
  })
})

describe('AppSidebar subscription feature flag', () => {
  it('gates the My Subscriptions entry behind the subscription public-settings flag', () => {
    expect(componentSource).toContain('const flagSubscription = makeSidebarFlag(FeatureFlags.subscription)')
    expect(componentSource).toMatch(/path: '\/subscriptions'[^\n]*featureFlag: flagUserSubscriptions/)
  })

  it('also hides the admin Subscription Management entry on recharge-only sites', () => {
    expect(componentSource).toMatch(/path: '\/admin\/subscriptions'[^\n]*featureFlag: flagSubscription/)
  })

  it('derives the purchase entry label from the site billing mode', () => {
    expect(componentSource).toContain("import { resolveSiteBillingMode } from '@/utils/siteBillingMode'")
    expect(componentSource).toMatch(/case 'recharge_only':\s*return t\('nav\.recharge'\)/)
    expect(componentSource).toMatch(/case 'subscription_only':\s*return t\('nav\.subscribe'\)/)
    expect(componentSource).toMatch(/path: '\/purchase'[^\n]*label: purchaseNavLabel\.value/)
  })
})

describe('AppSidebar MCP entry', () => {
  it('uses the MCP logo and shows the entry only when the deployment enables MCP', () => {
    expect(componentSource).toContain("render: () => h(Icon, { name: 'mcp' })")
    expect(componentSource).toContain('const flagMCP = makeSidebarFlag(FeatureFlags.mcp)')
    expect(componentSource).toMatch(/path: '\/settings\/mcp'[^\n]*icon: MCPIcon, featureFlag: flagMCP/)
    expect(componentSource).toMatch(/if \(flagMCP\(\)\) filtered\.push\(\{ path: '\/settings\/mcp'[^\n]*icon: MCPIcon/)
    expect(componentSource).not.toMatch(/path: '\/settings\/mcp'[^\n]*PluginIcon/)
  })
})
