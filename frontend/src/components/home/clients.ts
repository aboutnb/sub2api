import { clientEndpoints } from '@/utils/clientProtocol'
import { desktopClientFields, isDesktopClient } from '@/utils/desktopClients'
import { extendedClientFiles, isExtendedClient } from '@/utils/extendedClients'

// Shared by the two tracks and the configuration selector.
export const clientRows = [
  [
    { id: 'claude', name: 'Claude Code', logo: 'claudecode-color' },
    { id: 'codex', name: 'Codex', logo: 'codex-color' },
    { id: 'dsh', name: 'DeepSeek Harness', logo: 'deepseek-color' },
    { id: 'pi', name: 'pi', logo: 'pi' },
    { id: 'gemini', name: 'Gemini CLI', logo: 'geminicli-color' },
    { id: 'opencode', name: 'OpenCode', logo: 'opencode' },
    { id: 'desktop', name: 'Claude Desktop', logo: 'claudecode-color' },
  ],
  [
    { id: 'cursor', name: 'Cursor', logo: 'cursor' },
    { id: 'cline', name: 'Cline', logo: 'cline' },
    { id: 'roo-code', name: 'Roo Code', logo: 'roocode' },
    { id: 'cherry-studio', name: 'Cherry Studio', logo: 'cherrystudio-color' },
    { id: 'openclaw', name: 'OpenClaw', logo: 'openclaw-color' },
    { id: 'trae', name: 'TRAE', logo: 'trae-color' },
    { id: 'workbuddy', name: 'WorkBuddy', logo: 'workbuddy' },
  ],
] as const

export type HomeClient = typeof clientRows[number][number]
const key = 'YOUR_API_KEY'
const model = 'YOUR_MODEL_ID'

// Only a plain origin and optional API path may be interpolated into copyable commands.
export function publicEndpoint(configured?: string) {
  const url = configured?.trim()
  if (url && /^https?:\/\//i.test(url)) {
    try {
      const { origin, pathname, username, password, search, hash } = new URL(url)
      if (!username && !password && !search && !hash &&
        /^https?:\/\/[a-zA-Z0-9.:[\]_-]+$/.test(origin) && /^[/a-zA-Z0-9._~-]*$/.test(pathname)) {
        return origin + pathname
      }
    } catch {
      // Fall back to the current site, as in the key setup guide.
    }
  }
  return window.location.origin
}

export function connectionExample(id: HomeClient['id'], configured: string | undefined, windows: boolean) {
  const { root, openai } = clientEndpoints(publicEndpoint(configured))
  const shell = windows ? 'PowerShell' : 'macOS / Linux'
  const env = (name: string, value: string) => (windows ? '$env:' : 'export ') + name + '="' + value + '"'
  if (id === 'claude' || id === 'gemini') {
    const lines = id === 'claude'
      ? [env('ANTHROPIC_BASE_URL', root), env('ANTHROPIC_AUTH_TOKEN', key)]
      : [env('GOOGLE_GEMINI_BASE_URL', root), env('GEMINI_API_KEY', key), env('GEMINI_MODEL', model)]
    return { label: shell, content: lines.join('\n') }
  }
  if (id === 'codex') {
    return {
      label: windows ? '%USERPROFILE%\\.codex\\config.toml' : '~/.codex/config.toml',
      content: `model_provider = "aivoza"
model = "${model}"

[model_providers.aivoza]
name = "Aivoza"
base_url = "${openai}"
wire_api = "responses"
env_key = "AIVOZA_API_KEY"`,
      terminal: env('AIVOZA_API_KEY', key)
    }
  }
  if (id === 'opencode') {
    return {
      label: 'opencode.json',
      content: JSON.stringify({
        provider: {
          aivoza: {
            npm: '@ai-sdk/openai-compatible', name: 'Aivoza',
            options: { baseURL: openai, apiKey: key },
            models: { [model]: { name: model } }
          }
        }
      }, null, 2)
    }
  }
  // Desktop's gateway support is deployment-specific, not a CLI shell configuration.
  if (id === 'desktop') return { label: 'Anthropic Messages', content: root }
  const fields = isDesktopClient(id) ? desktopClientFields(id, root, key)
    : isExtendedClient(id) ? extendedClientFiles(id, 'openai', root, key) : []
  if (id === 'pi' || id === 'openclaw') return { label: fields[0].path, content: fields[0].content }
  return { label: '', content: fields.map(f => f.path + ': ' + f.content).join('\n') }
}
