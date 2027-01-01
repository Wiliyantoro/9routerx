// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
/**
 * The svelte-check ratchet gates two counts, not one: type errors and a11y
 * warnings. Errors must never grow above the recorded baseline and warnings
 * (39 pre-existing a11y findings) are pinned the same way, so a new warning
 * fails the gate and a deliberate fix has to lower the baseline by hand.
 */
import { describe, expect, it } from 'bun:test'

import {
  evaluateRatchet,
  parseSvelteCheckOutput,
  renderBaseline,
  type Baseline,
} from './svelte-check-ratchet'

const ERROR_LINE =
  '1798124105918 ERROR "src\\\\components\\\\Foo.svelte" 12:3 "Type \'string\' is not assignable to type \'number\'."'
const WARNING_LINE =
  '1798124105914 WARNING "src\\\\components\\\\TopBar.svelte" 371:5 "Visible, non-interactive element `<div>` with a click event must be accompanied by a keyboard event handler."'

function output(errors: number, warnings: number): string {
  const lines: string[] = []
  for (let i = 0; i < errors; i++) lines.push(ERROR_LINE)
  for (let i = 0; i < warnings; i++) lines.push(WARNING_LINE)
  lines.push(`1798124105918 COMPLETED 4644 FILES ${errors} ERRORS ${warnings} WARNINGS 13 FILES_WITH_PROBLEMS`)
  return lines.join('\n')
}

describe('parseSvelteCheckOutput', () => {
  it('parses error and warning machine lines and ignores noise', () => {
    const parsed = parseSvelteCheckOutput(output(2, 3) + '\nLoading svelte-check...\n')
    expect(parsed.errors).toHaveLength(2)
    expect(parsed.warnings).toHaveLength(3)
    expect(parsed.errors[0].file).toBe('src/components/Foo.svelte')
    expect(parsed.errors[0].line).toBe(12)
    expect(parsed.errors[0].column).toBe(3)
    expect(parsed.warnings[0].file).toBe('src/components/TopBar.svelte')
    expect(parsed.warnings[0].line).toBe(371)
  })
})

describe('evaluateRatchet warnings gate', () => {
  it('fails when warnings grow past the baseline and points at the update command', () => {
    const baseline: Baseline = { totalErrors: 0, totalWarnings: 1 }
    const res = evaluateRatchet(output(0, 2), baseline)
    expect(res.failed).toBe(true)
    const text = res.messages.join('\n')
    expect(text).toContain('warnings grew: 2 > baseline 1')
    expect(text).toContain('ratchet:svelte -- --update')
    expect(text).toContain('a11y')
  })

  it('passes when warnings equal the baseline', () => {
    const res = evaluateRatchet(output(0, 1), { totalErrors: 0, totalWarnings: 1 })
    expect(res.failed).toBe(false)
  })

  it('passes when warnings drop below the baseline and suggests tightening it', () => {
    const res = evaluateRatchet(output(0, 1), { totalErrors: 0, totalWarnings: 2 })
    expect(res.failed).toBe(false)
    const text = res.messages.join('\n')
    expect(text).toContain('warnings')
    expect(text).toContain('below baseline')
  })

  it('treats a baseline without totalWarnings as zero (missing field compatibility)', () => {
    const legacy = { totalErrors: 0 } as Baseline
    const res = evaluateRatchet(output(0, 1), legacy)
    expect(res.failed).toBe(true)
    expect(res.messages.join('\n')).toContain('warnings grew: 1 > baseline 0')
  })
})

describe('evaluateRatchet error gate stays intact', () => {
  it('fails when errors grow past the baseline', () => {
    const res = evaluateRatchet(output(1, 0), { totalErrors: 0, totalWarnings: 0 })
    expect(res.failed).toBe(true)
    expect(res.messages.join('\n')).toContain('errors grew: 1 > baseline 0')
  })

  it('fails on an unresolved identifier even when the count is within baseline', () => {
    const fatal = '1798124105918 ERROR "src\\\\App.svelte" 1:1 "Cannot find name \'missingThing\'."'
    const res = evaluateRatchet(fatal, { totalErrors: 5, totalWarnings: 0 })
    expect(res.failed).toBe(true)
    expect(res.fatal).toHaveLength(1)
    expect(res.messages.join('\n')).toContain('unresolved identifier')
  })

  it('passes when errors and warnings are within baseline', () => {
    const res = evaluateRatchet(output(0, 0), { totalErrors: 0, totalWarnings: 0 })
    expect(res.failed).toBe(false)
    expect(res.messages.join('\n')).toContain('0 unresolved identifiers, 0 errors')
  })
})

describe('renderBaseline', () => {
  it('writes both counters so --update keeps the warning pin', () => {
    const text = renderBaseline(0, 39)
    expect(JSON.parse(text)).toEqual({ totalErrors: 0, totalWarnings: 39 })
    expect(text.endsWith('\n')).toBe(true)
  })
})
