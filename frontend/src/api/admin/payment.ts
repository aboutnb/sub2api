/**
 * Admin Payment API endpoints
 * Handles payment management operations for administrators
 */

import { apiClient } from '../client'
import type {
  DashboardStats,
  PaymentOrder,
  PaymentChannel,
  SubscriptionPlan,
  ProviderInstance
} from '@/types/payment'
import type { BasePaginationResponse } from '@/types'

/** Admin-facing payment config returned by GET /admin/payment/config */
export interface AdminPaymentConfig {
  enabled: boolean
  min_amount: number
  max_amount: number
  daily_limit: number
  order_timeout_minutes: number
  max_pending_orders: number
  enabled_payment_types: string[]
  balance_disabled: boolean
  balance_recharge_multiplier: number
  subscription_usd_to_cny_rate: number
  subscription_fee_enabled: boolean
  recharge_fee_rate: number
  load_balance_strategy: string
  product_name_prefix: string
  product_name_suffix: string
  help_image_url: string
  help_text: string
}

/** Fields accepted by PUT /admin/payment/config (all optional via pointer semantics) */
export interface UpdatePaymentConfigRequest {
  enabled?: boolean
  min_amount?: number
  max_amount?: number
  daily_limit?: number
  order_timeout_minutes?: number
  max_pending_orders?: number
  enabled_payment_types?: string[]
  balance_disabled?: boolean
  balance_recharge_multiplier?: number
  subscription_usd_to_cny_rate?: number
  subscription_fee_enabled?: boolean
  recharge_fee_rate?: number
  load_balance_strategy?: string
  product_name_prefix?: string
  product_name_suffix?: string
  help_image_url?: string
  help_text?: string
}

export interface CryptoDepositAdminAsset {
  symbol: string
  contract: string
  decimals: number
  native: boolean
  rate_cny: string
}

export interface CryptoDepositAdminNetwork {
  shared_enabled?: boolean
  shared_address?: string
  confirm_shared?: string
  credit_min_amount?: string
  credit_max_amount?: string
  chain: string
  enabled: boolean
  rpc_url?: string
  rpc_url_configured: boolean
  clear_rpc_url?: boolean
  rpc_backups?: string[]
  rpc_backup_count?: number
  clear_rpc_backups?: boolean
  rpc_dual?: boolean
  rate_mode?: 'manual' | 'c2c'
  chain_id?: number
  confirmations: number
  addresses: string[] | null
  assets: CryptoDepositAdminAsset[] | null
  rate_source: string
  rate_updated_at: string
  rate_max_age_seconds: number
  max_head_age_seconds: number
  canonical_recheck_seconds: number
  provisional_credit: boolean
}

export interface CryptoDepositAdminConfig {
  enabled: boolean
  encryption_configured: boolean
  networks: CryptoDepositAdminNetwork[] | null
}

export interface CryptoWalletAdminStatus {
  /** Server policy for new EVM addresses, not an on-chain verification result. */
  evm_address_policy?: {
    mode: 'hd' | 'forwarder' | 'invalid'
    hub_version?: 1 | 2
    hub_address?: string
    auto_rotate: boolean
    historical_hub_count: number
  }
  configured: boolean
  deposit_configured: boolean
  hot_configured: boolean
  hot_evm_address: string
  operator_evm_address?: string
  hot_solana_address: string
  /** Response alias retained for clients from the first local HD-vault version. */
  gas_configured: boolean
  sweep_ready: boolean
  derivation: string
}

export interface CryptoSweepAdminNetwork {
  chain: 'bsc' | 'ethereum' | 'polygon' | 'plasma' | 'solana'
  enabled: boolean
  destination?: string
  confirm_destination?: string
  approved_target?: string
  approved_at?: string
  approved_by?: number
  sweep_min_per_address?: string
  max_gas_fee_wei: string
  gas_top_up_wei: string
  daily_gas_top_up_count: number
  daily_gas_top_up_wei: string
  max_fee_lamports: string
  max_account_rent_lamports: string
  retain_lamports: string
  daily_fee_lamports: string
  daily_account_rent_lamports: string
  daily_sweep_count: number
  daily_sweep_amount_cny: string
}

export interface CryptoSweepAdminConfig {
  global_min_usd?: string
  enabled: boolean
  networks: CryptoSweepAdminNetwork[] | null
}

export interface CryptoRecoveryItem {
  chain: string
  kind: 'scan' | 'replay' | 'rpc' | 'backlog' | 'alert'
  address: string
  reason: string
  from: number
  through: number
  count: number
  updated_at: string
}

export interface CryptoSweepAdminJob {
  id: number
  chain: string
  source_address: string
  destination_address: string
  asset: string
  amount: string
  status: string
  gas_tx_hash?: string
  sweep_tx_hash?: string
  review_reason?: string
  last_error?: string
  created_at: string
  updated_at: string
}

export interface RefundResult {
  success: boolean
  warning?: string
  require_force?: boolean
  balance_deducted?: number
  subscription_days_deducted?: number
}

