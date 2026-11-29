import { apiClient } from '../client'
import type { CodexHarvestRuntime } from './codexHarvest'

export interface CodexHarvestFlowTicket {
  transport?: string
  gateway?: string
  edge_ip?: string
  model: string
  length?: number
  ready: boolean
  remaining_seconds: number
  blocked: boolean
  expires_at?: string
  standby_expires_at?: string
  standby?: boolean
  cookie_count?: number
  cookie_expires_at?: string
  probe?: {
    result?: string
    http_status?: number
    checked_at?: string
    next_probe_at?: string
  }
}

export interface CodexHarvestFlowAccount {
  coverage?: {
    started_at: string
    updated_at: string
    ready_seconds: number
    missing_seconds: number
    percent: number | null
  }
  id: number
  name: string
  status: string
  schedulable: boolean
  skip_harvest?: boolean
  harvest_selected?: boolean
  in_scope?: boolean
  availability?: string
  recover_at?: string
  tickets: CodexHarvestFlowTicket[]
  ready_count: number
  blocked_count: number
}

export interface CodexHarvestFlowStage {
  id: string
  status: 'ok' | 'warn' | 'fail' | 'idle' | string
  detail?: string
  at?: string
  node?: string
  model?: string
  http_status?: number
  length?: number
  blocks?: number
  expected_length?: number
  expected_blocks?: number
}

export interface CodexHarvestFlowEvent {
  id: string
  at: string
  stage: string
  kind: string
  account_id?: number
  account_name?: string
  model?: string
  node?: string
  http_status?: number
  length?: number
  blocks?: number
  expected_length?: number
  expected_blocks?: number
  accepted?: boolean
  standby?: boolean
  result?: string
  reason?: string
  detail?: string
}

export interface CodexHarvestCoverage {
  started_at?: string
  updated_at?: string
  account_count: number
  average_ready_seconds: number
  average_missing_seconds: number
  average_percent: number | null
  sample_interval_seconds: number
}

export interface CodexHarvestFlowSnapshot {
  coverage?: CodexHarvestCoverage
  generated_at: string
  harvest: {
    enabled: boolean
    fail_closed: boolean
    strategy: string
    scope_mode?: string
    scope_error?: boolean
    account_policy?: string
    group_ids?: number[]
    models: string[]
    target_length: number
    probe_interval_seconds: number
    cooldown_seconds: number
    max_probes_per_round: number
    refresh_before_seconds?: number
    harvest_proxy?: string
  }
  sidecar: {
    mode?: 'mihomo' | 'external' | 'unconfigured'
    reachable: boolean
    source?: string
    controller?: string
    group?: string
    type?: string
    now?: string
    all_count?: number
    error?: string
    observed_at?: string
  }
  stages: CodexHarvestFlowStage[]
  accounts: CodexHarvestFlowAccount[]
  counts: {
    probe_hit: number
    probe_miss: number
    ticket_accept: number
    ticket_reject: number
    select_ok: number
    select_skip: number
    select_fail: number
    tickets_ready: number
    tickets_blocked: number
  }
  events: CodexHarvestFlowEvent[]
  runtime?: CodexHarvestRuntime
}

export async function getCodexHarvestFlow(): Promise<CodexHarvestFlowSnapshot> {
  const { data } = await apiClient.get<CodexHarvestFlowSnapshot>('/admin/accounts/codex-harvest-flow')
  return data
}

export async function updateCodexSkipHarvest(id: number, skipHarvest: boolean): Promise<{ account_id: number; skip_harvest: boolean }> {
  const { data } = await apiClient.put<{ account_id: number; skip_harvest: boolean }>(`/admin/accounts/${id}/codex-skip-harvest`, {
    skip_harvest: skipHarvest
  })
  return data
}
