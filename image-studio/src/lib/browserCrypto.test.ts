import { describe, expect, it, vi } from 'vitest'
import { webcrypto } from 'node:crypto'
import { installRandomUUID } from '../../../shared/browser-crypto'

describe('HTTP browser UUID compatibility', () => {
  it('retains the native implementation', () => {
    const native = vi.fn(() => 'native')
    const crypto = { randomUUID: native } as unknown as Crypto
    installRandomUUID(crypto)
    expect(crypto.randomUUID).toBe(native)
  })

  it('uses secure randomness and RFC 4122 version/variant bits on HTTP', () => {
    const getRandomValues = vi.fn((bytes: Uint8Array<ArrayBuffer>) => webcrypto.getRandomValues(bytes))
    const crypto = { getRandomValues } as unknown as Crypto
    installRandomUUID(crypto)
    const ids = Array.from({ length: 100 }, () => crypto.randomUUID())
    expect(new Set(ids).size).toBe(100)
    expect(ids.every(id => /^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/.test(id))).toBe(true)
    expect(getRandomValues).toHaveBeenCalledTimes(100)
  })
})
