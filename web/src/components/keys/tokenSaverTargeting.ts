// 9RouterX — ported & modified by https://github.com/yanstd888/ — https://t.me/aiclub_id
// The Token Saver targeting panel writes one tool's settings onto many keys at
// once. Two rules it must never break are pinned in tokenSaverTargeting.test.ts:
// only ACTIVE keys are ever written (a paused key must not be silently
// reconfigured), and a failed write stays visible rather than being swallowed
// into a success message.
import type { APIKey } from '../../api/client'
import type { TokenSaverTool } from './tokenSaverConfig'
import { parseTokenSaver, serializeTokenSaver } from './tokenSaverConfig'

/** How the operator scoped the write: every eligible key, or a hand-picked set. */
export type ToolTargetMode = 'all' | 'selected'

/** One pending write: which key gets which document. */
export interface ToolWrite {
  id: string
  tokenSaver: string
}

export interface WritePlan {
  writes: ToolWrite[]
  /** Eligible keys the plan would touch, for the confirmation line. */
  keyCount: number
}

/** Keys that may be written at all: ACTIVE ones. Inactive keys are never touched. */
export function activeEligibleKeys(keys: APIKey[]): APIKey[] {
  return keys.filter((k) => !!k.isActive)
}

/**
 * Builds the per-key writes for one tool.
 *
 * - `all` mode: every eligible key gets the tool's ON entry.
 * - `selected` mode: the selected eligible keys get ON, the other eligible keys
 *   get an explicit OFF. An inactive key in the selection is skipped.
 *
 * Each write preserves the key's other tools: the document is a COMPLETE
 * override, so rewriting one tool must not erase the rest.
 */
export function computeWritePlan(
  keys: APIKey[],
  mode: ToolTargetMode,
  selectedIds: string[],
  tool: TokenSaverTool,
  onEntry: object,
  offEntry: object,
): WritePlan {
  const eligible = activeEligibleKeys(keys)
  const selected = new Set(selectedIds)
  const writes: ToolWrite[] = []

  for (const key of eligible) {
    const applyOn = mode === 'all' || selected.has(key.id)
    const entry = applyOn ? onEntry : offEntry
    const doc: Record<string, unknown> = { ...parseTokenSaver(key.tokenSaver) }
    doc[tool] = entry
    writes.push({ id: key.id, tokenSaver: serializeTokenSaver(doc) })
  }

  return { writes, keyCount: writes.length }
}

/**
 * The eligible keys whose saved per-key config currently enables `tool`. This
 * is the "eye" set: the operator opens it to see who a tool already applies to
 * and can load that set into the selection to update it.
 */
export function keysWithToolEnabled(keys: APIKey[], tool: TokenSaverTool): APIKey[] {
  return activeEligibleKeys(keys).filter((k) => {
    const doc = parseTokenSaver(k.tokenSaver)
    const entry = doc[tool] as Record<string, unknown> | undefined
    if (!entry || typeof entry !== 'object') {
      return false
    }
    // antislop is level-driven: any level but `off` (or a missing one) means on.
    if (tool === 'antislop') {
      return typeof entry.level === 'string' && entry.level !== 'off'
    }
    // reaAllow is allow-list-driven: a non-empty list means on.
    if (tool === 'reaAllow') {
      return Array.isArray(entry.allow) && entry.allow.length > 0
    }
    return entry.enabled === true
  })
}
