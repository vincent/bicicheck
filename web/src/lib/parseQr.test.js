import { describe, expect, it } from 'vitest'
import { parseManual, parseQr } from './parseQr.js'

describe('parseQr', () => {
  it('accepts a bare id', () => expect(parseQr(' 1234 ')).toBe('1234'))
  it('takes the last path segment of a URL', () =>
    expect(parseQr('https://example.com/bike/5678')).toBe('5678'))
  it('prefers a query parameter', () =>
    expect(parseQr('https://example.com/x/unlock?bike=42&z=1')).toBe('42'))
  it('rejects junk', () => {
    for (const s of ['', null, undefined, 'hello world', 'https://example.com/', '<script>'])
      expect(parseQr(s)).toBeNull()
  })
  it('rejects ids that are too long', () => expect(parseQr('9'.repeat(33))).toBeNull())
})

describe('parseManual', () => {
  it('validates typed ids', () => {
    expect(parseManual(' 77 ')).toBe('77')
    expect(parseManual('7 7')).toBeNull()
    expect(parseManual('')).toBeNull()
  })
})
