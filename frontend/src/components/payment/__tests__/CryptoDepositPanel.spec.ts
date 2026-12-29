import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import CryptoDepositPanel from '../CryptoDepositPanel.vue'

const { cryptoDeposit, verifyCryptoDeposit, toDataURL, locale, sharedOrders, createShared, cancelShared } = vi.hoisted(() => ({
  sharedOrders: vi.fn(), createShared: vi.fn(), cancelShared: vi.fn(),
  cryptoDeposit: vi.fn(),
  verifyCryptoDeposit: vi.fn(),
  toDataURL: vi.fn(),
  locale: { value: 'zh-CN' }
}))
vi.mock('@/api/payment', () => ({ paymentAPI: { cryptoDeposit, verifyCryptoDeposit, sharedOrders, createShared, cancelShared } }))
vi.mock('qrcode', () => ({ default: { toDataURL } }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key, locale }) }))

const bsc = {
  chain: 'bsc', chain_id: 56, confirmations: 3, rate: '7.1', rate_source: 'test feed', rate_updated_at: '2026-12-23T10:00:00Z', available: true,
  assets: [{ symbol: 'USDT', contract: '0x' + '1'.repeat(40), decimals: 18, native: false, rate_cny: '7.1', minimum: '1.4', maximum: '50' }], history: []
}
const ethereum = {
  chain: 'ethereum', chain_id: 1, confirmations: 64, rate: '7.1', rate_source: 'test feed', rate_updated_at: '2026-12-23T10:00:00Z', available: true,
  assets: [{ symbol: 'ETH', decimals: 18, native: true, rate_cny: '18000', minimum: '0.0006' }], history: []
}
const render = () => mount(CryptoDepositPanel, { global: { stubs: { Icon: true } } })

afterEach(() => {
  vi.resetAllMocks()
  vi.unstubAllGlobals()
})

