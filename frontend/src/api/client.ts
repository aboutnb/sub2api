/**
 * Axios HTTP Client Configuration
 * Base client with interceptors for authentication, token refresh, and error handling
 */

import axios, { AxiosInstance, AxiosError, InternalAxiosRequestConfig, AxiosResponse } from 'axios'
import type { ApiResponse } from '@/types'
import { getLocale } from '@/i18n'
import {
  ADMIN_UI_REQUEST_HEADER,
  USER_UI_REQUEST_HEADER,
  shouldMarkAdminUIRequest,
  shouldMarkUserUIRequest,
} from './adminUIRequest'
import { withPublicAccessHeader } from './publicAccess'
import { refreshAuthTokens } from './tokenRefresh'
import { getAPIBaseURL } from './url'
import { registrationFeatureDigest } from './registrationFeatures'
export { buildApiUrl, buildGatewayUrl } from './url'

// ==================== Axios Instance Configuration ====================

export const apiClient: AxiosInstance = axios.create({
  baseURL: getAPIBaseURL(),
  withCredentials: true,
  timeout: 30000,
  headers: {
    'Content-Type': 'application/json'
  }
})

// ==================== Registration Challenge ====================

type RegistrationChallengeAction =
  | 'register'
  | 'send_verify_code'
  | 'oauth_pending_send_verify_code'
  | 'oauth_pending_create_account'

interface RegistrationChallengeResponse {
  token: string
  issued_at: number
  expires_at: number
  min_elapsed_ms: number
  trap_field: string
  salt: string
  received_at?: number
}

interface RegistrationChallengeSubmission {
  token: string
  completed_at: number
  proof: string
  trap_field: string
  trap_value: string
}

const REGISTRATION_CHALLENGE_ENDPOINTS: Array<{
  suffix: string
  action: RegistrationChallengeAction
}> = [
  { suffix: '/auth/register', action: 'register' },
  { suffix: '/auth/send-verify-code', action: 'send_verify_code' },
  {
    suffix: '/auth/oauth/pending/send-verify-code',
    action: 'oauth_pending_send_verify_code'
  },
  {
    suffix: '/auth/oauth/pending/create-account',
    action: 'oauth_pending_create_account'
  }
]

let cachedRegistrationChallenge: RegistrationChallengeResponse | null = null
let pendingRegistrationChallenge: Promise<RegistrationChallengeResponse> | null = null

function getRegistrationChallengeAction(config: InternalAxiosRequestConfig): RegistrationChallengeAction | null {
  if (String(config.method || '').toLowerCase() !== 'post') return null
  const rawURL = String(config.url || '')
  if (!rawURL) return null
  let pathname = rawURL
  try {
    pathname = new URL(rawURL, 'https://sub2api.local').pathname
  } catch {
    pathname = rawURL.split('?')[0] || rawURL
  }
  const match = REGISTRATION_CHALLENGE_ENDPOINTS.find(endpoint => pathname.endsWith(endpoint.suffix))
  return match?.action || null
}

function isRegistrationChallengeFresh(challenge: RegistrationChallengeResponse | null): challenge is RegistrationChallengeResponse {
  if (!challenge?.received_at) return false
  const lifetime = challenge.expires_at - challenge.issued_at
  return lifetime > 30_000 && Date.now() - challenge.received_at < lifetime - 30_000
}

async function fetchRegistrationChallenge(): Promise<RegistrationChallengeResponse> {
  const features = await registrationFeatureDigest()
  if (isRegistrationChallengeFresh(cachedRegistrationChallenge)) {
    return cachedRegistrationChallenge
  }
  if (pendingRegistrationChallenge) {
    return pendingRegistrationChallenge
  }

  pendingRegistrationChallenge = axios
    .get<ApiResponse<RegistrationChallengeResponse>>('/auth/registration-challenge', {
      baseURL: getAPIBaseURL(),
      withCredentials: true,
      headers: withPublicAccessHeader({
        'Accept-Language': getLocale(),
        'X-Registration-Features': features
      })
    })
    .then(response => {
      const payload = response.data
      if (!payload || payload.code !== 0 || !payload.data?.token) {
        throw {
          reason: 'REGISTRATION_CHALLENGE_INIT_FAILED',
          message: payload?.message || '注册验证初始化失败，请刷新页面后重试。'
        }
      }
      cachedRegistrationChallenge = {
        ...payload.data,
        received_at: Date.now()
      }
      return cachedRegistrationChallenge
    })
    .catch(error => {
      if (error?.reason === 'REGISTRATION_CHALLENGE_INIT_FAILED') throw error
      throw {
        reason: 'REGISTRATION_CHALLENGE_INIT_FAILED',
        message: '注册验证初始化失败，请检查网络后重试。'
      }
    })
    .finally(() => {
      pendingRegistrationChallenge = null
    })

  return pendingRegistrationChallenge
}

