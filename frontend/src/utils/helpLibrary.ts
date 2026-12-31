import type { HelpDocument } from '@/api/helpDocs'
import type { PublicSettings } from '@/types'
import { FeatureFlags, resolveFeatureFlag, type RegisteredFeatureFlag } from './featureFlags'

const gates: Record<string, RegisteredFeatureFlag[]> = {
  plaza: ['modelPlaza'], channels: ['availableChannels'], monitor: ['channelMonitor'],
  studio: ['imageStudio'], purchase: ['payment'], subscriptions: ['subscription', 'userSubscriptions'],
  checkin: ['checkin'], lottery: ['lottery'], affiliate: ['affiliate'], transfer: ['qqTransfer'],
  tickets: ['supportTickets']
}

export interface HelpAccess {
  settings?: Partial<PublicSettings> | null
  simple: boolean
  batch: boolean
  backend: boolean
}

const guideOrder = [
  'keys', 'models', 'sdk', 'plaza', 'usage', 'channels', 'monitor', 'studio', 'canvas', 'batch',
  'purchase', 'subscriptions', 'redeem', 'checkin', 'lottery', 'affiliate', 'qq', 'transfer', 'tickets'
]

export function orderedGuides(items: HelpDocument[]) {
  const rank = (item: HelpDocument) => {
    const index = guideOrder.indexOf(item.slug.slice('guides/'.length))
    return index < 0 ? guideOrder.length : index
  }
  return items.filter(item => item.category === 'guide').sort((a, b) => rank(a) - rank(b))
}

function visible(slug: string, access: HelpAccess) {
  if (!slug.startsWith('guides/')) return true
  const topic = slug.slice('guides/'.length)
  if (access.simple && !['keys', 'models', 'plaza', 'sdk'].includes(topic)) return false
  if (topic === 'batch') return access.batch
  if (topic === 'lottery' && access.backend) return false
  if ((topic === 'qq' || topic === 'transfer') && !access.settings?.qq_community_enabled) return false
  return (gates[topic] ?? []).every(key => resolveFeatureFlag(access.settings, FeatureFlags[key]))
}

// An en/ snapshot is a translation, not an independent way to surface a withdrawn article.
export function publishedLibrary(items: HelpDocument[], locale: string, access: HelpAccess) {
  const bySlug = new Map(items.map(item => [item.slug, item]))
  return items.filter(item => !item.slug.startsWith('en/') && item.category !== 'read-frog' && visible(item.slug, access))
    .map(item => {
      const translation = bySlug.get('en/' + item.slug)
      if (!locale.startsWith('en') || !translation || translation.category !== item.category) return item
      return { ...translation, slug: item.slug, selector_schema: item.selector_schema }
    })
}
