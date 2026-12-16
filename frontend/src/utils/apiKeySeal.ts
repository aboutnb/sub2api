const encoder = new TextEncoder()
const hex = (bytes: Uint8Array) => Array.from(bytes, b => b.toString(16).padStart(2, '0')).join('')

async function fingerprint(value: string) {
  return hex(new Uint8Array(await crypto.subtle.digest('SHA-256', encoder.encode(value))))
}

// v1 fixes all work factors. The server cannot supply arbitrary iteration counts.
async function derive(password: string, salt: Uint8Array) {
  const material = await crypto.subtle.importKey('raw', encoder.encode(password), 'PBKDF2', false, ['deriveKey'])
  return crypto.subtle.deriveKey(
    { name: 'PBKDF2', salt, iterations: 600000, hash: 'SHA-256' },
    material, { name: 'AES-GCM', length: 256 }, false, ['encrypt', 'decrypt']
  )
}

function parameters(iv: Uint8Array, digest: string) {
  return { name: 'AES-GCM', iv, additionalData: encoder.encode('aivoza:key:v1:' + digest), tagLength: 128 }
}

export async function sealApiKey(password: string, custom?: string) {
  if (!crypto.subtle || password.trim().length < 12) throw new Error('Encryption unavailable')
  const key = custom ?? 'sk-' + hex(crypto.getRandomValues(new Uint8Array(32)))
  if (!/^[\w-]{16,128}$/.test(key)) throw new Error('Invalid key format')
  const salt = crypto.getRandomValues(new Uint8Array(16))
  const iv = crypto.getRandomValues(new Uint8Array(12))
  const encrypted = await crypto.subtle.encrypt(
    parameters(iv, await fingerprint(key)), await derive(password, salt), encoder.encode(key)
  )
  const payload = String.fromCharCode(...salt, ...iv, ...new Uint8Array(encrypted))
  return { custom_key: key, secret_seal: 'v1.' + btoa(payload) }
}

export async function openApiKey(password: string, backup: { seal: string; digest: string }) {
  const { seal, digest } = backup
  if (!/^v1\.[A-Za-z0-9+/]{78,232}={0,2}$/.test(seal) || !/^[a-f0-9]{64}$/.test(digest)) {
    throw new Error('Invalid backup')
  }
  const bytes = Uint8Array.from(atob(seal.slice(3)), c => c.charCodeAt(0))
  const plain = await crypto.subtle.decrypt(
    parameters(bytes.slice(16, 28), digest), await derive(password, bytes.slice(0, 16)), bytes.slice(28)
  )
  const key = new TextDecoder().decode(plain)
  if (await fingerprint(key) !== digest) throw new Error('Invalid backup')
  return key
}