export const adminPaymentAPI = {
  // ==================== Config ====================

  /** Get payment configuration (admin view) */
  getConfig() {
    return apiClient.get<AdminPaymentConfig>('/admin/payment/config')
  },

  /** Update payment configuration */
  updateConfig(data: UpdatePaymentConfigRequest) {
    return apiClient.put('/admin/payment/config', data)
  },

  getCryptoDepositConfig() {
    return apiClient.get<CryptoDepositAdminConfig>('/admin/payment/crypto-deposit')
  },

  updateCryptoDepositConfig(data: CryptoDepositAdminConfig, totpCode: string) {
    return apiClient.put<CryptoDepositAdminConfig>('/admin/payment/crypto-deposit', { ...data, totp_code: totpCode })
  },

  getCryptoWalletStatus() {
    return apiClient.get<CryptoWalletAdminStatus>('/admin/payment/crypto-deposit/wallet')
  },

  initializeCryptoWallet(data: { deposit_mnemonic: string; hot_mnemonic: string; totp_code: string }) {
    return apiClient.post<CryptoWalletAdminStatus>('/admin/payment/crypto-deposit/wallet/initialize', data)
  },

  getCryptoSweepConfig() {
    return apiClient.get<CryptoSweepAdminConfig>('/admin/payment/crypto-deposit/sweep')
  },

  updateCryptoSweepConfig(config: CryptoSweepAdminConfig, totpCode: string, acknowledged = false) {
    return apiClient.put<CryptoSweepAdminConfig>('/admin/payment/crypto-deposit/sweep', {
      acknowledge_destination: acknowledged,
      config,
      totp_code: totpCode,
    })
  },

  getCryptoRecovery() {
    return apiClient.get<CryptoRecoveryItem[]>('/admin/payment/crypto-deposit/recovery')
  },

  resumeCryptoRecovery(data: { kind: 'sweep' | 'scan' | 'replay'; id?: number; address?: string; chain: string }, code: string) {
    return apiClient.post('/admin/payment/crypto-deposit/recovery', { ...data, totp_code: code })
  },

  getCryptoSweepJobs(params?: { chain?: string; status?: string; limit?: number }) {
    return apiClient.get<CryptoSweepAdminJob[]>('/admin/payment/crypto-deposit/sweeps', { params })
  },

  // ==================== Dashboard ====================

  /** Get payment dashboard statistics */
  getDashboard(days?: number) {
    return apiClient.get<DashboardStats>('/admin/payment/dashboard', {
      params: days ? { days } : undefined
    })
  },

  // ==================== Orders ====================

  /** Get all orders (paginated, with filters) */
  getOrders(params?: {
    page?: number
    page_size?: number
    status?: string
    payment_type?: string
    user_id?: number
    keyword?: string
    start_date?: string
    end_date?: string
    order_type?: string
  }) {
    return apiClient.get<BasePaginationResponse<PaymentOrder>>('/admin/payment/orders', { params })
  },

  /** Get a specific order by ID */
  getOrder(id: number) {
    return apiClient.get<PaymentOrder>(`/admin/payment/orders/${id}`)
  },

  /** Cancel an order (admin) */
  cancelOrder(id: number) {
    return apiClient.post(`/admin/payment/orders/${id}/cancel`)
  },

  /** Retry recharge for a failed order */
  retryRecharge(id: number) {
    return apiClient.post(`/admin/payment/orders/${id}/retry`)
  },

  /** Process a refund */
  refundOrder(id: number, data: { amount: number; reason: string; deduct_balance?: boolean; force?: boolean }) {
    return apiClient.post<RefundResult>(`/admin/payment/orders/${id}/refund`, data)
  },

  /** Query and finalize a pending refund */
  queryRefund(id: number) {
    return apiClient.post<RefundResult>(`/admin/payment/orders/${id}/refund/query`)
  },

  // ==================== Channels ====================

  /** Get all payment channels */
  getChannels() {
    return apiClient.get<PaymentChannel[]>('/admin/payment/channels')
  },

  /** Create a payment channel */
  createChannel(data: Partial<PaymentChannel>) {
    return apiClient.post<PaymentChannel>('/admin/payment/channels', data)
  },

  /** Update a payment channel */
  updateChannel(id: number, data: Partial<PaymentChannel>) {
    return apiClient.put<PaymentChannel>(`/admin/payment/channels/${id}`, data)
  },

  /** Delete a payment channel */
  deleteChannel(id: number) {
    return apiClient.delete(`/admin/payment/channels/${id}`)
  },

  // ==================== Subscription Plans ====================

  /** Get all subscription plans */
  getPlans() {
    return apiClient.get<SubscriptionPlan[]>('/admin/payment/plans')
  },

  /** Create a subscription plan */
  createPlan(data: Record<string, unknown>) {
    return apiClient.post<SubscriptionPlan>('/admin/payment/plans', data)
  },

  /** Update a subscription plan */
  updatePlan(id: number, data: Record<string, unknown>) {
    return apiClient.put<SubscriptionPlan>(`/admin/payment/plans/${id}`, data)
  },

  /** Delete a subscription plan */
  deletePlan(id: number) {
    return apiClient.delete(`/admin/payment/plans/${id}`)
  },

  // ==================== Provider Instances ====================

  /** Get all provider instances */
  getProviders() {
    return apiClient.get<ProviderInstance[]>('/admin/payment/providers')
  },

  /** Create a provider instance */
  createProvider(data: Partial<ProviderInstance>) {
    return apiClient.post<ProviderInstance>('/admin/payment/providers', data)
  },

  /** Update a provider instance */
  updateProvider(id: number, data: Partial<ProviderInstance>) {
    return apiClient.put<ProviderInstance>(`/admin/payment/providers/${id}`, data)
  },

  /** Delete a provider instance */
  deleteProvider(id: number) {
    return apiClient.delete(`/admin/payment/providers/${id}`)
  }
}

export default adminPaymentAPI
