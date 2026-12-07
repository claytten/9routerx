// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
import { describe, expect, it } from 'bun:test'
import { TOKEN_SAVER_TOOLS, tokenSaverChip, tokenSaverChips } from './tokenSaverTools'

const TOOL_IDS = [
  'rtk',
  'cavemanInput',
  'caveman',
  'cavemanBypass',
  'ponytail',
  'adhd',
  'antislop',
  'headroom',
  'systemPrompt',
  'keySystemPrompt',
  'injectionGuard',
]

describe('TOKEN_SAVER_TOOLS', () => {
  it('covers every tool id the backend emits', () => {
    for (const id of TOOL_IDS) {
      expect(TOKEN_SAVER_TOOLS[id]?.label).toBeTruthy()
    }
  })
})

describe('tokenSaverChip', () => {
  it.each(TOOL_IDS)('maps %s to a friendly label', (id) => {
    const chip = tokenSaverChip({ tool: id })
    expect(chip.label).toBe(TOKEN_SAVER_TOOLS[id].label)
    expect(chip.label).not.toBe(id)
  })

  it('falls back to the raw id for an unknown tool', () => {
    expect(tokenSaverChip({ tool: 'futureTool' })).toMatchObject({
      tool: 'futureTool',
      label: 'futureTool',
      icon: undefined,
    })
  })

  it('carries level, detail and RTK savings through', () => {
    expect(
      tokenSaverChip({ tool: 'rtk', level: 'full', detail: 'compressed', savedTokens: 120, savedPercent: 18 })
    ).toMatchObject({ label: 'RTK', level: 'full', detail: 'compressed', savedTokens: 120, savedPercent: 18 })
  })
})

describe('tokenSaverChips', () => {
  it('renders no section for an absent or empty trace', () => {
    expect(tokenSaverChips(undefined)).toEqual([])
    expect(tokenSaverChips([])).toEqual([])
  })

  it('keeps the backend execution order', () => {
    const chips = tokenSaverChips([
      { tool: 'rtk', savedTokens: 10 },
      { tool: 'caveman', level: 'full' },
      { tool: 'injectionGuard' },
    ])
    expect(chips.map((c) => c.tool)).toEqual(['rtk', 'caveman', 'injectionGuard'])
  })

  it('keeps distinct levels of the same tool but drops exact duplicates', () => {
    const chips = tokenSaverChips([
      { tool: 'caveman', level: 'full' },
      { tool: 'caveman', level: 'full' },
      { tool: 'caveman', level: 'lite' },
    ])
    expect(chips.map((c) => c.level)).toEqual(['full', 'lite'])
  })
})
