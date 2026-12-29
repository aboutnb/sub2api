import { apiClient } from '@/api/client'

export interface QQCommunityConfig {
  app_id: string
  enabled: boolean
  allowed_group_ids: string[]
  secret_configured: boolean
  managed_by_bot: boolean
}

export interface QQCommunityGroupSettings {
  app_id: string
  group_id: string
  checkin_enabled: boolean
  checkin_amount: string
  activity_messages: number
  activity_amount: string
  updated_at?: string
}

export const qqCommunityAdminAPI = {
  async history(appId: string, groupId: string) {
    return (await apiClient.get<{ kind: string; member: string; amount: string; at: string }[]>('/admin/qq-community/groups/history', { params: { app_id: appId, group_id: groupId } })).data
  },
  async getConfig() {
    return (await apiClient.get<QQCommunityConfig>('/admin/qq-community/app')).data
  },
  async saveConfig(input: { app_id: string; app_secret: string; enabled: boolean; allowed_group_ids: string[] }) {
    return (await apiClient.put<QQCommunityConfig>('/admin/qq-community/app', input)).data
  },
  async getGroupSettings(appId: string, groupId: string) {
    return (await apiClient.get<QQCommunityGroupSettings>('/admin/qq-community/groups/settings', { params: { app_id: appId, group_id: groupId } })).data
  },
  async saveGroupSettings(input: QQCommunityGroupSettings) {
    return (await apiClient.put<QQCommunityGroupSettings>('/admin/qq-community/groups/settings', input)).data
  },
}
