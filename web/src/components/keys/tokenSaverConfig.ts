// 9RouterX — ported & modified by https://github.com/yanstd888/ — https://t.me/aiclub_id
// The per-key token saver override: a COMPLETE config naming which savers run
// for one key and at what level. The whole document is sent on every save, so
// the modal parses what is stored, edits it as typed state and serializes the
// result back — this module holds that parse / serialize / validate logic so it
// is testable with bun test and the Svelte component stays thin.
//
// The vocabulary mirrors the backend gate in
// internal/handlers/dashboard/apikeys_tokensaver_validate.go exactly: the same
// tool names, the same per-tool field sets, the same enum values and the same
// 8 KB ceiling. A value the backend would refuse is refused here first, so the
// operator sees the problem before the request leaves the browser.

/** The ten tools a per-key document may name — the backend's closed set. */
export const TOKEN_SAVER_TOOLS = [
  'rtk',
  'caveman',
  'ponytail',
  'adhd',
  'antislop',
  'systemPrompt',
  'reaAllow',
  'injectionGuard',
  'semanticCache',
  'headroom',
] as const

/** A tool the document names. */
export type TokenSaverTool = (typeof TOKEN_SAVER_TOOLS)[number]

/** Shared-state tools: the per-key document may only flip their switch. */
export const ENABLE_ONLY_TOOLS: readonly TokenSaverTool[] = ['semanticCache', 'headroom']

export type RtkMode = 'simple' | 'smart'
export type RtkIntensity = 'light' | 'standard' | 'aggressive'
export type CavemanLevel = 'lite' | 'full' | 'ultra' | 'wenyan-lite' | 'wenyan' | 'wenyan-ultra'
export type PonytailLevel = 'lite' | 'full' | 'ultra'
export type AdhdLevel = 'lite' | 'full'
export type AntislopLevel = 'off' | 'lite' | 'full' | 'ultra'

export interface RtkTool {
  enabled: boolean
  mode?: RtkMode
  intensity?: RtkIntensity
  maxLines?: number
  maxChars?: number
  deduplicate?: boolean
}
export interface CavemanTool {
  enabled: boolean
  level?: CavemanLevel
  autoClarity?: boolean
  language?: string
  inputMode?: boolean
  preserveKeywords?: string
}
export interface PonytailTool {
  enabled: boolean
  level?: PonytailLevel
}
export interface AdhdTool {
  enabled: boolean
  level?: AdhdLevel
}
export interface AntislopTool {
  // Level is the whole setting: `off` disables the injected prompt.
  level: AntislopLevel
}
export interface SystemPromptTool {
  enabled: boolean
  prefix?: string
  suffix?: string
}
export interface ReaAllowTool {
  // The allow-list itself; an empty list is "nothing allowed". The backend's
  // closed field set is `allow` only, so no separate enable switch is sent.
  allow?: string[]
}
export interface InjectionGuardTool {
  enabled: boolean
}
/** Shared-state tools accept nothing but the switch. */
export interface EnableOnlyTool {
  enabled: boolean
}

export interface TokenSaverConfig {
  rtk?: RtkTool
  caveman?: CavemanTool
  ponytail?: PonytailTool
  adhd?: AdhdTool
  antislop?: AntislopTool
  systemPrompt?: SystemPromptTool
  reaAllow?: ReaAllowTool
  injectionGuard?: InjectionGuardTool
  semanticCache?: EnableOnlyTool
  headroom?: EnableOnlyTool
}

/** Same ceiling the backend enforces (maxTokenSaverBytes). */
export const MAX_TOKEN_SAVER_BYTES = 8192

/**
 * Parses a stored override document. An empty / absent / malformed value
 * returns an empty config — the caller then seeds the form from the global
 * defaults rather than showing a half-blank editor.
 */
export function parseTokenSaver(raw?: string | null): TokenSaverConfig {
  const text = (raw ?? '').trim()
  if (!text) return {}
  try {
    const parsed = JSON.parse(text)
    if (parsed === null || typeof parsed !== 'object' || Array.isArray(parsed)) return {}
    return parsed as TokenSaverConfig
  } catch {
    return {}
  }
}

/** Serializes a config to the JSON string stored on the key. */
export function serializeTokenSaver(config: TokenSaverConfig | Record<string, unknown>): string {
  return JSON.stringify(config)
}

/**
 * Seeds a full editor state from the operator's global settings, so opening
 * the modal on a key with no stored override shows sensible values instead of
 * an empty form. The global vocabulary differs from the per-key vocabulary in
 * two places (rtk.mode `advance`→`smart`, rtk.intensity `minimal`→`light`),
 * which is the mapping the engine itself applies.
 */
