import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import en from '@/i18n/locales/en/admin/settings'
import zh from '@/i18n/locales/zh/admin/settings'
import CryptoDepositAdminSettings from '../CryptoDepositAdminSettings.vue'

const {
  getCryptoDepositConfig,
  updateCryptoDepositConfig,
  getCryptoWalletStatus,
  initializeCryptoWallet,
  getCryptoSweepConfig,
  updateCryptoSweepConfig,
  getCryptoRecovery,
  resumeCryptoRecovery,
  getCryptoSweepJobs,
} = vi.hoisted(() => ({
  getCryptoDepositConfig: vi.fn(),
  updateCryptoDepositConfig: vi.fn(),
  getCryptoWalletStatus: vi.fn(),
  initializeCryptoWallet: vi.fn(),
  getCryptoSweepConfig: vi.fn(),
  updateCryptoSweepConfig: vi.fn(),
  getCryptoRecovery: vi.fn(),
  resumeCryptoRecovery: vi.fn(),
  getCryptoSweepJobs: vi.fn(),
}))

vi.mock('@/api/admin/payment', () => ({
  adminPaymentAPI: {
    getCryptoDepositConfig,
    updateCryptoDepositConfig,
    getCryptoWalletStatus,
    initializeCryptoWallet,
    getCryptoSweepConfig,
    updateCryptoSweepConfig,
    getCryptoRecovery,
    resumeCryptoRecovery,
    getCryptoSweepJobs,
  },
}))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

const config = {
  enabled: false,
  encryption_configured: true,
  networks: [{
    chain: 'bsc', enabled: false, rpc_url_configured: true, chain_id: 56, confirmations: 3,
    addresses: [], assets: [{ symbol: 'USDT', contract: '0x' + '1'.repeat(40), decimals: 18, native: false, rate_cny: '7.1' }],
    rate_source: 'fixture', rate_updated_at: '2026-12-23T10:00:00Z', rate_max_age_seconds: 3600,
    max_head_age_seconds: 60, canonical_recheck_seconds: 10, provisional_credit: false,
  }],
}

beforeEach(() => {
  getCryptoWalletStatus.mockResolvedValue({ data: { configured: false, deposit_configured: false, hot_configured: false, hot_evm_address: '', hot_solana_address: '', gas_configured: false, sweep_ready: false, derivation: '' } })
  getCryptoSweepConfig.mockResolvedValue({ data: { enabled: false, networks: null } })
  getCryptoRecovery.mockResolvedValue({ data: [] })
  getCryptoSweepJobs.mockResolvedValue({ data: [] })
})
afterEach(() => vi.resetAllMocks())