describe('CryptoDepositPanel', () => {
  const pending = {
    id: 42, chain: 'bsc', asset: 'USDT', amount: '11.23', status: 'pending',
    address: '0x' + 'e'.repeat(40), expires_at: new Date(Date.now() + 600_000).toISOString(),
  }
  const refresh = async (wrapper: ReturnType<typeof render>) => {
    await wrapper.findAll('button').find(button => button.text().includes('payment.crypto.refresh'))!.trigger('click')
    await flushPromises()
  }
  const openOrders = async (wrapper: ReturnType<typeof render>) => {
    const panel = wrapper.get('details')
    ;(panel.element as HTMLDetailsElement).open = true
    await panel.trigger('toggle')
    await flushPromises()
    return panel
  }

  it.each([
    { reason: 'V2 disabled', row: { shared_enabled: false } },
    { reason: 'quote unavailable', row: { rate: '', rate_updated_at: '', available: false } },
    { reason: 'no assets', row: { assets: null, available: false } },
    { reason: 'USDT removed', row: { assets: [{ ...bsc.assets[0], symbol: 'USDC' }] } },
  ])('preserves status without permitting payment when $reason', async ({ row }) => {
    const network = { ...bsc, shared_enabled: true, shared_history: true }
    cryptoDeposit.mockResolvedValueOnce({ data: { networks: [network] } })
      .mockResolvedValueOnce({ data: { networks: [{ ...network, ...row }] } })
    sharedOrders.mockResolvedValue({ data: [pending, { ...pending, id: 1, status: 'paid' }] })
    const wrapper = render()
    await flushPromises()
    expect(sharedOrders).not.toHaveBeenCalled()
    const panel = await openOrders(wrapper)
    expect(panel.text()).toContain(pending.address)
    await refresh(wrapper)
    expect(panel.text()).toContain('payment.crypto.shared.pending')
    expect(panel.text()).toContain('payment.crypto.shared.paid')
    expect(panel.text()).not.toContain(pending.address)
    expect(panel.text()).not.toContain('payment.crypto.shared.hint')
    expect(panel.find('button, form').exists()).toBe(false)
    expect(sharedOrders).toHaveBeenCalledTimes(1)
    expect(createShared).not.toHaveBeenCalled()
    expect(cancelShared).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('loads paid history on demand even if V2 is already disabled and prices are unavailable', async () => {
    cryptoDeposit.mockResolvedValue({ data: { networks: [{ ...bsc, shared_history: true, assets: null, available: false, rate: '' }] } })
    sharedOrders.mockResolvedValue({ data: [{ ...pending, status: 'paid' }] })
    const wrapper = render()
    await flushPromises()
    expect(sharedOrders).not.toHaveBeenCalled()
    const panel = await openOrders(wrapper)
    expect(panel.text()).toContain('payment.crypto.shared.paid')
    expect(panel.text()).not.toContain(pending.address)
    expect(panel.find('button, form').exists()).toBe(false)
    wrapper.unmount()
  })

  it('keeps V2 usable when the dedicated address is unavailable and requires reselection on asset removal', async () => {
    const network = { ...bsc, available: false, shared_enabled: true }
    cryptoDeposit.mockResolvedValueOnce({ data: { networks: [{ ...ethereum, available: false }, network] } })
      .mockResolvedValueOnce({ data: { networks: [{ ...network, assets: [{ ...bsc.assets[0], symbol: 'USDC' }] }] } })
    sharedOrders.mockResolvedValue({ data: [] })
    const wrapper = render()
    await flushPromises()
    expect(wrapper.get('[aria-pressed="true"]').text()).toContain('payment.crypto.shared.only')
    const panel = await openOrders(wrapper)
    await panel.get('input').setValue('10')
    expect(panel.get('button').attributes('disabled')).toBeUndefined()
    await refresh(wrapper)
    expect(panel.get<HTMLInputElement>('input').element.value).toBe('')
    await panel.get('input').setValue('11')
    await panel.get('form').trigger('submit')
    expect(createShared).not.toHaveBeenCalled()
    await panel.get('select').setValue('USDC')
    await panel.get('form').trigger('submit')
    await flushPromises()
    expect(createShared).toHaveBeenCalledWith({ chain: 'bsc', asset: 'USDC', amount: '11' })
    wrapper.unmount()
  })

  it('scopes shared orders to the selected network and clears the payable address when cancelled', async () => {
    const address = '0x' + 'b'.repeat(40)
    const pending = { id: 7, chain: 'bsc', amount: '10.05', asset: 'USDT', address, status: 'pending', expires_at: new Date(Date.now() + 60000).toISOString() }
    cryptoDeposit.mockResolvedValue({ data: { networks: [{ ...bsc, shared_enabled: true }] } })
    sharedOrders.mockResolvedValueOnce({ data: [] }).mockResolvedValueOnce({ data: [pending] }).mockResolvedValue({ data: [{ ...pending, status: 'cancelled' }] })
    const wrapper = render()
    await flushPromises()
    const panel = wrapper.get('details')
    ;(panel.element as HTMLDetailsElement).open = true
    await panel.trigger('toggle')
    await flushPromises()
    await panel.get('input').setValue('10')
    await panel.get('form').trigger('submit')
    await flushPromises()
    expect(createShared).toHaveBeenCalledWith({ chain: 'bsc', asset: 'USDT', amount: '10' })
    expect(panel.text()).toContain('10.05 USDT')
    expect(panel.text()).toContain(address)
    await panel.get('button').trigger('click')
    await flushPromises()
    expect(cancelShared).toHaveBeenCalledWith(7)
    expect(panel.text()).not.toContain(address)
    wrapper.unmount()
  })
  it('removes QR, address and price during a feed outage and restores them with the fresh quote', async () => {
    const row = { ...bsc, address: '0x' + 'a'.repeat(40), rate_source: 'OKX + Binance C2C' }
    for (const network of [row, { ...row, available: false, rate: '', rate_updated_at: '' }, { ...row, rate: '7.05' }]) {
      cryptoDeposit.mockResolvedValueOnce({ data: { networks: [network] } })
    }
    toDataURL.mockResolvedValue('qr')
    const wrapper = render()
    const refresh = async () => {
      await wrapper.findAll('button').find(b => b.text().includes('payment.crypto.refresh'))!.trigger('click')
      await flushPromises()
    }
    await flushPromises()
    expect(wrapper.text()).toContain(row.address)
    await refresh()
    expect(wrapper.text()).toContain('payment.crypto.rateUnavailable')
    expect(wrapper.text()).not.toContain(row.address)
    expect(wrapper.text()).not.toContain('7.1')
    expect(wrapper.find('img').exists()).toBe(false)
    await refresh()
    expect(wrapper.text()).toContain('7.05 CNY')
    expect(wrapper.text()).toContain(row.address)
    wrapper.unmount()
  })

  it('keeps provisional entries out of completed history and preserves review status', async () => {
    const address = '0x' + 'a'.repeat(40)
    const hash = '0x' + '1'.repeat(64)
    const row = { chain: 'bsc', tx_hash: hash, asset: 'USDT', log_index: 1, amount: '12.34', status: 'credited', provisional: true, created_at: new Date().toISOString() }
    const history = [row, { ...row, log_index: 2, amount: '56.78', status: 'review' }]
    cryptoDeposit.mockResolvedValue({ data: { enabled: true, networks: [{ ...bsc, address, history }] } })
    verifyCryptoDeposit.mockResolvedValue({ data: { status: 'provisional', provisional: true, chain: 'bsc', tx_hash: hash } })
    toDataURL.mockResolvedValue('data:image/png;base64,abc')
    const wrapper = render()
    await flushPromises()
    await wrapper.get('input').setValue(hash)
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(wrapper.text()).toContain('payment.crypto.verifyProvisional')
    expect(wrapper.text()).not.toContain('payment.crypto.verifyCredited')
    const select = wrapper.get('select[aria-label="payment.crypto.statusFilter"]')
    await select.setValue('credited')
    expect(wrapper.text()).not.toContain('12.34')
    await select.setValue('provisional')
    expect(wrapper.text()).toContain('12.34')
    expect(wrapper.text()).not.toContain('56.78')
    await select.setValue('review')
    expect(wrapper.text()).toContain('56.78')
    wrapper.unmount()
  })

  it('exposes only the current address, including when an old QR request resolves late', async () => {
    const old = '0x' + 'a'.repeat(40)
    const fresh = '0x' + 'b'.repeat(40)
    const network = { ...bsc, address: old }
    const reply = (row: typeof network) => ({ data: { enabled: true, networks: [row] } })
    const pending = { ...network, upgrade_available: true }
    const upgraded = { ...network, address: fresh, has_legacy_address: true, forwarder_version: 2 }
    cryptoDeposit.mockResolvedValueOnce(reply(network)).mockResolvedValueOnce(reply(pending))
      .mockResolvedValueOnce(reply(upgraded)).mockRejectedValueOnce(new Error('offline'))
    let resolveOld!: (url: string) => void
    toDataURL.mockReturnValueOnce(new Promise<string>(resolve => { resolveOld = resolve })).mockResolvedValue('new-qr')
    const writeText = vi.fn().mockResolvedValue(undefined)
    vi.stubGlobal('navigator', { clipboard: { writeText } })
    const wrapper = render()
    const click = async (key: string) => {
      await wrapper.findAll('button').find(button => button.text().includes('payment.crypto.' + key))!.trigger('click')
      await flushPromises()
    }
    await flushPromises()
    await click('refresh')
    expect(wrapper.text()).not.toContain(old)
    expect(wrapper.find('img').exists()).toBe(false)
    await click('upgradeAction')
    expect(cryptoDeposit).toHaveBeenLastCalledWith(true, 'bsc')
    resolveOld('old-qr')
    await flushPromises()
    expect(wrapper.get('img').attributes('src')).toBe('new-qr')
    expect(wrapper.get('a').attributes('href')).toContain(fresh)
    expect(wrapper.text()).toContain('payment.crypto.upgradedTitle')
    await click('copy')
    expect(writeText).toHaveBeenCalledWith(fresh)
    await click('refresh')
    expect(wrapper.text()).not.toContain(fresh)
    expect(wrapper.find('img').exists()).toBe(false)
    wrapper.unmount()
  })

  it('lists networks, claims only the selected network and verifies a hash through the API', async () => {
    const address = '0x' + 'a'.repeat(40)
    cryptoDeposit
      .mockResolvedValueOnce({ data: { enabled: true, networks: [bsc, ethereum] } })
      .mockResolvedValueOnce({ data: { enabled: true, networks: [ethereum] } })
      .mockResolvedValueOnce({ data: { enabled: true, networks: [bsc] } })
      .mockResolvedValue({ data: { enabled: true, networks: [{ ...bsc, address }] } })
    verifyCryptoDeposit.mockResolvedValue({ data: { status: 'pending', chain: 'bsc', tx_hash: '0x' + '2'.repeat(64), confirmations: 2, required_confirmations: 3 } })
    toDataURL.mockResolvedValue('data:image/png;base64,abc')

    const wrapper = render()
    await flushPromises()
    expect(cryptoDeposit).toHaveBeenNthCalledWith(1, false, undefined)
    expect(wrapper.text()).toContain('Ethereum (ERC20)')
    expect(wrapper.text()).toContain('7.1')

    await wrapper.get('button[aria-pressed="false"]').trigger('click')
    await flushPromises()
    expect(cryptoDeposit).toHaveBeenNthCalledWith(2, false, 'ethereum')
    expect(wrapper.text()).toContain('BSC (BEP20)')

    await wrapper.get('button[aria-pressed="false"]').trigger('click')
    await flushPromises()
    const claimButton = wrapper.findAll('button').find(button => button.text().includes('payment.crypto.claim'))
    expect(claimButton).toBeDefined()
    await claimButton!.trigger('click')
    await flushPromises()
    expect(cryptoDeposit).toHaveBeenLastCalledWith(true, 'bsc')
    expect(wrapper.findAll('code').some(code => code.text() === address)).toBe(true)
    expect(wrapper.get('img').attributes('src')).toContain('data:image/png')

    const hash = '0x' + '2'.repeat(64)
    await wrapper.get('input').setValue(hash)
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(verifyCryptoDeposit).toHaveBeenCalledWith({ chain: 'bsc', tx_hash: hash })
    expect(wrapper.text()).toContain('payment.crypto.verifyPending')
    wrapper.unmount()
  })

  it('filters history by status and time without changing address ownership', async () => {
    const now = new Date()
    const recent = { chain: 'bsc', tx_hash: '0x' + '3'.repeat(64), log_index: 0, asset: 'USDT', amount: '2', status: 'credited', confirmations: 3, created_at: now.toISOString() }
    const old = { ...recent, tx_hash: '0x' + '4'.repeat(64), status: 'review', created_at: '2020-01-01T00:00:00Z' }
    cryptoDeposit.mockResolvedValue({ data: { enabled: true, networks: [{ ...bsc, address: '0x' + 'a'.repeat(40), history: [recent, old] }] } })
    toDataURL.mockResolvedValue('data:image/png;base64,abc')
    const wrapper = render()
    await flushPromises()
    expect(wrapper.text()).toContain(recent.tx_hash)
    expect(wrapper.text()).toContain(old.tx_hash)
    const selects = wrapper.findAll('select')
    await selects[0].setValue('credited')
    await selects[1].setValue('today')
    expect(wrapper.text()).toContain(recent.tx_hash)
    expect(wrapper.text()).not.toContain(old.tx_hash)
    wrapper.unmount()
  })

  it('explains ignored and manual-review transaction results separately', async () => {
    cryptoDeposit.mockResolvedValue({ data: { enabled: true, networks: [bsc] } })
    verifyCryptoDeposit
      .mockResolvedValueOnce({ data: { status: 'ignored', chain: 'bsc', tx_hash: '0x' + '5'.repeat(64) } })
      .mockResolvedValueOnce({ data: { status: 'review', chain: 'bsc', tx_hash: '0x' + '6'.repeat(64) } })
    const wrapper = render()
    await flushPromises()

    await wrapper.get('input').setValue('0x' + '5'.repeat(64))
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(wrapper.text()).toContain('payment.crypto.verifyIgnored')

    await wrapper.get('input').setValue('0x' + '6'.repeat(64))
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(wrapper.text()).toContain('payment.crypto.verifyReview')
    wrapper.unmount()
  })
})
