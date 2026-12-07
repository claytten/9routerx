// 9RouterX — ported & modified by https://github.com/yanstd888/ — https://t.me/aiclub_id
// The per-key token saver override is a COMPLETE config, not a diff. These tests
// pin the parse / serialize / validate contract the policy modal depends on,
// mirroring the backend gate in apikeys_tokensaver_validate.go.
import { describe, expect, it } from 'bun:test'
import {
  TOKEN_SAVER_TOOLS,
  type TokenSaverConfig,
  configFromGlobals,
  parseTokenSaver,
  serializeTokenSaver,
  validateTokenSaverConfig,
} from './tokenSaverConfig'

describe('TOKEN_SAVER_TOOLS', () => {
  it('names exactly the ten tools the backend accepts', () => {
    expect([...TOKEN_SAVER_TOOLS].sort()).toEqual([
      'adhd',
      'antislop',
      'caveman',
      'headroom',
      'injectionGuard',
      'ponytail',
      'reaAllow',
      'rtk',
      'semanticCache',
      'systemPrompt',
    ])
  })
})

describe('parseTokenSaver', () => {
  it('returns an empty config for an empty / absent value (inherit global)', () => {
    expect(parseTokenSaver('')).toEqual({})
    expect(parseTokenSaver(undefined)).toEqual({})
    expect(parseTokenSaver('   ')).toEqual({})
  })
  it('parses a stored document back into typed tools', () => {
    const cfg = parseTokenSaver('{"ponytail":{"enabled":true,"level":"ultra"},"adhd":{"enabled":false}}')
    expect(cfg.ponytail).toEqual({ enabled: true, level: 'ultra' })
    expect(cfg.adhd).toEqual({ enabled: false })
  })
  it('never throws on malformed JSON — returns empty so the caller seeds defaults', () => {
    expect(parseTokenSaver('not json at all')).toEqual({})
    expect(parseTokenSaver('null')).toEqual({})
    expect(parseTokenSaver('[1,2]')).toEqual({})
  })
})

describe('serializeTokenSaver', () => {
  it('round-trips a config through parse', () => {
    const cfg: TokenSaverConfig = {
      rtk: { enabled: true, intensity: 'light', maxLines: 120 },
      caveman: { enabled: true, level: 'full' },
    }
    expect(parseTokenSaver(serializeTokenSaver(cfg))).toEqual(cfg)
  })
  it('serializes an empty config to an empty JSON object', () => {
    expect(serializeTokenSaver({})).toBe('{}')
  })
})

describe('configFromGlobals', () => {
  it('maps the global vocabulary onto the per-key vocabulary', () => {
    const cfg = configFromGlobals({
      rtkEnabled: true,
      rtkMode: 'advance',
      rtkIntensity: 'minimal',
      cavemanEnabled: true,
      cavemanLevel: 'ultra',
      ponytailEnabled: true,
      ponytailLevel: 'lite',
      adhdEnabled: true,
      adhdLevel: 'full',
      antislopLevel: 'full',
      semanticCacheEnabled: true,
    })
    // advance -> smart, minimal -> light: the per-key doc uses the engine's own
    // vocabulary, which differs from the global settings spelling.
    expect(cfg.rtk).toMatchObject({ enabled: true, mode: 'smart', intensity: 'light' })
    expect(cfg.caveman).toMatchObject({ enabled: true, level: 'ultra' })
    expect(cfg.ponytail).toMatchObject({ enabled: true, level: 'lite' })
    expect(cfg.adhd).toMatchObject({ enabled: true, level: 'full' })
    expect(cfg.antislop).toMatchObject({ level: 'full' })
    // Shared-state tools seed only the switch from global; capacity is global.
    expect(cfg.semanticCache).toEqual({ enabled: true })
  })
  it('disables every tool when the globals are empty', () => {
    const cfg = configFromGlobals({})
    expect(cfg.rtk?.enabled).toBe(false)
    expect(cfg.caveman?.enabled).toBe(false)
    expect(cfg.ponytail?.enabled).toBe(false)
    expect(cfg.adhd?.enabled).toBe(false)
    expect(cfg.antislop?.level).toBe('off')
    expect(cfg.injectionGuard?.enabled).toBe(false)
  })
  it('includes a slot for every tool so the operator sees the full set', () => {
    const cfg = configFromGlobals({})
    for (const tool of TOKEN_SAVER_TOOLS) {
      expect(cfg[tool]).toBeDefined()
    }
  })
})

describe('validateTokenSaverConfig', () => {
  it('accepts a well-formed config', () => {
    expect(validateTokenSaverConfig({ ponytail: { enabled: true, level: 'ultra' } })).toBeNull()
  })
  it('rejects a bad enum value', () => {
    // adhd only allows lite|full, so ultra is refused.
    const illegal = { adhd: { enabled: true, level: 'ultra' } } as unknown as TokenSaverConfig
    expect(validateTokenSaverConfig(illegal)).toContain('adhd.level')
  })
  it('rejects a negative number', () => {
    const illegal = { rtk: { enabled: true, maxLines: -5 } }
    expect(validateTokenSaverConfig(illegal)).toContain('maxLines')
  })
  it('rejects an extra field on an enable-only tool', () => {
    const illegal = { semanticCache: { enabled: true, ttl: 99 } } as unknown as TokenSaverConfig
    expect(validateTokenSaverConfig(illegal)).toContain('semanticCache')
  })
  it('rejects a document larger than 8 KB', () => {
    // Every field is under its own 4096 cap, but together they overflow the
    // whole-document ceiling — the size gate is what has to catch this one.
    const filler = 'x'.repeat(4000)
    const illegal: TokenSaverConfig = {
      systemPrompt: { enabled: true, prefix: filler, suffix: filler },
      caveman: { enabled: true, preserveKeywords: filler },
    }
    expect(validateTokenSaverConfig(illegal)).toContain('8192')
  })
})
