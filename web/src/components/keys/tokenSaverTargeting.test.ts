// 9RouterX — ported & modified by https://github.com/yanstd888/ — https://t.me/aiclub_id
// The Token Saver targeting panel writes a tool's settings onto many keys at
// once. These tests pin the two things the panel must never get wrong: only
// ACTIVE keys are ever written, and a failed write stays visible.
import { describe, expect, it } from 'bun:test'
import type { APIKey } from '../../api/client'
import {
  activeEligibleKeys,
  computeWritePlan,
  keysWithToolEnabled,
} from './tokenSaverTargeting'
import type { TokenSaverConfig } from './tokenSaverConfig'

function key(id: string, isActive: number, tokenSaver?: string): APIKey {
  return {
    id,
    key: `sk-${id}`,
    name: id,
    machineId: null,
    isActive,
    createdAt: '2026-01-01T00:00:00Z',
    tokenSaver,
  }
}

describe('activeEligibleKeys', () => {
  it('keeps only ACTIVE keys', () => {
    const keys = [key('a', 1), key('b', 0), key('c', 1)]
    expect(activeEligibleKeys(keys).map((k) => k.id)).toEqual(['a', 'c'])
  })
  it('never writes an inactive key, no matter what the operator selected', () => {
    const keys = [key('paused', 0)]
    expect(activeEligibleKeys(keys)).toEqual([])
  })
})

describe('computeWritePlan', () => {
  const keys = [key('a', 1), key('b', 1), key('c', 1), key('off', 0)]
  const tool: keyof TokenSaverConfig = 'ponytail'
  const on = { enabled: true, level: 'full' as const }
  const off = { enabled: false, level: 'full' as const }

  it('all mode: applies the tool\'s explicit ON to every eligible key', () => {
    const plan = computeWritePlan(keys, 'all', [], tool, on, off)
    expect(plan.writes.map((w) => w.id)).toEqual(['a', 'b', 'c'])
    for (const w of plan.writes) {
      expect(JSON.parse(w.tokenSaver).ponytail.enabled).toBe(true)
    }
  })
  it('all mode skips the inactive key entirely', () => {
    const plan = computeWritePlan(keys, 'all', [], tool, on, off)
    expect(plan.writes.find((w) => w.id === 'off')).toBeUndefined()
  })
  it('selected mode: ON for the selected keys, explicit OFF for the other eligible keys', () => {
    const plan = computeWritePlan(keys, 'selected', ['a', 'off'], tool, on, off)
    const a = plan.writes.find((w) => w.id === 'a')!
    const b = plan.writes.find((w) => w.id === 'b')!
    expect(JSON.parse(a.tokenSaver).ponytail.enabled).toBe(true)
    expect(JSON.parse(b.tokenSaver).ponytail.enabled).toBe(false)
    // The inactive selection never appears.
    expect(plan.writes.find((w) => w.id === 'off')).toBeUndefined()
  })
  it('preserves each key\'s other tools when rewriting one', () => {
    const withCaveman = [
      key('a', 1, JSON.stringify({ caveman: { enabled: true, level: 'full' } })),
    ]
    const plan = computeWritePlan(withCaveman, 'all', [], tool, on, off)
    const doc = JSON.parse(plan.writes[0].tokenSaver)
    expect(doc.caveman).toEqual({ enabled: true, level: 'full' })
    expect(doc.ponytail).toEqual({ enabled: true, level: 'full' })
  })
  it('selected mode with nothing selected applies OFF to every eligible key', () => {
    const plan = computeWritePlan(keys, 'selected', [], tool, on, off)
    expect(plan.writes.map((w) => w.id)).toEqual(['a', 'b', 'c'])
    for (const w of plan.writes) {
      expect(JSON.parse(w.tokenSaver).ponytail.enabled).toBe(false)
    }
  })
})

describe('keysWithToolEnabled', () => {
  it('lists every eligible key whose saved doc enables that tool', () => {
    const keys = [
      key('on1', 1, JSON.stringify({ ponytail: { enabled: true } })),
      key('on2', 1, JSON.stringify({ ponytail: { enabled: true, level: 'ultra' } })),
      key('off', 1, JSON.stringify({ ponytail: { enabled: false } })),
      key('absent', 1, JSON.stringify({ adhd: { enabled: true } })),
      key('inactive-on', 0, JSON.stringify({ ponytail: { enabled: true } })),
      key('empty', 1, ''),
    ]
    const ids = keysWithToolEnabled(keys, 'ponytail').map((k) => k.id)
    expect(ids.sort()).toEqual(['on1', 'on2'])
  })
  it('handles malformed stored JSON without throwing', () => {
    const keys = [key('bad', 1, 'not json')]
    expect(keysWithToolEnabled(keys, 'ponytail')).toEqual([])
  })
  it('works for the enable-only tools', () => {
    const keys = [key('a', 1, JSON.stringify({ headroom: { enabled: true } }))]
    expect(keysWithToolEnabled(keys, 'headroom').map((k) => k.id)).toEqual(['a'])
  })
  it('antislop: a non-off level counts as on, off or missing counts as off', () => {
    const keys = [
      key('full', 1, JSON.stringify({ antislop: { level: 'full' } })),
      key('off', 1, JSON.stringify({ antislop: { level: 'off' } })),
      key('absent', 1, JSON.stringify({ antislop: {} })),
      key('none', 1, ''),
    ]
    expect(keysWithToolEnabled(keys, 'antislop').map((k) => k.id)).toEqual(['full'])
  })
  it('reaAllow: a non-empty allow list counts as on, empty or missing counts as off', () => {
    const keys = [
      key('set', 1, JSON.stringify({ reaAllow: { allow: ['x'] } })),
      key('empty', 1, JSON.stringify({ reaAllow: { allow: [] } })),
      key('absent', 1, JSON.stringify({ reaAllow: {} })),
      key('none', 1, ''),
    ]
    expect(keysWithToolEnabled(keys, 'reaAllow').map((k) => k.id)).toEqual(['set'])
  })
})

describe('enable-only tools in a write plan', () => {
  it('writes only the switch for a shared-state tool, never capacity fields', () => {
    const keys = [key('a', 1, JSON.stringify({ headroom: { enabled: false } }))]
    const plan = computeWritePlan(keys, 'all', [], 'headroom', { enabled: true }, { enabled: false })
    expect(JSON.parse(plan.writes[0].tokenSaver)).toEqual({
      headroom: { enabled: true },
    })
  })
})
