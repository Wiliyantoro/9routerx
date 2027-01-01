// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
import { describe, expect, it } from 'bun:test'
import { readdirSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'

const SRC = fileURLToPath(new URL('..', import.meta.url))

function svelteFiles(dir: string): string[] {
  return readdirSync(dir, { withFileTypes: true }).flatMap((entry) => {
    const path = join(dir, entry.name)
    if (entry.isDirectory()) return svelteFiles(path)
    return entry.name.endsWith('.svelte') ? [path] : []
  })
}

const TOKEN_DECL = /(--color-[\w-]+)\s*:/g
const TOKEN_REF = /var\((--color-[\w-]+)/g

describe('color token references', () => {
  // A var(--color-*) reference to a token index.css never declares resolves to
  // nothing: the declaration is dropped and the element inherits or falls back,
  // which is how --color-text painted #e2e8f0 light grey on the light theme.
  const cssPath = join(SRC, 'index.css')
  const css = readFileSync(cssPath, 'utf8').replace(/\/\*[\s\S]*?\*\//g, '')
  const declared = new Set([...css.matchAll(TOKEN_DECL)].map(([, token]) => token))
  const files = [cssPath, ...svelteFiles(SRC)]

  it('declares every --color-* token referenced by index.css and the Svelte components', () => {
    expect(declared.size).toBeGreaterThan(0)
    const missing = files.flatMap((file) =>
      [...readFileSync(file, 'utf8').matchAll(TOKEN_REF)]
        .map(([, token]) => token)
        .filter((token) => !declared.has(token))
        .map((token) => `${token} (${file.slice(SRC.length).replace(/\\/g, '/')})`),
    )
    expect(missing).toEqual([])
  })
})