export function configFromGlobals(s: {
  rtkEnabled?: boolean
  rtkMode?: string
  rtkIntensity?: string
  rtkMaxLines?: number
  rtkMaxChars?: number
  rtkDeduplicate?: boolean
  cavemanEnabled?: boolean
  cavemanLevel?: string
  cavemanAutoClarity?: boolean
  cavemanLanguage?: string
  cavemanInputMode?: boolean
  cavemanPreserveKeywords?: string
  ponytailEnabled?: boolean
  ponytailLevel?: string
  adhdEnabled?: boolean
  adhdLevel?: string
  antislopLevel?: string
  semanticCacheEnabled?: boolean
}): TokenSaverConfig {
  const rtkMode: RtkMode = s.rtkMode === 'advance' ? 'smart' : 'simple'
  const rtkIntensity: RtkIntensity =
    s.rtkIntensity === 'aggressive' ? 'aggressive' : s.rtkIntensity === 'standard' ? 'standard' : 'light'
  const cavemanLevel = (s.cavemanLevel && CAVEMAN_LEVELS.includes(s.cavemanLevel)
    ? s.cavemanLevel
    : 'full') as CavemanLevel
  const ponytailLevel = (s.ponytailLevel && PONYTAIL_LEVELS.includes(s.ponytailLevel)
    ? s.ponytailLevel
    : 'full') as PonytailLevel
  const adhdLevel = (s.adhdLevel && ADHD_LEVELS.includes(s.adhdLevel) ? s.adhdLevel : 'full') as AdhdLevel
  const antislopLevel = (s.antislopLevel && ANTISLOP_LEVELS.includes(s.antislopLevel)
    ? s.antislopLevel
    : 'off') as AntislopLevel

  return {
    rtk: {
      enabled: !!s.rtkEnabled,
      mode: rtkMode,
      intensity: rtkIntensity,
      maxLines: s.rtkMaxLines && s.rtkMaxLines > 0 ? s.rtkMaxLines : 100,
      maxChars: s.rtkMaxChars && s.rtkMaxChars > 0 ? s.rtkMaxChars : 8000,
      deduplicate: !!s.rtkDeduplicate,
    },
    caveman: {
      enabled: !!s.cavemanEnabled,
      level: cavemanLevel,
      autoClarity: !!s.cavemanAutoClarity,
      language: s.cavemanLanguage || 'en',
      inputMode: !!s.cavemanInputMode,
      preserveKeywords: s.cavemanPreserveKeywords || '',
    },
    ponytail: { enabled: !!s.ponytailEnabled, level: ponytailLevel },
    adhd: { enabled: !!s.adhdEnabled, level: adhdLevel },
    antislop: { level: antislopLevel },
    systemPrompt: { enabled: false, prefix: '', suffix: '' },
    reaAllow: { allow: [] },
    injectionGuard: { enabled: false },
    // Shared-state tools seed only the switch from global; their capacity and
    // endpoint stay global and the backend ignores anything else anyway.
    semanticCache: { enabled: !!s.semanticCacheEnabled },
    headroom: { enabled: false },
  }
}

const CAVEMAN_LEVELS: readonly string[] = ['lite', 'full', 'ultra', 'wenyan-lite', 'wenyan', 'wenyan-ultra']
const PONYTAIL_LEVELS: readonly string[] = ['lite', 'full', 'ultra']
const ADHD_LEVELS: readonly string[] = ['lite', 'full']
const ANTISLOP_LEVELS: readonly string[] = ['off', 'lite', 'full', 'ultra']

/**
 * Validates a config against the same rules the backend applies. Returns null
 * when the document is acceptable, or the reason to refuse it (surfaced to the
 * operator before the request is sent).
 */
export function validateTokenSaverConfig(config: TokenSaverConfig): string | null {
  for (const tool of TOKEN_SAVER_TOOLS) {
    const entry = config[tool]
    if (entry === undefined) continue
    const err = validateTool(tool, entry)
    if (err) return err
  }
  return tokenSaverSizeError(config)
}

