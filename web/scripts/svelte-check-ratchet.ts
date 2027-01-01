// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
/**
 * Ratcheting gate for svelte-check.
 *
 * Why this exists: `tsc -b` cannot read `.svelte` files, so every Svelte script
 * block in this repo has never been type-checked. `vite build` and `oxlint`
 * pass a file that calls a function it never imported — the name is only
 * resolved when the code runs, so the bug ships and only a click in a browser
 * finds it (issue #130).
 *
 * svelte-check closes that hole but reports pre-existing findings, so it cannot
 * be a hard gate today. This script gates on two classes:
 *   - the fatal class (`Cannot find name` / unresolved identifiers — the exact
 *     shape that produces a runtime ReferenceError), and
 *   - the recorded totals: type errors and a11y warnings are both pinned to
 *     the baseline file so the remaining debt can only shrink, never grow.
 *
 * Exit codes:
 *   0  clean, or no worse than the recorded baseline
 *   1  a new undefined identifier, or the total error/warning count grew
 */

import { spawnSync } from 'node:child_process'
import { readFileSync, writeFileSync, existsSync } from 'node:fs'
import { join, dirname } from 'node:path'
import { fileURLToPath } from 'node:url'

const webRoot = join(dirname(fileURLToPath(import.meta.url)), '..')
const baselinePath = join(webRoot, 'scripts', 'svelte-check-baseline.json')

/** One svelte-check diagnostic parsed from the machine output. */
export interface Finding {
  file: string
  line: number
  column: number
  message: string
}

/** The recorded totals in svelte-check-baseline.json. */
export interface Baseline {
  totalErrors: number
  totalWarnings?: number
}

export interface RatchetResult {
  failed: boolean
  fatal: Finding[]
  errors: Finding[]
  warnings: Finding[]
  messages: string[]
}

/**
 * Fatal class: an identifier the checker cannot resolve. These become a
 * `ReferenceError` the first time the code runs, so unlike a stylistic type
 * mismatch they take a whole feature down before the request leaves the browser.
 */
const FATAL = /Cannot find name|Cannot find module|has no exported member|is not exported by/

const ERROR_LINE = /^(\d+) ERROR "([^"]+)" (\d+):(\d+) (.*)$/
const WARNING_LINE = /^(\d+) WARNING "([^"]+)" (\d+):(\d+) (.*)$/

/** parseSvelteCheckOutput splits machine output into errors and warnings. */
export function parseSvelteCheckOutput(output: string): { errors: Finding[]; warnings: Finding[] } {
  const errors: Finding[] = []
  const warnings: Finding[] = []
  for (const line of output.split(/\r?\n/)) {
    if (line.includes(' ERROR ')) {
      const match = line.match(ERROR_LINE)
      if (match) {
        errors.push({
          file: match[2].replace(/\\+/g, '/'),
          line: Number(match[3]),
          column: Number(match[4]),
          message: match[5],
        })
      }
    } else if (line.includes(' WARNING ')) {
      const match = line.match(WARNING_LINE)
      if (match) {
        warnings.push({
          file: match[2].replace(/\\+/g, '/'),
          line: Number(match[3]),
          column: Number(match[4]),
          message: match[5],
        })
      }
    }
  }
  return { errors, warnings }
}

/**
 * evaluateRatchet judges one svelte-check machine output against the baseline:
 * fatal identifiers fail outright, and both totals may only stay level or drop.
 * A baseline without totalWarnings is read as 0 (missing field compatibility).
 */
