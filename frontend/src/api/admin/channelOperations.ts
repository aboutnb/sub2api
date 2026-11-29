import { apiClient } from '@/api/client'

export interface Upstream { id: number; name: string; members: number }
export interface Section<T> { status: 'ready' | 'unavailable'; data: T | null; error: string | null }
export interface QualityRound { id: number; account_id: number; plan_id: number; measured_model: string | null; observed_at: string; probes: number; passed_probes: number; expected: number | null; outcome: 'passed' | 'degraded' | 'inconclusive'; round_complete: boolean; round_probes: number; round_expected: number | null; actions: Array<string | null> }
export interface Quality { source: string; scope: string; summary: { rounds: number; passed: number; degraded: number; inconclusive: number; latest_sample_at: string | null }; rows: QualityRound[]; has_more: boolean }
export interface ErrorLogs { source: string; scope: string; records: number; upstream_5xx: number; latest_sample_at: string | null; rows: Array<{ error_type: string; error_phase: string; status_code: number; records: number }>; bucket_total: number; error_rate: null }
export interface Account { id: number; name: string; platform: string; status: string; schedulable: boolean; concurrency: number; upstream_id: number; eligible: boolean; requests_24h: number; ttft_samples_24h: number; ttft_p50_ms: number | null; ttft_p90_ms: number | null; ttft_p95_ms: number | null }
export interface Catalog {
  models?: { public: string; recorded: string; upstream: string; requests: number; samples: number; p50: number | null; p90: number | null; p95: number | null }[]
  revision: number; upstreams: Upstream[]; accounts: Account[]; total: number
  metrics: { requests: number; stream_samples: number; p50_ms: number | null; p90_ms: number | null; p95_ms: number | null; probes: number; passed: number; error_records: number }
}
export interface Mutation { action: 'create_upstream' | 'update_upstream' | 'delete_upstream' | 'assign' | 'detach'; revision: number; upstream_id?: number; account_id?: number; expected_upstream_id?: number; name?: string; confirm?: boolean }

export const channelOperationsAPI = {
  async catalog(channelId: number, params: { search: string; page: number; page_size: number }) {
    return (await apiClient.get<Catalog>(`/admin/channels/${channelId}/operations`, { params })).data
  },
  async mutate(channelId: number, input: Mutation) {
    return (await apiClient.post<{ revision: number }>(`/admin/channels/${channelId}/operations`, input)).data
  },
}
