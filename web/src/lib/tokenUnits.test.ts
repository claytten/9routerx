import { describe, expect, it } from 'bun:test'
import { formatTokenAmount } from './tokenUnits'

describe('formatTokenAmount', () => {
  it('writes a count back as the scale it was typed in', () => {
    expect(formatTokenAmount(1_000_000)).toBe('1M')
    expect(formatTokenAmount(2_500_000)).toBe('2.5M')
    expect(formatTokenAmount(500_000)).toBe('500K')
    expect(formatTokenAmount(1_000_000_000)).toBe('1B')
    expect(formatTokenAmount(1_000_000_000_000)).toBe('1T')
  })

  it('writes a small count out in full', () => {
    expect(formatTokenAmount(500)).toBe('500')
  })

  it('writes nothing for an unset budget', () => {
    expect(formatTokenAmount(0)).toBe('')
  })
})
