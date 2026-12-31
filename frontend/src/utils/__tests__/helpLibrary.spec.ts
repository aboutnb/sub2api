import { describe, expect, it } from 'vitest'
import { orderedGuides, publishedLibrary, type HelpAccess } from '../helpLibrary'
import type { HelpDocument } from '@/api/helpDocs'
import { clientPrepare } from '../helpGuide'
import { extendedClientFiles } from '../extendedClients'

const access: HelpAccess = { simple: false, backend: false, batch: false, settings: {} }
const article = (slug: string): HelpDocument => ({
  slug, title: slug, category: 'guide', summary: '', content_markdown: slug,
  selector_schema: {}, status: 'published', id: 1, version: 1, updated_at: ''
})

describe('published help library', () => {
  it('requires the base publication, keeps its address and selectors, and falls back when untranslated', () => {
    const base = { ...article('guides/keys'), selector_schema: { clients: ['claude'] } }
    const en = { ...article('en/guides/keys'), version: 6 }
    expect(publishedLibrary([en], 'en', access)).toEqual([])
    expect(publishedLibrary([base], 'en', access)).toEqual([base])
    expect(publishedLibrary([base, en], 'zh', access)).toEqual([base])
    expect(publishedLibrary([base, en], 'en', access)).toEqual([{ ...en, slug: base.slug, selector_schema: base.selector_schema }])
  })

  it('gates guides before localization and keeps key management first', () => {
    const topics = ['transfer', 'qq', 'studio', 'lottery', 'batch', 'keys']
    const rows = topics.flatMap(k => [article('guides/' + k), article('en/guides/' + k)])
    const list = (options: Partial<HelpAccess>) => orderedGuides(publishedLibrary(rows, 'en', { ...access, ...options })).map(item => item.slug)
    const settings = { qq_community_enabled: true, qq_transfer_enabled: false, lottery_enabled: true, image_studio_enabled: false }
    expect(list({ settings })).toEqual(['guides/keys', 'guides/lottery', 'guides/qq'])
    expect(list({ settings: { ...settings, qq_transfer_enabled: true }, batch: true, backend: true })).toEqual(['guides/keys', 'guides/batch', 'guides/qq', 'guides/transfer'])
    expect(list({ settings: { ...settings, qq_community_enabled: false, qq_transfer_enabled: true } })).not.toContain('guides/transfer')
    expect(list({ settings, simple: true, batch: true })).toEqual(['guides/keys'])
  })

  it('keeps Pi commands native to the selected terminal', () => {
    for (const shell of ['cmd', 'powershell']) {
      const prepare = clientPrepare('pi', 'windows', shell)
      const terminal = extendedClientFiles('pi', 'openai', 'https://example.test', 'YOUR_API_KEY', 'sample', shell)[1]!.content
      expect(prepare).toContain(shell === 'cmd' ? '%USERPROFILE%' : 'New-Item')
      expect(terminal).toContain('notepad')
      expect(terminal).not.toMatch(/mkdir -p|nano/)
    }
  })
})
