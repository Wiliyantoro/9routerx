// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
import { describe, expect, test } from 'bun:test'
import { connectionMatchesStatusFilter, isInvalidCredential, isQuotaExhausted } from './connectionStatusFilter'

const conn = (overrides = {}) => ({ isActive: 1, lastError: null as string | null, ...overrides })

describe('connection status filters', () => {
  test('treats a 429 lastError as quota exhausted', () => {
    const row = conn({ lastError: '{"status":429,"message":"rate limited"}' })
    expect(isQuotaExhausted(row)).toBe(true)
    expect(connectionMatchesStatusFilter(row, null, 'quota')).toBe(true)
    expect(connectionMatchesStatusFilter(row, null, 'active')).toBe(false)
  })

  test('treats a live exhausted quota as quota even without an error', () => {
    const row = conn()
    expect(connectionMatchesStatusFilter(row, { isExhausted: true }, 'quota')).toBe(true)
    expect(connectionMatchesStatusFilter(row, { isExhausted: true }, 'active')).toBe(false)
  })

  test('groups invalid keys and base URLs separately from quota', () => {
    for (const lastError of ['Invalid API key or base URL', '401 Unauthorized', 'invalid token']) {
      const row = conn({ lastError })
      expect(isInvalidCredential(row)).toBe(true)
      expect(connectionMatchesStatusFilter(row, null, 'invalid')).toBe(true)
      expect(connectionMatchesStatusFilter(row, null, 'quota')).toBe(false)
    }
  })

  test('quota wins over an auth-looking message', () => {
    const row = conn({ errorCode: 429, lastError: 'Invalid API key' })
    expect(connectionMatchesStatusFilter(row, null, 'quota')).toBe(true)
    expect(connectionMatchesStatusFilter(row, null, 'invalid')).toBe(false)
  })

  test('active means enabled and not quota or invalid', () => {
    expect(connectionMatchesStatusFilter(conn(), null, 'active')).toBe(true)
    expect(connectionMatchesStatusFilter(conn({ isActive: 0 }), null, 'active')).toBe(false)
    expect(connectionMatchesStatusFilter(conn({ lastError: 'timeout' }), null, 'active')).toBe(true)
  })
})
