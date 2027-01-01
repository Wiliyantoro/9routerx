// 9RouterX — settings helper for the global hidden-model list.
//
// The global hide list lives in the settings blob as a JSON array string
// (raw["hiddenModels"]) and the Settings textarea edits it one pattern per
// line. These two functions are the only translation between the two shapes;
// the server (chat.mergeHiddenPatterns) parses the same JSON array, so the
// list round-trips without re-encoding surprises.

/** One pattern per line in the textarea -> ordered, de-duplicated patterns. */
export function parseHiddenModelLines(text: string): string[] {
  const seen = new Set<string>()
  const out: string[] = []
  for (const raw of (text || '').split(/\r?\n/)) {
    const pattern = raw.trim()
    if (!pattern || seen.has(pattern)) continue
    seen.add(pattern)
    out.push(pattern)
  }
  return out
}

/** Textarea text -> the stored setting value (JSON array string, "" = hide nothing). */
export function hiddenModelsToSetting(text: string): string {
  const patterns = parseHiddenModelLines(text)
  return patterns.length > 0 ? JSON.stringify(patterns) : ''
}

/** Stored setting value -> textarea text. A malformed blob hides nothing, as on the server. */
export function hiddenModelsFromSetting(stored: unknown): string {
  if (typeof stored !== 'string' || !stored.trim()) return ''
  try {
    const parsed = JSON.parse(stored)
    if (!Array.isArray(parsed)) return ''
    return parsed.filter((p): p is string => typeof p === 'string' && p.trim() !== '').join('\n')
  } catch {
    return ''
  }
}