function getRegistrationTrapValue(): string {
  if (typeof document === 'undefined') return ''
  const inputs = Array.from(document.querySelectorAll<HTMLInputElement>('[data-registration-trap]'))
  for (const input of inputs) {
    const value = input.value || ''
    if (value.trim()) return value
  }
  return ''
}

function normalizeChallengeEmail(email: unknown): string {
  return typeof email === 'string' ? email.trim().toLowerCase() : ''
}

function registrationChallengeProofSource(
  token: string,
  email: string,
  action: RegistrationChallengeAction,
  completedAt: number,
  trapField: string,
  salt: string
): string {
  return [token, email, action, String(completedAt), trapField, salt].join('\n')
}

async function sha256Hex(value: string): Promise<string> {
  if (typeof crypto === 'undefined' || !crypto.subtle) {
    throw new Error('Web Crypto is unavailable')
  }
  const encoded = new TextEncoder().encode(value)
  const digest = await crypto.subtle.digest('SHA-256', encoded)
  return Array.from(new Uint8Array(digest))
    .map(byte => byte.toString(16).padStart(2, '0'))
    .join('')
}

function fnv1a64Hex(value: string): string {
  let hash = 0xcbf29ce484222325n
  const prime = 0x100000001b3n
  const mask = 0xffffffffffffffffn
  for (let i = 0; i < value.length; i += 1) {
    hash ^= BigInt(value.charCodeAt(i))
    hash = (hash * prime) & mask
  }
  return `fnv1a:${hash.toString(16).padStart(16, '0')}`
}

async function buildRegistrationChallengeSubmission(
  challenge: RegistrationChallengeResponse,
  action: RegistrationChallengeAction,
  email: string
): Promise<RegistrationChallengeSubmission> {
  const receivedAt = challenge.received_at ?? Date.now()
  const waitMs = challenge.min_elapsed_ms - (Date.now() - receivedAt)
  if (waitMs > 0 && waitMs < 5_000) {
    await new Promise(resolve => setTimeout(resolve, waitMs))
  }

  // Anchor client elapsed time to the server timestamp so incorrect device clocks
  // do not invalidate otherwise legitimate registration requests.
  const completedAt = challenge.issued_at + Math.max(0, Date.now() - receivedAt)
  const proofSource = registrationChallengeProofSource(
    challenge.token,
    email,
    action,
    completedAt,
    challenge.trap_field,
    challenge.salt
  )

  let proof: string
  try {
    proof = await sha256Hex(proofSource)
  } catch {
    proof = fnv1a64Hex(proofSource)
  }

  return {
    token: challenge.token,
    completed_at: completedAt,
    proof,
    trap_field: challenge.trap_field,
    trap_value: getRegistrationTrapValue()
  }
}

function parseRequestBody(data: unknown): { body: Record<string, unknown>; stringify: boolean } | null {
  if (!data) return { body: {}, stringify: false }
  if (typeof data === 'string') {
    try {
      const parsed = JSON.parse(data)
      if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) {
        return { body: parsed as Record<string, unknown>, stringify: true }
      }
    } catch {
      return null
    }
    return null
  }
  if (typeof data === 'object' && !Array.isArray(data)) {
    return { body: data as Record<string, unknown>, stringify: false }
  }
  return null
}

async function attachRegistrationChallenge(config: InternalAxiosRequestConfig): Promise<void> {
  const action = getRegistrationChallengeAction(config)
  if (!action) return

  const parsed = parseRequestBody(config.data)
  if (!parsed) return
  if (parsed.body.registration_challenge) return

  config.headers.set('X-Registration-Features', await registrationFeatureDigest())
  const challenge = await fetchRegistrationChallenge()
  cachedRegistrationChallenge = null
  parsed.body.registration_challenge = await buildRegistrationChallengeSubmission(
    challenge,
    action,
    normalizeChallengeEmail(parsed.body.email)
  )
  config.data = parsed.stringify ? JSON.stringify(parsed.body) : parsed.body
}

function clearRegistrationChallengeSubmission(config: InternalAxiosRequestConfig): void {
  const parsed = parseRequestBody(config.data)
  if (!parsed) return
  delete parsed.body.registration_challenge
  config.data = parsed.stringify ? JSON.stringify(parsed.body) : parsed.body
}

// ==================== Request Interceptor ====================

// Get user's timezone
const getUserTimezone = (): string => {
  try {
    return Intl.DateTimeFormat().resolvedOptions().timeZone
  } catch {
    return 'UTC'
  }
}

