import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, expect, it, vi } from 'vitest'
import { createI18n } from 'vue-i18n'
import ProviderPricingCheck from '@/components/admin/operations/ProviderPricingCheck.vue'
import { checkProviderPricing, type ProviderPricingReport } from '@/api/admin/matureProviders'
import en from '@/i18n/locales/en/matureProviders'
import zh from '@/i18n/locales/zh/matureProviders'

vi.mock('@/api/admin/matureProviders', () => ({ checkProviderPricing: vi.fn() }))
const check = vi.mocked(checkProviderPricing)
const result = (): ProviderPricingReport => ({ status: 'mismatch', currency: 'CNY', default_currency: 'CNY', price_unit: 'per_1m_tokens', checked_at: '2026-11-26T08:00:00Z', source: '/api/provider/pricing', provider_revision: 4, matched: 1, mismatched: 1, unknown: 0, disabled: 0, models: [{ model: 'model-a', group: 'retail', status: 'mismatch', differences: [{ field: 'input', default: 1, upstream: 2 }] }] })
function open(locale = 'zh') {
  return mount(ProviderPricingCheck, { props: { providerId: 7, revision: 4 }, global: { plugins: [createI18n({ legacy: false, locale, messages: { zh: { matureProviders: zh }, en: { matureProviders: en } } })] } })
}
beforeEach(() => { vi.resetAllMocks(); check.mockResolvedValue(result()) })

it.each(['zh', 'en'])('shows model, group and actual differences with localized status (%s)', async locale => {
  const w = open(locale)
  expect(check).not.toHaveBeenCalled()
  await w.get('button').trigger('click'); await flushPromises()
  expect(check).toHaveBeenCalledWith(7, expect.any(AbortSignal))
  expect(w.get('[role="status"]').text()).toContain('1')
  expect(w.text()).toContain('model-a'); expect(w.text()).toContain('retail')
  expect(w.text()).toContain(locale === 'zh' ? '上游 2 / 本站默认 1 CNY' : 'Upstream 2 / site default 1 CNY')
  expect(w.text()).not.toContain('matureProviders.')
  w.unmount()
})

it('reports unsupported pricing as unverified, not matched', async () => {
  check.mockResolvedValue({ ...result(), status: 'unknown', mismatched: 0, matched: 0, models: [], reason: 'unsupported' })
  const w = open(); await w.get('button').trigger('click'); await flushPromises()
  expect(w.text()).toContain(zh.pricingReasons.unsupported)
  expect(w.get('[role="status"]').text()).toContain('尚无法确认')
  w.unmount()
})

it('clears stale success on retry and allows retry after failure', async () => {
  const w = open(); await w.get('button').trigger('click'); await flushPromises()
  check.mockRejectedValueOnce(new Error('network'))
  await w.get('button').trigger('click'); await flushPromises()
  expect(w.find('[role="status"]').exists()).toBe(false)
  expect(w.get('[role="alert"]').text()).toBe(zh.pricingReasons.unavailable)
  await w.get('button').trigger('click'); await flushPromises()
  expect(w.find('[role="alert"]').exists()).toBe(false)
  expect(w.find('[role="status"]').exists()).toBe(true)
  w.unmount()
})

it('rejects results for a changed provider configuration', async () => {
  check.mockResolvedValue({ ...result(), provider_revision: 5 })
  const w = open(); await w.get('button').trigger('click'); await flushPromises()
  expect(w.get('[role="alert"]').text()).toBe(zh.conflict)
  expect(w.find('[role="status"]').exists()).toBe(false)
  w.unmount()
})

it('disables repeated requests and aborts on unmount', async () => {
  check.mockImplementation(() => new Promise(() => {}))
  const w = open(); await w.get('button').trigger('click')
  expect(w.get('button').attributes('disabled')).toBeDefined()
  await w.get('button').trigger('click'); expect(check).toHaveBeenCalledTimes(1)
  const signal = check.mock.calls[0]?.[1]
  w.unmount(); expect(signal?.aborted).toBe(true)
})

it('shows bounded details and reveals more on demand', async () => {
  const data = result(); data.models = Array.from({ length: 12 }, (_, i) => ({ ...data.models[0]!, model: `model-${i}` }))
  check.mockResolvedValue(data)
  const w = open(); await w.get('button').trigger('click'); await flushPromises()
  expect(w.findAll('li')).toHaveLength(10)
  await w.findAll('button')[1]!.trigger('click'); expect(w.findAll('li')).toHaveLength(12)
  w.unmount()
})
