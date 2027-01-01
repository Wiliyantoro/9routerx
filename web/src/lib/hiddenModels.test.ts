import { describe, expect, it } from 'bun:test'
import { hiddenModelsFromSetting, hiddenModelsToSetting, parseHiddenModelLines } from './hiddenModels'

describe('hiddenModels settings translation', () => {
  it('splits textarea text into trimmed, de-duplicated patterns', () => {
    expect(parseHiddenModelLines('  gpt-4o* \n\n*preview\ngpt-4o*  \n  ')).toEqual(['gpt-4o*', '*preview'])
  })

  it('stores an empty list as an empty string', () => {
    expect(hiddenModelsToSetting('')).toBe('')
    expect(hiddenModelsToSetting('  \n \n')).toBe('')
  })

  it('stores patterns as a JSON array string', () => {
    expect(hiddenModelsToSetting('gpt-4o*\n*preview')).toBe('["gpt-4o*","*preview"]')
  })

  it('reads the stored array back into textarea lines', () => {
    expect(hiddenModelsFromSetting('["gpt-4o*","*preview"]')).toBe('gpt-4o*\n*preview')
  })

  it('treats absent, empty and malformed values as nothing hidden', () => {
    expect(hiddenModelsFromSetting(undefined)).toBe('')
    expect(hiddenModelsFromSetting('')).toBe('')
    expect(hiddenModelsFromSetting('not json')).toBe('')
    expect(hiddenModelsFromSetting('{"not":"array"}')).toBe('')
    expect(hiddenModelsFromSetting('["ok", 3, null]')).toBe('ok')
  })

  it('round-trips through the setting value', () => {
    const text = 'claude-3*\n*nightly'
    expect(hiddenModelsFromSetting(hiddenModelsToSetting(text))).toBe(text)
  })
})