function validateTool(tool: TokenSaverTool, entry: unknown): string | null {
  if (entry === null || typeof entry !== 'object' || Array.isArray(entry)) {
    return `tokenSaver.${tool} must be a JSON object`
  }
  if (ENABLE_ONLY_TOOLS.includes(tool)) {
    for (const field of Object.keys(entry as object)) {
      if (field !== 'enabled') {
        return `tokenSaver.${tool} accepts only an "enabled" boolean, got unknown field "${field}"`
      }
    }
    if (typeof (entry as EnableOnlyTool).enabled !== 'boolean') {
      return `tokenSaver.${tool}.enabled must be a boolean`
    }
    return null
  }
  switch (tool) {
    case 'rtk':
      return validateRtk(entry as RtkTool)
    case 'caveman':
      return validateCaveman(entry as CavemanTool)
    case 'ponytail':
      return validatePonytail(entry as PonytailTool)
    case 'adhd':
      return validateAdhd(entry as AdhdTool)
    case 'antislop':
      return validateAntislop(entry as AntislopTool)
    case 'systemPrompt':
      return validateSystemPrompt(entry as SystemPromptTool)
    case 'reaAllow':
      return validateReaAllow(entry as ReaAllowTool)
    case 'injectionGuard':
      return typeof (entry as InjectionGuardTool).enabled === 'boolean'
        ? null
        : 'tokenSaver.injectionGuard.enabled must be a boolean'
  }
  return null
}

function requireBool(value: unknown, path: string): string | null {
  return typeof value === 'boolean' ? null : `${path} must be a boolean`
}

function validateRtk(r: RtkTool): string | null {
  const b = requireBool(r.enabled, 'tokenSaver.rtk.enabled')
  if (b) return b
  if (r.mode !== undefined && !['simple', 'smart'].includes(r.mode)) {
    return 'tokenSaver.rtk.mode must be one of simple, smart'
  }
  if (r.intensity !== undefined && !['light', 'standard', 'aggressive'].includes(r.intensity)) {
    return 'tokenSaver.rtk.intensity must be one of light, standard, aggressive'
  }
  for (const [name, max] of [
    ['maxLines', 1_000_000],
    ['maxChars', 1_000_000_000],
  ] as const) {
    const v = r[name]
    if (v === undefined) continue
    if (!Number.isInteger(v) || v < 0 || v > max) {
      return `tokenSaver.rtk.${name} must be between 0 and ${max}`
    }
  }
  return requireBool(r.deduplicate ?? true, 'tokenSaver.rtk.deduplicate')
}

function validateCaveman(c: CavemanTool): string | null {
  const b = requireBool(c.enabled, 'tokenSaver.caveman.enabled')
  if (b) return b
  if (c.level !== undefined && !CAVEMAN_LEVELS.includes(c.level)) {
    return `tokenSaver.caveman.level must be one of ${CAVEMAN_LEVELS.join(', ')}`
  }
  return null
}

function validatePonytail(p: PonytailTool): string | null {
  const b = requireBool(p.enabled, 'tokenSaver.ponytail.enabled')
  if (b) return b
  if (p.level !== undefined && !PONYTAIL_LEVELS.includes(p.level)) {
    return `tokenSaver.ponytail.level must be one of ${PONYTAIL_LEVELS.join(', ')}`
  }
  return null
}

function validateAdhd(a: AdhdTool): string | null {
  const b = requireBool(a.enabled, 'tokenSaver.adhd.enabled')
  if (b) return b
  if (a.level !== undefined && !ADHD_LEVELS.includes(a.level)) {
    return `tokenSaver.adhd.level must be one of ${ADHD_LEVELS.join(', ')}`
  }
  return null
}

function validateAntislop(a: AntislopTool): string | null {
  if (!ANTISLOP_LEVELS.includes(a.level)) {
    return `tokenSaver.antislop.level must be one of ${ANTISLOP_LEVELS.join(', ')}`
  }
  return null
}

function validateSystemPrompt(s: SystemPromptTool): string | null {
  const b = requireBool(s.enabled, 'tokenSaver.systemPrompt.enabled')
  if (b) return b
  for (const field of ['prefix', 'suffix'] as const) {
    const v = s[field]
    if (v === undefined) continue
    if (typeof v !== 'string') return `tokenSaver.systemPrompt.${field} must be a string`
    if (v.length > 4096) return `tokenSaver.systemPrompt.${field} must be at most 4096 characters`
  }
  return null
}

function validateReaAllow(r: ReaAllowTool): string | null {
  if (r.allow === undefined) return null
  if (!Array.isArray(r.allow)) return 'tokenSaver.reaAllow.allow must be an array of strings'
  for (const v of r.allow) {
    if (typeof v !== 'string') return 'tokenSaver.reaAllow.allow must be an array of strings'
  }
  return null
}

/** Serialized size check, run last so the field errors surface first. */
export function tokenSaverSizeError(config: TokenSaverConfig): string | null {
  const doc = serializeTokenSaver(config)
  if (new TextEncoder().encode(doc).length > MAX_TOKEN_SAVER_BYTES) {
    return `tokenSaver must be at most ${MAX_TOKEN_SAVER_BYTES} bytes`
  }
  return null
}
