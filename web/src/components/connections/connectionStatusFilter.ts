// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
import type { ProviderConnection } from '../../api/client'

export type ConnectionStatusFilter = 'active' | 'quota' | 'invalid'

/** The subset of getCooldownInfo() the status filter needs. */
export interface ConnectionCooldown {
  isExhausted?: boolean
}

type StatusInput = Pick<ProviderConnection, 'isActive' | 'lastError'> & {
  errorCode?: number | string | null
  testStatus?: string | null
}

function errorText(conn: StatusInput): string {
  return (conn.lastError ?? '').toLowerCase()
}

function numericCode(conn: StatusInput): number {
  const code = Number(conn.errorCode)
  return Number.isFinite(code) ? code : 0
}

export function isQuotaExhausted(conn: StatusInput, cooldown?: ConnectionCooldown | null): boolean {
  if (cooldown?.isExhausted) return true
  if (numericCode(conn) === 429) return true
  return /\b429\b|quota (?:exhausted|exceeded)|resource[_ ]exhausted/.test(errorText(conn))
}

export function isInvalidCredential(conn: StatusInput, cooldown?: ConnectionCooldown | null): boolean {
  if (isQuotaExhausted(conn, cooldown)) return false
  const code = numericCode(conn)
  if (code === 401 || code === 403) return true
  return /invalid api key|invalid key|unauthorized|forbidden|invalid token|token invalid|token expired|base url|no such host|connection refused/.test(errorText(conn))
}

export function connectionMatchesStatusFilter(
  conn: StatusInput,
  cooldown: ConnectionCooldown | null | undefined,
  filter: ConnectionStatusFilter,
): boolean {
  if (filter === 'quota') return isQuotaExhausted(conn, cooldown)
  if (filter === 'invalid') return isInvalidCredential(conn, cooldown)
  return conn.isActive === 1 && !isQuotaExhausted(conn, cooldown) && !isInvalidCredential(conn, cooldown)
}