export function evaluateRatchet(output: string, baseline: Baseline): RatchetResult {
  const { errors, warnings } = parseSvelteCheckOutput(output)

  // svelte-check exits non-zero whenever it reports anything; the findings
  // themselves are what this gate judges, so its exit code is not the verdict.
  const fatal = errors.filter((e) => FATAL.test(e.message))
  const baselineErrors = baseline.totalErrors
  const baselineWarnings = typeof baseline.totalWarnings === 'number' ? baseline.totalWarnings : 0

  const messages: string[] = []
  let failed = false

  if (fatal.length > 0) {
    failed = true
    messages.push(`\n✗ ${fatal.length} unresolved identifier(s) — these throw a ReferenceError at runtime:`)
    for (const e of fatal) {
      messages.push(`  ${e.file}:${e.line}:${e.column}  ${e.message}`)
    }
    messages.push('\n  Fix these before pushing. This class of bug is invisible to tsc -b,')
    messages.push('  oxlint and vite build; it only surfaces when a user clicks the button.\n')
  }

  if (errors.length > baselineErrors) {
    failed = true
    messages.push(`✗ svelte-check errors grew: ${errors.length} > baseline ${baselineErrors}`)
    messages.push('  Fix the new ones, or run `bun run ratchet:svelte -- --update` when the drop is intended.')
  }

  if (warnings.length > baselineWarnings) {
    failed = true
    messages.push(`✗ svelte-check warnings grew: ${warnings.length} > baseline ${baselineWarnings}`)
    messages.push(
      '  Fix the new warnings (a11y fixes lower the count), then lower the baseline deliberately with `bun run ratchet:svelte -- --update`.'
    )
  }

  if (!failed) {
    messages.push(
      `✓ svelte-check: 0 unresolved identifiers, ${errors.length} errors (baseline ${baselineErrors}), ${warnings.length} warnings (baseline ${baselineWarnings})`
    )
    if (errors.length < baselineErrors) {
      messages.push(
        `  ↓ ${baselineErrors - errors.length} errors below baseline — run \`bun run ratchet:svelte -- --update\` to tighten it.`
      )
    }
    if (warnings.length < baselineWarnings) {
      messages.push(
        `  ↓ ${baselineWarnings - warnings.length} warnings below baseline — run \`bun run ratchet:svelte -- --update\` to tighten it.`
      )
    }
  }

  return { failed, fatal, errors, warnings, messages }
}

/** renderBaseline formats both pinned counters for svelte-check-baseline.json. */
export function renderBaseline(totalErrors: number, totalWarnings: number): string {
  return `${JSON.stringify({ totalErrors, totalWarnings }, null, 2)}\n`
}

function main(): void {
  // npx, not bunx: the npm install path (npm run build) must gate the same way
  // on machines without bun, and npx resolves the same local svelte-check. On
  // Windows npm ships as npx.cmd, which spawnSync cannot execute without a
  // shell, so the platform's .cmd shim is used there.
  const npxBin = process.platform === 'win32' ? 'npx.cmd' : 'npx'
  const run = spawnSync(npxBin, ['svelte-check', '--tsconfig', 'tsconfig.app.json', '--output', 'machine'], {
    cwd: webRoot,
    encoding: 'utf8',
    // A .cmd shim cannot be spawned directly (Node answers EINVAL), so the
    // Windows run goes through the shell; the argument list is fixed, so no
    // quoting hazard comes with it.
    shell: process.platform === 'win32',
  })

  const output = `${run.stdout ?? ''}${run.stderr ?? ''}`
  if (!output.trim()) {
    console.error('svelte-check produced no output; failing closed rather than passing blind.')
    console.error(output.slice(0, 2000))
    process.exit(1)
  }

  const baseline: Baseline = existsSync(baselinePath)
    ? (JSON.parse(readFileSync(baselinePath, 'utf8')) as Baseline)
    : { totalErrors: Number.POSITIVE_INFINITY, totalWarnings: Number.POSITIVE_INFINITY }

  const result = evaluateRatchet(output, baseline)
  for (const line of result.messages) {
    if (result.failed) console.error(line)
    else console.log(line)
  }

  // Only rewrite the baseline when asked, so a plain gate run cannot silently
  // bless whatever debt the current branch happens to carry.
  if (process.argv.includes('--update') && result.fatal.length === 0) {
    writeFileSync(baselinePath, renderBaseline(result.errors.length, result.warnings.length))
    console.log(`  baseline updated to ${result.errors.length} errors, ${result.warnings.length} warnings`)
  }

  process.exit(result.failed ? 1 : 0)
}

if (import.meta.main) main()
