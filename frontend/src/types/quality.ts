export interface QualityJudgeConfig {
  kind?: 'llm' | 'jev'
  group_id: number
  model_id: string
  prompt: string
}
export interface QualityJudgment {
  kind?: 'llm' | 'jev'
  rules_version?: string
  latency_ms?: number
  verdict: 'correct' | 'incorrect' | 'unknown'
  reason: string
  account_id?: number
  group_id?: number
  model_id?: string
}
// 「降智开 BPS」规则：何时开（连续降智次数 / 用量百分比，0 = 不按该条件）和开成什么样（与账号 BPS 选项一一对应）。
export interface QualityBPSPolicy {
  failure_threshold: number
  usage_percent: number
  require_all: boolean
  all_models: boolean
  models: string[]
  omit_unsupported_tools: boolean
  ignore_encrypted_content: boolean
  web_search?: boolean
  web_search_auto?: boolean
  auto_disable_on_403: boolean
  auto_recover_on_403?: boolean
  recovery_interval_minutes?: number
  auto_move_on_403: boolean
  target_group_id: number
  session_proxy: boolean
  proxy_source: 'mihomo' | 'ip_pool' | ''
  cache_creation_as_input: boolean
  // 规则开了 auto_restore 时：连续满血几轮才关 BPS；按用量开启时用量仍高是否先不关。
  pass_threshold: number
  hold_on_usage: boolean
}
export interface QualityPolicy {
  trigger_on_upstream_5xx?: boolean
  // OAuth quality rules only: 0 or missing disables automatic rule cleanup.
  oauth_401_max_rounds?: number
  admission?: import('@/utils/openaiTwoFAAdmission').OpenAITwoFAAdmissionConfig
  judge?: QualityJudgeConfig
  expected_answer: string
  action: 'openai_two_fa_admission' | 'isolate_models' | 'remove_groups' | 'remove_models' | 'disable_scheduling' | 'enable_bps' | 'observe_only'
  remove_group_ids: number[]
  remove_models?: string[]
  recovery_concurrency?: number
  retest_rest_minutes?: number
  auto_restore: boolean
  bps?: QualityBPSPolicy
}

export interface QualityRestoreDiagnostic {
  reason: string
  disposition: 'manual_required' | 'external_membership_present'
  scope: string
  ownership_retained: boolean
  groups?: { group_id: number; group_exists: boolean; membership_present: boolean }[]
  models?: string[]
  changed_fields?: string[]
  account_status?: string
  schedulable?: boolean
  account_version?: string
  owned_account_version?: string
  expected_concurrency?: number
  current_concurrency?: number
}

export interface PelicanQuestion {
  id: string
  version: string
  round_id: string
  source: string
  prompt: string
  criteria: string[]
}

export interface PelicanTestConfig {
  prompt_mode?: 'custom' | 'random'
  pelican_question?: PelicanQuestion
  actual_prompt?: string
  // Optional display name, persisted with the rule's editable configuration.
  rule_name?: string
  quality_restore_diagnostic?: QualityRestoreDiagnostic
  quality_model_outcomes?: Record<string, 'passed' | 'failed' | 'inconclusive' | 'skipped'>
  quality_model_actions?: Record<string, string>
  trigger_source?: string
  quality?: QualityPolicy
  question_kind?: 'candy' | 'pelican' | 'state_probe' | 'random_reasoning'
  // Result-only identity of a runtime-generated question.
  random_question?: { id: string; family: 'paths' | 'weighted_xor'; version: string }
  quality_batch?: {
    route: string
    mapped_model: string
    id: string
    started_at: string
    start_deadline: string
    closes_at: string
    comparison_key: string
    decision: string
    peer_accounts: number
    peer_passed: number
    peer_failed: number
    peer_inconclusive: number
  }
  test_channel?: 'account' | 'bps'
  prompt: string
  reasoning_effort: string
  parallel_count: number
  model_id?: string
  model_ids?: string[]
}
