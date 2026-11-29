import { apiClient } from '@/api/client'

export interface QQTransferRequest { token: string; to_email: string; amount: string; fee: string; net_amount: string; expires_at: string }
export interface QQTransferReceipt { to_email: string; amount: string; fee: string; net_amount: string; created_at: string }

export const qqCommunityAPI = {
  async bindCode() { return (await apiClient.post<{code:string}>('/user/qq-community/bind-code')).data },
  async confirmBinding(code:string) { await apiClient.post('/user/qq-community/binding/confirm',{code}) },
  async reviewPending() { return (await apiClient.post<QQTransferRequest | null>('/user/qq-community/transfers/review')).data },
  async createTransfer(input: { to_email: string; amount: string }) {
    return (await apiClient.post<QQTransferRequest>('/user/qq-community/transfers', input)).data
  },
  async confirmTransfer(token: string) {
    return (await apiClient.post<QQTransferReceipt>('/user/qq-community/transfers/confirm', {token})).data
  },
}