describe('CryptoDepositAdminSettings', () => {
  it.each([
    { mode: 'hd', current: 'hd' },
    { mode: 'forwarder', current: 'forwarder', version: 1 },
    { mode: 'forwarder', current: 'forwarder', version: 2 },
    { mode: 'invalid', current: null },
    { mode: undefined, current: null },
  ])('identifies the EVM allocation policy ($mode, Hub $version) independently of the operator and shared orders', async ({ mode, current, version }) => {
    const hub = '0x' + 'a'.repeat(40)
    getCryptoDepositConfig.mockResolvedValue({ data: {
      ...config, enabled: true, networks: [{ ...config.networks[0], enabled: true, shared_enabled: true, shared_address: '0x' + 'b'.repeat(40) }],
    } })
    getCryptoWalletStatus.mockResolvedValueOnce({ data: {
      configured: true,
      operator_evm_address: '0x' + 'c'.repeat(40),
      evm_address_policy: mode && {
        mode, hub_version: version, hub_address: version ? hub : undefined,
        auto_rotate: false, historical_hub_count: 0,
      },
    } })
    const wrapper = mount(CryptoDepositAdminSettings)
    await flushPromises()
    const cards = wrapper.get('[data-testid="crypto-address-modes"]')
    expect(cards.isVisible()).toBe(true)
    for (const [index, key] of ['hd', 'shared', 'forwarder'].entries()) {
      const card = cards.get(`[data-testid="crypto-mode-${key}"]`)
      expect(card.text()).toContain(`V${index + 1}`)
      expect(card.find('[data-testid="crypto-mode-current"]').exists()).toBe(key === current)
    }
    const forwarder = cards.get('[data-testid="crypto-mode-forwarder"]')
    expect(cards.get('[data-testid="crypto-mode-shared"]').text()).toContain('networks.bsc')
    expect(cards.get('#crypto-server-setup').isVisible()).toBe(false)
    await forwarder.get('button').trigger('click')
    expect(cards.get('#crypto-server-setup').text()).toContain('AIVOZA_CRYPTO_EVM_FORWARDERS')
    expect(forwarder.get('button').attributes('aria-expanded')).toBe('true')
    expect(updateCryptoDepositConfig).not.toHaveBeenCalled()
    if (version) {
      expect(forwarder.text()).toContain(`Hub v${version}`)
      expect(forwarder.text()).toContain(hub)
    } else {
      expect(forwarder.text()).not.toMatch(/Hub v\d/)
    }
    expect(cards.find('[role="alert"]').exists()).toBe(mode === 'invalid')
    wrapper.unmount()
  })

  it('requires a matching confirmation only for a new or changed V2 address', async () => {
    const existing = '0x' + 'a'.repeat(40)
    const network = { ...config.networks[0], enabled: true, shared_enabled: true, shared_address: existing }
    getCryptoDepositConfig.mockResolvedValue({ data: { ...config, enabled: true, networks: [network] } })
    updateCryptoDepositConfig.mockImplementation(async value => ({ data: value }))
    const wrapper = mount(CryptoDepositAdminSettings)
    await flushPromises()
    await wrapper.get('[data-testid="crypto-open-shared"]').trigger('click')
    const save = async () => {
      await wrapper.get('[data-testid="crypto-config-code"]').setValue('123456')
      await wrapper.get('[data-testid="crypto-config-save"]').trigger('click')
      await flushPromises()
    }
    expect(wrapper.find('[data-testid="crypto-shared-confirm-bsc"]').exists()).toBe(false)
    await wrapper.get('[data-testid="crypto-rate-USDT"]').setValue('7.0')
    await save()
    expect(updateCryptoDepositConfig).toHaveBeenCalledOnce()
    expect(updateCryptoDepositConfig.mock.calls[0][0].networks[0]).toMatchObject({
      shared_enabled: true, shared_address: existing, assets: [{ rate_cny: '7.0' }],
    })
    const address = wrapper.get('[data-testid="crypto-shared-address-bsc"]')
    await address.setValue('0x' + 'b'.repeat(40))
    await wrapper.get('[data-testid="crypto-shared-confirm-bsc"]').setValue(existing)
    await save()
    expect(updateCryptoDepositConfig).toHaveBeenCalledOnce()
    expect(wrapper.get('#crypto-settings-network [role="alert"]').text()).toContain('sharedMismatch')
    expect(wrapper.get<HTMLInputElement>('[data-testid="crypto-config-code"]').element.value).toBe('')
    wrapper.unmount()
  })

  it('opens V2 only for EVM networks, resets confirmation on address changes and keeps drafts across panels', async () => {
    const networks = [config.networks[0], { ...config.networks[0], chain: 'polygon' }, { ...config.networks[0], chain: 'solana' }]
    getCryptoDepositConfig.mockResolvedValue({ data: {
      ...config, enabled: true, networks: networks.map(network => ({ ...network, enabled: true, shared_enabled: false })),
    } })
    updateCryptoDepositConfig.mockImplementation(async value => ({ data: value }))
    const wrapper = mount(CryptoDepositAdminSettings, { attachTo: document.body })
    await flushPromises()
    expect(wrapper.get('#crypto-settings-network').isVisible()).toBe(false)
    await wrapper.get('[data-testid="crypto-mode-shared"] [data-testid="crypto-open-shared"]').trigger('click')
    expect(wrapper.get('#crypto-settings-network').isVisible()).toBe(true)
    expect(wrapper.get('[data-testid="crypto-shared-bsc"]').isVisible()).toBe(true)
    expect(wrapper.find('[data-testid="crypto-shared-solana"]').exists()).toBe(false)
    await wrapper.get('[data-testid="crypto-shared-enabled-polygon"]').setValue(true)
    const address = wrapper.get<HTMLInputElement>('[data-testid="crypto-shared-address-polygon"]')
    const confirm = wrapper.get<HTMLInputElement>('[data-testid="crypto-shared-confirm-polygon"]')
    await address.setValue('0x' + 'a'.repeat(40))
    await confirm.setValue(address.element.value)
    const replacement = '0x' + 'b'.repeat(40)
    await address.setValue(replacement)
    expect(confirm.element.value).toBe('')
    await confirm.setValue(replacement)
    for (const panel of ['sweep', 'review', 'wallet', 'network']) {
      await wrapper.get(`[data-testid="crypto-panel-${panel}"]`).trigger('click')
      expect(wrapper.get(`#crypto-settings-${panel}`).isVisible()).toBe(true)
    }
    expect(updateCryptoDepositConfig).not.toHaveBeenCalled()
    expect(initializeCryptoWallet).not.toHaveBeenCalled()
    expect(wrapper.get<HTMLInputElement>('[data-testid="crypto-shared-address-polygon"]').element.value).toBe(replacement)
    await wrapper.get('[data-testid="crypto-config-code"]').setValue('123456')
    await wrapper.get('[data-testid="crypto-config-save"]').trigger('click')
    await flushPromises()
    expect(updateCryptoDepositConfig).toHaveBeenCalledOnce()
    expect(updateCryptoDepositConfig.mock.calls[0][0].networks).toMatchObject([
      { chain: 'bsc', shared_enabled: false },
      { chain: 'polygon', shared_enabled: true, shared_address: replacement, confirm_shared: replacement },
      { chain: 'solana', shared_enabled: false },
    ])
    expect(updateCryptoSweepConfig).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it.each([['zh', zh], ['en', en]] as const)('directs operators to the live wallet policy in %s', (_, locale) => {
    const copy = locale.settings.payment.cryptoDeposit
    for (const message of [copy.adminListMissing, copy.adminListInvalid, copy.adminAccessRequired]) {
      expect(message).toContain('wallet-admins.json')
    }
    for (const message of [copy.adminListMissing, copy.adminListInvalid, copy.adminAccessRequired, copy.adminNotAllowed]) {
      expect(message).not.toMatch(/CRYPTO_ADMIN_USER_IDS|重启|重建|restart|recreate/i)
    }
  })

  it('stops on an unconfigured allowlist and retries without remounting or saving', async () => {
    getCryptoDepositConfig.mockRejectedValueOnce({ status: 403, reason: 'WALLET_ADMIN_ALLOWLIST_UNSET' })
      .mockResolvedValueOnce({ data: config })
    const wrapper = mount(CryptoDepositAdminSettings)
    await flushPromises()
    expect(wrapper.get('[role="alert"]').text()).toContain('cryptoDeposit.adminListMissing')
    expect(wrapper.find('[data-testid="crypto-deposit-unsaved"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="crypto-config-save"]').exists()).toBe(false)
    expect(getCryptoWalletStatus).not.toHaveBeenCalled()
    expect(getCryptoSweepConfig).not.toHaveBeenCalled()
    expect(getCryptoSweepJobs).not.toHaveBeenCalled()
    await wrapper.get('[data-testid="crypto-config-retry"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[role="alert"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="crypto-config-save"]').exists()).toBe(true)
    expect(getCryptoWalletStatus).toHaveBeenCalledOnce()
    expect(getCryptoSweepConfig).toHaveBeenCalledOnce()
    expect(updateCryptoDepositConfig).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it.each([
    [{ reason: 'WALLET_ADMIN_NOT_ALLOWED' }, 'cryptoDeposit.adminNotAllowed'],
    [{ response: { data: { reason: 'WALLET_ADMIN_ALLOWLIST_INVALID' } } }, 'cryptoDeposit.adminListInvalid'],
    [{ reason: 'WALLET_ADMIN_SESSION_REQUIRED' }, 'cryptoDeposit.adminLoginRequired'],
    [{ message: 'Wallet administrator session required' }, 'cryptoDeposit.adminAccessRequired'],
    [{ reason: 'OTHER_RESTRICTION', message: 'Different restriction' }, 'Different restriction'],
  ] as const)('explains the specific access denial: %s', async (detail, expected) => {
    getCryptoDepositConfig.mockRejectedValueOnce({ status: 403, ...detail })
    const wrapper = mount(CryptoDepositAdminSettings)
    await flushPromises()
    expect(wrapper.get('[role="alert"]').text()).toContain(expected)
    wrapper.unmount()
  })

  it('restores only the recommended network limits and preserves operator choices through save', async () => {
    const addresses = ['0x' + 'a'.repeat(40), '0x' + 'b'.repeat(40)]
    const network = {
      ...config.networks[0], enabled: true, confirmations: 18, rpc_dual: true, rpc_backup_count: 1,
      addresses: [` ${addresses[0]},\n${addresses[1]} `, ''],
      credit_min_amount: '5', credit_max_amount: '800', provisional_credit: false,
    }
    getCryptoDepositConfig.mockResolvedValue({ data: { ...config, networks: [network] } })
    updateCryptoDepositConfig.mockImplementation(async value => ({ data: value }))
    const wrapper = mount(CryptoDepositAdminSettings)
    await flushPromises()
    const advanced = wrapper.get('[data-testid="crypto-advanced-bsc"]')
    expect((advanced.element as HTMLDetailsElement).open).toBe(false)
    expect((wrapper.get('[data-testid="crypto-operations"]').element as HTMLDetailsElement).open).toBe(false)
    await wrapper.get('[data-testid="crypto-primary"]').setValue('https://fixture.example/rpc')
    await advanced.get('[data-testid="crypto-reset"]').trigger('click')
    expect(updateCryptoDepositConfig).not.toHaveBeenCalled()
    await wrapper.get('[data-testid="crypto-config-code"]').setValue('123456')
    await wrapper.get('[data-testid="crypto-config-save"]').trigger('click')
    await flushPromises()
    expect(updateCryptoDepositConfig.mock.calls[0][0].networks[0]).toMatchObject({
      enabled: true, rpc_url: 'https://fixture.example/rpc', rpc_dual: true, rpc_backups: [],
      addresses,
      assets: network.assets, rate_updated_at: network.rate_updated_at, rate_source: 'fixture',
      credit_min_amount: '0.001', credit_max_amount: '10000', confirmations: 3, provisional_credit: false,
      rate_max_age_seconds: 3600, max_head_age_seconds: 180, canonical_recheck_seconds: 60,
    })
    expect((wrapper.get('[data-testid="crypto-primary"]').element as HTMLInputElement).value).toBe('')
    expect(wrapper.find('[data-testid="crypto-deposit-unsaved"]').exists()).toBe(false)
    expect(updateCryptoSweepConfig).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('keeps legacy bounds empty and rejects one-sided or reversed limits without sending a code', async () => {
    getCryptoDepositConfig.mockResolvedValue({ data: config })
    const wrapper = mount(CryptoDepositAdminSettings)
    await flushPromises()
    expect((wrapper.get('[data-testid="crypto-min"]').element as HTMLInputElement).value).toBe('')
    expect((wrapper.get('[data-testid="crypto-max"]').element as HTMLInputElement).value).toBe('')
    await wrapper.get('[data-testid="crypto-min"]').setValue('5')
    for (const max of ['', '4']) {
      await wrapper.get('[data-testid="crypto-max"]').setValue(max)
      const code = wrapper.get('[data-testid="crypto-config-code"]')
      await code.setValue('123456')
      await wrapper.get('[data-testid="crypto-config-save"]').trigger('click')
      await flushPromises()
      expect(wrapper.text()).toContain('cryptoDeposit.stableInvalid')
      expect((code.element as HTMLInputElement).value).toBe('')
    }
    expect(updateCryptoDepositConfig).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('keeps disabled C2C quotes blank until a manual price is entered', async () => {
    const network = { ...config.networks[0], rate_mode: 'c2c', rate_source: '', rate_updated_at: '',
      assets: [{ ...config.networks[0].assets[0], rate_cny: '' }] }
    getCryptoDepositConfig.mockResolvedValue({ data: { ...config, networks: [network] } })
    updateCryptoDepositConfig.mockImplementation(async value => ({ data: value }))
    const wrapper = mount(CryptoDepositAdminSettings)
    await flushPromises()
    expect(wrapper.find('[data-testid="crypto-deposit-unsaved"]').exists()).toBe(false)
    await wrapper.get('[data-testid="crypto-rate-mode"]').setValue('manual')
    await wrapper.get('[data-testid="crypto-rate-USDT"]').setValue('6.99')
    await wrapper.get('[data-testid="crypto-config-code"]').setValue('123456')
    await wrapper.get('[data-testid="crypto-config-save"]').trigger('click')
    await flushPromises()
    expect(updateCryptoDepositConfig.mock.calls[0][0].networks[0]).toMatchObject({
      rate_source: 'manual', rate_updated_at: expect.stringMatching(/T.*Z$/), rate_mode: 'manual',
      assets: [expect.objectContaining({ rate_cny: '6.99' })],
    })
    wrapper.unmount()
  })

  it('preserves masked backups, replaces them as a set, and explicitly clears dual RPC', async () => {
    const network = { ...config.networks[0], enabled: true, rpc_backup_count: 2, rpc_dual: true }
    getCryptoDepositConfig.mockResolvedValue({ data: { ...config, networks: [network] } })
    updateCryptoDepositConfig.mockImplementation(async (value) => ({
      data: { ...value, networks: [{ ...value.networks[0], rpc_backup_count: value.networks[0].clear_rpc_backups ? 0 : 2, rpc_backups: undefined }] }
    }))
    const wrapper = mount(CryptoDepositAdminSettings)
    await flushPromises()
    const save = async () => {
      await wrapper.get('[data-testid="crypto-config-code"]').setValue('123456')
      await wrapper.findAll('button').find(b => b.text().includes('cryptoDeposit.save'))!.trigger('click')
      await flushPromises()
      return updateCryptoDepositConfig.mock.calls.at(-1)![0].networks[0]
    }
    await wrapper.get('[aria-label="admin.settings.payment.cryptoDeposit.rateMode"]').setValue('c2c')
    expect(wrapper.text()).toContain('admin.settings.payment.cryptoDeposit.liveHint')
    expect(await save()).toMatchObject({ rate_mode: 'c2c', rpc_dual: true, rpc_backups: [], rate_updated_at: '' })
    const fields = wrapper.findAll('[aria-label="admin.settings.payment.cryptoDeposit.backupSlot"]')
    await fields[0].setValue(' https://a.example/test-key ')
    await fields[1].setValue('https://b.example/')
    expect((await save()).rpc_backups).toEqual(['https://a.example/test-key', 'https://b.example/'])
    expect(wrapper.html()).not.toContain('test-key')
    await wrapper.findAll('button').find(b => b.text().includes('cryptoDeposit.clearBackups'))!.trigger('click')
    expect(await save()).toMatchObject({ clear_rpc_backups: true, rpc_backups: [], rpc_dual: false })
    wrapper.unmount()
  })

  it('loads and saves an independent chain config without exposing the saved RPC URL', async () => {
    getCryptoDepositConfig.mockResolvedValue({ data: config })
    updateCryptoDepositConfig.mockImplementation(async (value) => ({ data: value }))
    const wrapper = mount(CryptoDepositAdminSettings)
    await flushPromises()

    expect(wrapper.text()).toContain('admin.settings.payment.cryptoDeposit.title')
    await wrapper.get('[aria-label="admin.settings.payment.cryptoDeposit.enable"]').trigger('click')
    await wrapper.findAll('[aria-label="admin.settings.payment.cryptoDeposit.networkEnabled"]')[0].trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="crypto-deposit-unsaved"]').exists()).toBe(true)
    expect((wrapper.find('[data-testid="crypto-deposit-network-bsc"]').element as HTMLDetailsElement).open).toBe(true)
    await wrapper.findAll('[data-testid="crypto-deposit-network-toolbar"] button')[1].trigger('click')
    expect((wrapper.find('[data-testid="crypto-deposit-network-bsc"]').element as HTMLDetailsElement).open).toBe(false)
    await wrapper.get('[data-testid="crypto-deposit-network-toolbar"] button').trigger('click')
    expect((wrapper.find('[data-testid="crypto-deposit-network-bsc"]').element as HTMLDetailsElement).open).toBe(true)
    expect(wrapper.text()).toContain('admin.settings.payment.cryptoDeposit.rpcConfigured')
    expect(wrapper.find('input[type="password"]').exists()).toBe(true)
    expect(wrapper.find('input[type="password"]').attributes('value')).toBeUndefined()

    await wrapper.get('[data-testid="crypto-config-code"]').setValue('123456')
    await wrapper.findAll('button').find((button) => button.text().includes('cryptoDeposit.save'))!.trigger('click')
    await flushPromises()
    expect(updateCryptoDepositConfig).toHaveBeenCalledOnce()
    const saved = updateCryptoDepositConfig.mock.calls[0][0]
    expect(updateCryptoDepositConfig.mock.calls[0][1]).toBe('123456')
    expect((wrapper.get('[data-testid="crypto-config-code"]').element as HTMLInputElement).value).toBe('')
    expect(saved.enabled).toBe(true)
    expect(saved.networks[0].enabled).toBe(true)
    expect(saved.networks[0].rpc_url).toBe('')
    expect(saved.networks[0].addresses).toEqual([])
    wrapper.unmount()
  })

  it('initializes separate encrypted HD wallets only after submitting TOTP', async () => {
    getCryptoDepositConfig.mockResolvedValue({ data: config })
    initializeCryptoWallet.mockResolvedValue({ data: { configured: true, deposit_configured: true, hot_configured: true, hot_evm_address: '0xhot', hot_solana_address: 'hotSol', gas_configured: true, sweep_ready: false, derivation: 'EVM BIP44' } })
    const wrapper = mount(CryptoDepositAdminSettings)
    await flushPromises()
    const mnemonicFields = wrapper.findAll('textarea')
    await mnemonicFields[0].setValue('deposit mnemonic fixture')
    await mnemonicFields[1].setValue('hot mnemonic fixture')
    await wrapper.find('input[maxlength="8"]').setValue('123456')
    await wrapper.findAll('button').find((button) => button.text().includes('cryptoDeposit.walletInitialize'))!.trigger('click')
    await flushPromises()

    expect(initializeCryptoWallet).toHaveBeenCalledWith({
      deposit_mnemonic: 'deposit mnemonic fixture',
      hot_mnemonic: 'hot mnemonic fixture',
      totp_code: '123456',
    })
    expect(wrapper.find('[data-testid="crypto-deposit-wallet-vault"]').text()).toContain('cryptoDeposit.sweepNotReady')
    expect(wrapper.findAll('textarea')).toHaveLength(0)
    expect(wrapper.text()).not.toContain('deposit mnemonic fixture')
    expect(wrapper.text()).not.toContain('hot mnemonic fixture')
    wrapper.unmount()
  })

  it('saves a replacement RPC URL after the clear action is canceled by typing', async () => {
    getCryptoDepositConfig.mockResolvedValue({ data: config })
    updateCryptoDepositConfig.mockImplementation(async (value) => ({ data: value }))
    const wrapper = mount(CryptoDepositAdminSettings)
    await flushPromises()
    await wrapper.findAll('[aria-label="admin.settings.payment.cryptoDeposit.networkEnabled"]')[0].trigger('click')
    await flushPromises()

    await wrapper.findAll('button').find((button) => button.text().includes('cryptoDeposit.clearRpc'))!.trigger('click')
    await wrapper.find('input[type="password"]').setValue('https://replacement-rpc.example')
    await wrapper.get('[data-testid="crypto-config-code"]').setValue('123456')
    await wrapper.findAll('button').find((button) => button.text().includes('cryptoDeposit.save'))!.trigger('click')
    await flushPromises()

    const saved = updateCryptoDepositConfig.mock.calls[0][0]
    expect(saved.networks[0].rpc_url).toBe('https://replacement-rpc.example')
    expect(saved.networks[0].clear_rpc_url).toBe(false)
    wrapper.unmount()
  })

  it('normalizes null address pools and asset lists from the API', async () => {
    getCryptoDepositConfig.mockResolvedValue({
      data: {
        ...config,
        networks: [{ ...config.networks[0], addresses: null, assets: null }],
      },
    })
    const wrapper = mount(CryptoDepositAdminSettings)
    await flushPromises()

    expect(wrapper.find('[role="alert"]').exists()).toBe(false)
    expect((wrapper.find('textarea').element as HTMLTextAreaElement).value).toBe('')
    expect(wrapper.text()).toContain('admin.settings.payment.cryptoDeposit.networkSummary')
    await wrapper.findAll('[aria-label="admin.settings.payment.cryptoDeposit.networkEnabled"]')[0].trigger('click')
    await wrapper.findAll('button').find((button) => button.text().includes('cryptoDeposit.addAsset'))!.trigger('click')
    await wrapper.get('[data-testid="crypto-config-code"]').setValue('123456')
    await wrapper.findAll('button').find((button) => button.text().includes('cryptoDeposit.save'))!.trigger('click')
    await flushPromises()
    expect(updateCryptoDepositConfig).toHaveBeenCalledOnce()
    expect(updateCryptoDepositConfig.mock.calls[0][0].networks[0].assets).toHaveLength(1)
    wrapper.unmount()
  })

  it('normalizes a null networks field from the API', async () => {
    getCryptoDepositConfig.mockResolvedValue({ data: { enabled: false, encryption_configured: true, networks: null } })
    const wrapper = mount(CryptoDepositAdminSettings)
    await flushPromises()

    expect(wrapper.find('[role="alert"]').exists()).toBe(false)
    expect(wrapper.text()).toContain('admin.settings.payment.cryptoDeposit.networkSummary')
    expect(wrapper.find('[data-testid^="crypto-deposit-network-"] textarea').exists()).toBe(false)
    wrapper.unmount()
  })

  it('applies and surfaces freshness defaults for previously empty network settings', async () => {
    getCryptoDepositConfig.mockResolvedValue({
      data: {
        ...config,
        networks: [{
          ...config.networks[0],
          rate_max_age_seconds: 0,
          max_head_age_seconds: 0,
          canonical_recheck_seconds: 0,
        }],
      },
    })
    updateCryptoDepositConfig.mockImplementation(async (value) => ({ data: value }))
    const wrapper = mount(CryptoDepositAdminSettings)
    await flushPromises()

    expect(wrapper.find('[data-testid="crypto-deposit-unsaved"]').exists()).toBe(true)
    const numericValues = wrapper.findAll('input[type="number"]').map((input) => (input.element as HTMLInputElement).value)
    expect(numericValues).toContain('3600')
    expect(numericValues).toContain('180')
    expect(numericValues).toContain('600')

    await wrapper.get('[data-testid="crypto-config-code"]').setValue('123456')
    await wrapper.findAll('button').find((button) => button.text().includes('cryptoDeposit.save'))!.trigger('click')
    await flushPromises()
    expect(updateCryptoDepositConfig.mock.calls[0][0].networks[0]).toMatchObject({
      rate_max_age_seconds: 3600,
      max_head_age_seconds: 180,
      canonical_recheck_seconds: 600,
    })
    wrapper.unmount()
  })

  it('fills RFC3339 timestamps for all networks while preserving existing quote times', async () => {
    const existingTimestamp = '2026-12-23T10:00:00+08:00'
    const chains = ['bsc', 'ethereum', 'polygon', 'plasma', 'solana']
    getCryptoDepositConfig.mockResolvedValue({
      data: {
        enabled: false,
        encryption_configured: true,
        networks: chains.map((chain, index) => ({
          ...config.networks[0],
          chain,
          enabled: false,
          rate_updated_at: index === 0 ? existingTimestamp : '',
        })),
      },
    })
    const wrapper = mount(CryptoDepositAdminSettings)
    await flushPromises()

    const timestamps = wrapper.findAll('input[placeholder="YYYY-MM-DDTHH:mm:ss+08:00"]')
      .map((input) => (input.element as HTMLInputElement).value)
    expect(timestamps).toHaveLength(5)
    expect(timestamps[0]).toBe(existingTimestamp)
    for (const timestamp of timestamps.slice(1)) {
      expect(timestamp).toMatch(/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d+)?Z$/)
    }
    expect(wrapper.find('[data-testid="crypto-deposit-unsaved"]').exists()).toBe(true)
    wrapper.unmount()
  })

  it('requires a TOTP and sends explicit positive sweep limits for an EVM chain', async () => {
    getCryptoDepositConfig.mockResolvedValue({ data: config })
    getCryptoWalletStatus.mockResolvedValue({ data: { configured: true, deposit_configured: true, hot_configured: true, hot_evm_address: '0xhot', hot_solana_address: 'hotSol', gas_configured: true, sweep_ready: true, derivation: 'EVM BIP44' } })
    updateCryptoSweepConfig.mockImplementation(async (value) => ({ data: value }))
    const wrapper = mount(CryptoDepositAdminSettings)
    await flushPromises()

    const sweepSwitches = wrapper.find('[data-testid="crypto-sweep-config"]').findAll('[role="switch"]')
    await sweepSwitches[0].trigger('click')
    await sweepSwitches[1].trigger('click')
    const target = '0x' + '1'.repeat(40)
    const destination = wrapper.get('[data-testid="crypto-destination-bsc"]')
    expect((destination.element as HTMLInputElement).value).toBe('')
    await destination.setValue(target)
    const confirm = wrapper.get('[data-testid="crypto-confirm-bsc"]')
    await confirm.setValue('0x' + '2'.repeat(40))
    await wrapper.get('[data-testid="crypto-sweep-code"]').setValue('123456')
    expect(wrapper.get('[data-testid="crypto-sweep-save"]').attributes('disabled')).toBeDefined()
    await confirm.setValue(target)
    expect(wrapper.get('[data-testid="crypto-sweep-save"]').attributes('disabled')).toBeDefined()
    await wrapper.get('[data-testid="crypto-ack"]').setValue(true)
    expect((wrapper.get('[data-testid="crypto-global-min"]').element as HTMLInputElement).value).toBe('1000')
    await wrapper.get('[data-testid="crypto-global-min"]').setValue('500')
    const sweepInputs = wrapper.find('[data-testid="crypto-sweep-config"]').findAll('input:not([autocomplete="off"])')
    expect((wrapper.get('[data-testid="crypto-gas-advanced"]').element as HTMLDetailsElement).open).toBe(false)
    expect((sweepInputs[1].element as HTMLInputElement).value).toBe('2000000000000000')
    expect((sweepInputs[2].element as HTMLInputElement).value).toBe('0')
    expect(updateCryptoSweepConfig).not.toHaveBeenCalled()
    await sweepInputs[0].setValue('1000000000000000')
    await sweepInputs[1].setValue('10000000000000000')
    await sweepInputs[2].setValue('1')
    await sweepInputs[3].setValue('10000000000000000')
    await sweepInputs[4].setValue('1')
    await sweepInputs[5].setValue('100')
    expect((sweepInputs[6].element as HTMLInputElement).value).toBe('3')
    await sweepInputs[6].setValue('4.5')
    await sweepInputs[7].setValue('123456')
    await wrapper.find('[data-testid="crypto-sweep-config"]').findAll('button').find((button) => button.text().includes('cryptoDeposit.sweepSave'))!.trigger('click')
    await flushPromises()

    expect(updateCryptoSweepConfig).toHaveBeenCalledOnce()
    expect(updateCryptoSweepConfig.mock.calls[0][0]).toMatchObject({
      global_min_usd: '500',
      enabled: true,
      networks: expect.arrayContaining([expect.objectContaining({
        chain: 'bsc', enabled: true, destination: target, confirm_destination: target, max_gas_fee_wei: '1000000000000000',
        gas_top_up_wei: '10000000000000000', daily_gas_top_up_count: 1,
        daily_gas_top_up_wei: '10000000000000000', daily_sweep_count: 1, daily_sweep_amount_cny: '100',
        sweep_min_per_address: '4.5',
      })]),
    })
    expect(updateCryptoSweepConfig.mock.calls[0][1]).toBe('123456')
    wrapper.unmount()
  })

  it('preserves a legacy pin, clears the confirmation on edit and drops disabled drafts', async () => {
    const target = '0x' + '1'.repeat(40)
    const saved = { enabled: true, networks: [{ chain: 'bsc', enabled: true, approved_target: target }] }
    getCryptoDepositConfig.mockResolvedValue({ data: config })
    getCryptoWalletStatus.mockResolvedValue({ data: { configured: true, hot_evm_address: target } })
    getCryptoSweepConfig.mockResolvedValue({ data: saved })
    updateCryptoSweepConfig.mockResolvedValue({ data: { enabled: false, networks: [{ ...saved.networks[0], enabled: false }] } })
    const wrapper = mount(CryptoDepositAdminSettings)
    await flushPromises()
    const dest = wrapper.get('[data-testid="crypto-destination-bsc"]')
    expect((dest.element as HTMLInputElement).value).toBe(target)
    expect(wrapper.find('[data-testid="crypto-confirm-bsc"]').exists()).toBe(false)
    await dest.setValue('0x' + '2'.repeat(40))
    const confirm = wrapper.get('[data-testid="crypto-confirm-bsc"]')
    await confirm.setValue('0x' + '2'.repeat(40))
    const code = wrapper.get('[data-testid="crypto-sweep-code"]')
    await code.setValue('123456')
    await dest.setValue('0x' + '3'.repeat(40))
    expect((confirm.element as HTMLInputElement).value).toBe('')
    expect((code.element as HTMLInputElement).value).toBe('')
    await wrapper.get('[data-testid="crypto-sweep-enabled"]').trigger('click')
    await code.setValue('123456')
    await wrapper.get('[data-testid="crypto-sweep-save"]').trigger('click')
    await flushPromises()
    expect(updateCryptoSweepConfig.mock.calls[0][0].networks[0]).toMatchObject({
      enabled: false, approved_target: target, destination: undefined, confirm_destination: undefined,
    })
    wrapper.unmount()
  })

  it('requires fresh codes for original receipt reconciliation and checkpoint resumption', async () => {
    getCryptoDepositConfig.mockResolvedValue({ data: config })
    getCryptoRecovery.mockResolvedValue({ data: [{ kind: 'scan', chain: 'solana', address: 'owner', from: 5, through: 9 }] })
    getCryptoSweepJobs.mockResolvedValue({
      data: [{
        sweep_tx_hash: 'original',
        id: 9, chain: 'ethereum', source_address: '0xsource', destination_address: '0xhot',
        asset: 'USDT', amount: '10', status: 'review', review_reason: 'sweep_reorg_requires_manual_review',
        created_at: '2026-12-24T00:00:00Z', updated_at: '2026-12-24T00:00:00Z',
      }],
    })
    const wrapper = mount(CryptoDepositAdminSettings)
    await flushPromises()

    expect(wrapper.find('[data-testid="crypto-sweep-review"]').text()).toContain('sweep_reorg_requires_manual_review')
    const refresh = wrapper.find('[data-testid="crypto-sweep-review"]').findAll('button')[0]
    await refresh.trigger('click')
    await flushPromises()
    expect(getCryptoSweepJobs).toHaveBeenCalledTimes(2)
    const code = wrapper.get('[data-testid="crypto-recovery-code"]')
    const actions = wrapper.get('[data-testid="crypto-sweep-review"]').findAll('button')
    expect(actions[2].attributes('disabled')).toBeDefined()
    await code.setValue('123456')
    await actions[2].trigger('click')
    await flushPromises()
    expect(resumeCryptoRecovery).toHaveBeenCalledWith({ kind: 'sweep', id: 9, chain: 'ethereum' }, '123456')
    expect((code.element as HTMLInputElement).value).toBe('')
    await code.setValue('654321')
    await actions[1].trigger('click')
    await flushPromises()
    expect(resumeCryptoRecovery).toHaveBeenCalledWith({ kind: 'scan', chain: 'solana', address: 'owner' }, '654321')
    wrapper.unmount()
  })

  it('keeps Solana recipients case-sensitive and separate from SPL fee payers', async () => {
    getCryptoDepositConfig.mockResolvedValue({ data: config })
    getCryptoWalletStatus.mockResolvedValue({ data: { configured: true, deposit_configured: true, hot_configured: true, hot_evm_address: '0xhot', hot_solana_address: 'hotSol', gas_configured: true, sweep_ready: false, derivation: 'HD index 0' } })
    updateCryptoSweepConfig.mockImplementation(async (value) => ({ data: value }))
    const wrapper = mount(CryptoDepositAdminSettings)
    await flushPromises()

    const switches = wrapper.find('[data-testid="crypto-sweep-config"]').findAll('[role="switch"]')
    await switches[0].trigger('click')
    await switches[5].trigger('click')
    const target = 'Ab' + '2'.repeat(40)
    await wrapper.get('[data-testid="crypto-destination-solana"]').setValue(target)
    await wrapper.get('[data-testid="crypto-confirm-solana"]').setValue(target.toLowerCase())
    await wrapper.get('[data-testid="crypto-sweep-code"]').setValue('123456')
    expect(wrapper.get('[data-testid="crypto-sweep-save"]').attributes('disabled')).toBeDefined()
    await wrapper.get('[data-testid="crypto-confirm-solana"]').setValue(target)
    await wrapper.get('[data-testid="crypto-ack"]').setValue(true)
    const fields = wrapper.find('[data-testid="crypto-sweep-config"]').findAll('input:not([autocomplete="off"])')
    await fields[0].setValue('5000')
    await fields[1].setValue('3000000')
    await fields[2].setValue('10000')
    await fields[3].setValue('50000')
    await fields[4].setValue('6000000')
    await fields[5].setValue('3')
    await fields[6].setValue('200')
    expect((wrapper.get('[data-testid="crypto-sol-min"]').element as HTMLInputElement).value).toBe('1')
    await wrapper.get('[data-testid="crypto-sweep-code"]').setValue('123456')
    await wrapper.find('[data-testid="crypto-sweep-config"]').findAll('button').find((button) => button.text().includes('cryptoDeposit.sweepSave'))!.trigger('click')
    await flushPromises()

    expect(updateCryptoSweepConfig).toHaveBeenCalledOnce()
    expect(updateCryptoSweepConfig.mock.calls[0][0]).toMatchObject({
      enabled: true,
      networks: expect.arrayContaining([expect.objectContaining({
        chain: 'solana', enabled: true, destination: target, confirm_destination: target, max_fee_lamports: '5000', max_account_rent_lamports: '3000000',
        retain_lamports: '10000', daily_fee_lamports: '50000', daily_account_rent_lamports: '6000000',
        daily_sweep_count: 3, daily_sweep_amount_cny: '200',
      })]),
    })
    expect(wrapper.find('[data-testid="crypto-sweep-config"]').text()).toContain('hotSol')
    expect(updateCryptoSweepConfig.mock.calls[0][1]).toBe('123456')
    wrapper.unmount()
  })
})
