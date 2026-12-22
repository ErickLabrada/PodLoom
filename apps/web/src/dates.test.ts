import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { formatDay } from './dates'

describe('formatDay', () => {
  beforeEach(() => vi.useFakeTimers({ now: new Date(2026, 11, 21) }))
  afterEach(() => vi.useRealTimers())

  it('leaves the year out for days that are near', () => {
    expect(formatDay('2026-12-18')).not.toMatch(/202/)
    expect(formatDay('2027-01-08')).not.toMatch(/202/)
  })

  it('says the year when the day could be mistaken for a nearer one', () => {
    expect(formatDay('2027-11-08')).toMatch(/2027/)
    expect(formatDay('2025-12-30')).toMatch(/2025/)
  })
})
