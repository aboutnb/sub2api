// @vitest-environment node
import { describe, expect, it } from 'vitest'
import { openApiKey, sealApiKey } from '../apiKeySeal'

describe('API key encrypted backup', () => {
  it('uses independent randomness and authenticates both ciphertext and key identity', async () => {
    const password = 'test-only passphrase'
    const { custom_key, secret_seal } = await sealApiKey(password)
    expect(custom_key).toMatch(/^sk-[a-f0-9]{64}$/)
    expect((await sealApiKey(password, custom_key)).secret_seal).not.toEqual(secret_seal)
    const hash = await crypto.subtle.digest('SHA-256', new TextEncoder().encode(custom_key))
    const backup = { seal: secret_seal, digest: Buffer.from(hash).toString('hex') }
    expect(await openApiKey(password, backup)).toEqual(custom_key)
    await expect(openApiKey('wrong', backup)).rejects.toThrow()
    await expect(openApiKey(password, { ...backup, digest: '0'.repeat(64) })).rejects.toThrow()
    const damaged = Buffer.from(secret_seal.slice(3), 'base64')
    damaged[30] ^= 1
    await expect(openApiKey(password, { ...backup, seal: 'v1.' + damaged.toString('base64') })).rejects.toThrow()
  })
})
