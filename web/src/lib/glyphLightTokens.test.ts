// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
import { describe, expect, it } from 'bun:test'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'

const TOKENS = fileURLToPath(new URL('../index.css', import.meta.url))
const css = readFileSync(TOKENS, 'utf8').replace(/\/\*[\s\S]*?\*\//g, '')

/** Every top-level block for `selector`, with its balanced closing brace. */
function blocks(selector: string): string[] {
  const found: string[] = []
  const re = new RegExp(`^${selector.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')}\\s*\\{`, 'gm')
  for (const match of css.matchAll(re)) {
    const start = match.index ?? 0
    let depth = 0
    for (let i = css.indexOf('{', start); i < css.length; i++) {
      if (css[i] === '{') depth++
      else if (css[i] === '}' && --depth === 0) {
        found.push(css.slice(start, i + 1))
        break
      }
    }
  }
  return found
}

function declarations(source: string): Map<string, string> {
  const out = new Map<string, string>()
  for (const [, name, value] of source.matchAll(/(--[\w-]+)\s*:\s*([^;]+);/g)) {
    out.set(name, value.replace(/\s+/g, ' ').trim())
  }
  return out
}

/** Declarations merged across every block for `selector` (last one wins). */
function merged(selector: string): Map<string, string> {
  const out = new Map<string, string>()
  for (const source of blocks(selector)) {
    for (const [name, value] of declarations(source)) out.set(name, value)
  }
  return out
}

describe('glyph-light island tokens', () => {
  // `.glyph-light` is an island that can sit inside `.dark`: every themed token
  // `.dark` rebinds must be rebound to the light value there too, and alias
  // tokens (declared as var(...)) must be redeclared because they are computed
  // where they are declared, not where they are used.
  const dark = merged('.dark')
  const root = merged(':root')
  const theme = merged('@theme inline')
  const light = merged('.glyph-light')
  const themed = [...dark.keys()].filter(
    (token) => token.startsWith('--app-') || token.startsWith('--topo-') || token.startsWith('--9x-chart-'),
  )
  const aliases = [...dark].filter(([, value]) => value.startsWith('var(')).map(([token]) => token)
  const colorAliases = [...theme].filter(
    ([token, value]) => token.startsWith('--color-') && value.startsWith('var('),
  )

  it('has themed tokens and aliases to compare', () => {
    expect(themed.length).toBeGreaterThan(0)
    expect(aliases.length).toBeGreaterThan(0)
  })

  it('rebinds every themed token that .dark rebinds', () => {
    expect(themed.filter((token) => !light.has(token))).toEqual([])
  })

  it('uses the light :root value for every themed token', () => {
    const mismatched = themed
      .filter((token) => light.has(token) && light.get(token) !== root.get(token))
      .map((token) => `${token}: ${light.get(token)} !== ${root.get(token)}`)
    expect(mismatched).toEqual([])
  })

  it('redeclares every var() alias with the light :root value', () => {
    const missingOrWrong = aliases
      .filter((token) => light.get(token) !== root.get(token))
      .map((token) => `${token}: ${light.get(token) ?? 'missing'} !== ${root.get(token)}`)
    expect(missingOrWrong).toEqual([])
  })

  it('redeclares every dynamic @theme color alias', () => {
    expect(colorAliases.length).toBeGreaterThan(0)
    const missingOrWrong = colorAliases
      .filter(([token, value]) => light.get(token) !== value)
      .map(([token, value]) => `${token}: ${light.get(token) ?? 'missing'} !== ${value}`)
    expect(missingOrWrong).toEqual([])
  })

  it('sets its default text color in @layer base, not on the unlayered token rule', () => {
    expect(blocks('.glyph-light').join('\n')).not.toMatch(/(?<![\w-])color\s*:/)
    expect(blocks('@layer base').join('\n')).toMatch(
      /\.glyph-light\s*\{[^}]*color:\s*var\(--app-text-main\)/,
    )
  })
})
