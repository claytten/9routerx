// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
import type { TokenSaverEntry } from './types'

// TOKEN_SAVER_TOOLS names every tool id the backend trace can emit. An id not
// listed here still renders: the raw id is its own label and carries no icon,
// so a backend that adds a tool never produces a blank chip.
export const TOKEN_SAVER_TOOLS: Record<string, { label: string; icon: string }> = {
  rtk: { label: 'RTK', icon: 'compress' },
  cavemanInput: { label: 'Caveman Input', icon: 'short_text' },
  caveman: { label: 'Caveman', icon: 'short_text' },
  cavemanBypass: { label: 'Caveman Bypass', icon: 'block' },
  ponytail: { label: 'Ponytail', icon: 'content_cut' },
  adhd: { label: 'ADHD', icon: 'bolt' },
  antislop: { label: 'Antislop', icon: 'cleaning_services' },
  headroom: { label: 'Headroom', icon: 'height' },
  systemPrompt: { label: 'System Prompt', icon: 'settings' },
  keySystemPrompt: { label: 'Key System Prompt', icon: 'key' },
  injectionGuard: { label: 'Injection Guard', icon: 'shield' },
}

export interface TokenSaverChip {
  tool: string
  label: string
  icon?: string
  level?: string
  detail?: string
  savedTokens?: number
  savedPercent?: number
}

export function tokenSaverChip(entry: TokenSaverEntry): TokenSaverChip {
  const known = TOKEN_SAVER_TOOLS[entry.tool]
  return {
    tool: entry.tool,
    label: known?.label ?? entry.tool,
    icon: known?.icon,
    level: entry.level,
    detail: entry.detail,
    savedTokens: entry.savedTokens,
    savedPercent: entry.savedPercent,
  }
}

// tokenSaverChips maps the trace to render-ready chips, keeping the backend's
// execution order and collapsing a tool listed twice with the same level and
// detail (a retried saver would otherwise render two identical chips).
export function tokenSaverChips(entries?: TokenSaverEntry[]): TokenSaverChip[] {
  if (!entries?.length) return []
  const seen = new Set<string>()
  const chips: TokenSaverChip[] = []
  for (const entry of entries) {
    const chip = tokenSaverChip(entry)
    const key = `${chip.tool}|${chip.level ?? ''}|${chip.detail ?? ''}`
    if (seen.has(key)) continue
    seen.add(key)
    chips.push(chip)
  }
  return chips
}
