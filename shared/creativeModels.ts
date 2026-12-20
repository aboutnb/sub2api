// Use the public model ID, not the gateway platform: OpenAI-compatible
// channels also serve unrelated models. Keep equal versions in rate order.
function gptVersion(name: string) {
  return /(?:^|[^a-z0-9])gpt[-_ ]?(?:image[-_ ]?)?v?(\d+(?:\.\d+)*)/i.exec(name)?.[1]
}

const versions = new Intl.Collator('en', { numeric: true })

export function compareGPT(a: string, b: string) {
  const left = gptVersion(a)
  const right = gptVersion(b)
  if (!left || !right) return Number(!!right) - Number(!!left)
  return versions.compare(right, left) || Number(/sunburst/i.test(b)) - Number(/sunburst/i.test(a))
}

export function latestGPT<T>(items: T[], name: (item: T) => string): T | undefined {
  let latest: T | undefined
  for (const item of items) {
    if (gptVersion(name(item)) && (latest === undefined || compareGPT(name(item), name(latest)) < 0)) latest = item
  }
  return latest
}

export function creativeGroups<M, G extends { models: M[] }>(
  groups: G[], rate: (group: G) => number, name: (model: M) => string, capability: (model: M) => string,
): G[] {
  const selected = new Map<string, Set<G>>()
  const preferred: G[] = []
  const others: G[] = []
  for (const group of [...groups].sort((a, b) => rate(b) - rate(a))) {
    let hasGPT = false
    const models = group.models.filter(model => {
      if (!gptVersion(name(model))) return true
      const kind = capability(model)
      const top = selected.get(kind) ?? new Set<G>()
      if (top.size >= 3 && !top.has(group)) return false
      top.add(group)
      selected.set(kind, top)
      hasGPT = true
      return true
    })
    if (!models.length) continue
    models.sort((a, b) => compareGPT(name(a), name(b)))
    const target = hasGPT ? preferred : others
    target.push({ ...group, models })
  }
  return [...preferred, ...others]
}