apiClient.interceptors.request.use(
  async (config: InternalAxiosRequestConfig) => {
    // Attach token from localStorage
    const token = localStorage.getItem('auth_token')
    if (token && config.headers) {
      config.headers.Authorization = `Bearer ${token}`
    }

    // Attach locale for backend translations
    if (config.headers) {
      config.headers['Accept-Language'] = getLocale()
      for (const [name, value] of Object.entries(withPublicAccessHeader())) {
        config.headers[name] = value
      }
    }

    // Attach timezone for all GET requests (backend may use it for default date ranges)
    if (config.method === 'get') {
      if (!config.params) {
        config.params = {}
      }
      config.params.timezone = getUserTimezone()
    }

    await attachRegistrationChallenge(config)

    if (config.headers) {
      const requestURL = String(config.url || '')
      if (shouldMarkAdminUIRequest(requestURL)) {
        config.headers[ADMIN_UI_REQUEST_HEADER] = '1'
      }
      if (shouldMarkUserUIRequest(requestURL)) {
        config.headers[USER_UI_REQUEST_HEADER] = '1'
      }
    }

    return config
  },
  (error) => {
    return Promise.reject(error)
  }
)

// ==================== Response Interceptor ====================

// Retry-After 只接受整数秒；跨域部署未暴露该头或为 HTTP-date 形式时返回 undefined。
const parseRetryAfterSeconds = (headers: unknown): number | undefined => {
  const raw = (headers as Record<string, unknown> | undefined)?.['retry-after']
  if (typeof raw !== 'string' || !/^\d+$/.test(raw.trim())) return undefined
  return Number(raw.trim())
}

