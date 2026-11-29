import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

import { describe, expect, it } from 'vitest'

const componentPath = resolve(dirname(fileURLToPath(import.meta.url)), '../VersionBadge.vue')
const componentSource = readFileSync(componentPath, 'utf8')

describe('VersionBadge compact trigger', () => {
  it('uses the shared compact trigger and exposes its expanded state', () => {
    expect(componentSource).toContain('class="btn btn-ghost btn-inline"')
    expect(componentSource).toContain('data-version-chip')
    expect(componentSource).toContain(':aria-expanded="dropdownOpen"')
  })
})