apiClient.interceptors.response.use(
  (response: AxiosResponse) => {
    // Unwrap standard API response format { code, message, data }
    const apiResponse = response.data as ApiResponse<unknown>
    if (apiResponse && typeof apiResponse === 'object' && 'code' in apiResponse) {
      if (apiResponse.code === 0) {
        // Success - return the data portion
        response.data = apiResponse.data
      } else {
        // API error
        const resp = apiResponse as unknown as Record<string, unknown>
        return Promise.reject({
          status: response.status,
          code: apiResponse.code,
          message: apiResponse.message || 'Unknown error',
          reason: resp.reason,
          metadata: resp.metadata,
        })
      }
    }
    return response
  },
  async (error: AxiosError<ApiResponse<unknown>>) => {
    // Request cancellation: keep the original axios cancellation error so callers can ignore it.
    // Otherwise we'd misclassify it as a generic "network error".
    if (error.code === 'ERR_CANCELED' || axios.isCancel(error)) {
      return Promise.reject(error)
    }

    const originalRequest = error.config as InternalAxiosRequestConfig & {
      _retry?: boolean
      _registrationChallengeRetry?: boolean
    }

    // Handle common errors
    if (error.response) {
      const { status, data } = error.response
      const url = String(error.config?.url || '')

      // Validate `data` shape to avoid HTML error pages breaking our error handling.
      const apiData = (typeof data === 'object' && data !== null ? data : {}) as Record<string, any>

      const registrationAction = getRegistrationChallengeAction(originalRequest)
      const registrationChallengeRejected =
        apiData.reason === 'REGISTRATION_CHALLENGE_REQUIRED' ||
        apiData.reason === 'REGISTRATION_CHALLENGE_INVALID'
      if (
        status === 400 &&
        registrationAction &&
        registrationChallengeRejected &&
        !originalRequest._registrationChallengeRetry
      ) {
        originalRequest._registrationChallengeRetry = true
        cachedRegistrationChallenge = null
        clearRegistrationChallengeSubmission(originalRequest)
        return apiClient(originalRequest)
      }

      // Ops monitoring disabled: treat as feature-flagged 404, and proactively redirect away
      // from ops pages to avoid broken UI states.
      if (status === 404 && apiData.message === 'Ops monitoring is disabled') {
        try {
          localStorage.setItem('ops_monitoring_enabled_cached', 'false')
        } catch {
          // ignore localStorage failures
        }
        try {
          window.dispatchEvent(new CustomEvent('ops-monitoring-disabled'))
        } catch {
          // ignore event failures
        }

        if (window.location.pathname.startsWith('/admin/ops')) {
          window.location.href = '/admin/settings'
        }

        return Promise.reject({
          status,
          code: 'OPS_DISABLED',
          message: apiData.message || error.message,
          url
        })
      }

      if (status === 423 && apiData.code === 'ADMIN_COMPLIANCE_ACK_REQUIRED') {
        try {
          window.dispatchEvent(new CustomEvent('admin-compliance-required', {
            detail: apiData.metadata || {}
          }))
        } catch {
          // ignore event failures
        }

        return Promise.reject({
          status,
          code: apiData.code,
          message: apiData.message || error.message,
          metadata: apiData.metadata,
        })
      }

      // 401: Try to refresh the token if we have a refresh token
      // This handles TOKEN_EXPIRED, INVALID_TOKEN, TOKEN_REVOKED, etc.
      // The upstream account can lose authorization while the admin session is valid.
      const quotaAuthFailure = apiData.reason === 'OPENAI_QUOTA_UPSTREAM_ERROR' ||
        apiData.reason === 'OPENAI_QUOTA_RESET_UPSTREAM_ERROR'
      if (status === 401 && !quotaAuthFailure && !originalRequest._retry) {
        const refreshToken = localStorage.getItem('refresh_token')
        const isAuthEndpoint =
          url.includes('/auth/login') || url.includes('/auth/register') || url.includes('/auth/refresh')

        // If we have a refresh token and this is not an auth endpoint, try to refresh
        if (refreshToken && !isAuthEndpoint) {
          const refreshSessionUser = localStorage.getItem('auth_user')
          originalRequest._retry = true

          try {
            const headers = originalRequest.headers as Record<string, unknown> | undefined
            const authHeader = headers?.Authorization ?? headers?.authorization
            const failedAccessToken =
              typeof authHeader === 'string' && authHeader.startsWith('Bearer ')
                ? authHeader.slice('Bearer '.length)
                : null
            const tokens = await refreshAuthTokens({ failedAccessToken })

            // Retry the original request with the refreshed token
            if (originalRequest.headers) {
              originalRequest.headers.Authorization = `Bearer ${tokens.access_token}`
            }
            return apiClient(originalRequest)
          } catch (refreshError) {
            // A stale request must never destroy a session that was logged out or replaced while
            // its refresh was in flight (for example, when another tab signs in as another user).
            const sessionChanged =
              localStorage.getItem('refresh_token') !== refreshToken ||
              localStorage.getItem('auth_user') !== refreshSessionUser
            if (sessionChanged) {
              return Promise.reject({
                status: 401,
                code: 'AUTH_SESSION_CHANGED',
                message: 'Authentication session changed while refreshing.'
              })
            }

            if (axios.isAxiosError(refreshError)) {
              const refreshStatus = refreshError.response?.status ?? 0
              if (refreshStatus === 0 || refreshStatus === 429 || refreshStatus >= 500) {
                return Promise.reject({
                  status: refreshStatus,
                  code: 'TOKEN_REFRESH_UNAVAILABLE',
                  message: refreshError.response?.data?.message || refreshError.message
                })
              }
            }

            // Clear tokens and redirect to login
            localStorage.removeItem('auth_token')
            localStorage.removeItem('refresh_token')
            localStorage.removeItem('auth_user')
            localStorage.removeItem('token_expires_at')
            sessionStorage.setItem('auth_expired', '1')

            if (!window.location.pathname.includes('/login')) {
              window.location.href = '/login'
            }

            return Promise.reject({
              status: 401,
              code: 'TOKEN_REFRESH_FAILED',
              message: 'Session expired. Please log in again.'
            })
          }
        }

        // No refresh token or is auth endpoint - clear auth and redirect
        const hasToken = !!localStorage.getItem('auth_token')
        const headers = error.config?.headers as Record<string, unknown> | undefined
        const authHeader = headers?.Authorization ?? headers?.authorization
        const sentAuth =
          typeof authHeader === 'string'
            ? authHeader.trim() !== ''
            : Array.isArray(authHeader)
              ? authHeader.length > 0
              : !!authHeader

        localStorage.removeItem('auth_token')
        localStorage.removeItem('refresh_token')
        localStorage.removeItem('auth_user')
        localStorage.removeItem('token_expires_at')
        if ((hasToken || sentAuth) && !isAuthEndpoint) {
          sessionStorage.setItem('auth_expired', '1')
        }
        // Only redirect if not already on login page
        if (!window.location.pathname.includes('/login')) {
          window.location.href = '/login'
        }
      }

      // Return structured error
      return Promise.reject({
        status,
        code: apiData.code,
        reason: apiData.reason,
        error: apiData.error,
        message: apiData.message || apiData.detail || error.message,
        metadata: apiData.metadata,
        retry_after_seconds: parseRetryAfterSeconds(error.response.headers),
      })
    }

    // Network error
    return Promise.reject({
      status: 0,
      code: error.code || 'ERR_NETWORK',
      message: 'Network error. Please check your connection.'
    })
  }
)

export default apiClient
