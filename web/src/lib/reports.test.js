import { beforeEach, describe, expect, it, vi } from 'vitest'

const mem = new Map()
globalThis.localStorage = {
  getItem: (k) => (mem.has(k) ? mem.get(k) : null),
  setItem: (k, v) => mem.set(k, String(v)),
  removeItem: (k) => mem.delete(k),
}

const { addPending, findPending, listPending, listHistory, listOutbox, lastReport, addHistory, REPORT_GUARD_MS, REPORT_DELAY_MS } = await import('./storage.js')
const { submitReport, flushOutbox } = await import('./reports.js')

const ok = () => Promise.resolve({ status: 204 })
beforeEach(() => mem.clear())

describe('pending scans', () => {
  it('keeps one entry per bike and expires after 2 h', () => {
    const t0 = 1_000_000
    addPending({ bike_id: '1', token: 'a' }, t0)
    addPending({ bike_id: '1', token: 'b' }, t0 + 1000)
    expect(listPending(t0 + 2000).map((p) => p.token)).toEqual(['b'])
    expect(findPending('1', t0 + 2000).due_at).toBe(t0 + 1000 + REPORT_DELAY_MS)
    expect(listPending(t0 + 3 * 3600_000)).toEqual([])
  })
  it('survives corrupt storage', () => {
    mem.set('pending_reports', '{not json')
    expect(listPending()).toEqual([])
  })
})

describe('submitReport', () => {
  it('stores history, clears the pending scan and posts once', async () => {
    addPending({ bike_id: '9', token: 'tok' })
    const f = vi.fn(ok)
    await submitReport({ bikeId: '9', token: 'tok', score: 4, comment: 'fine' }, f)
    expect(f).toHaveBeenCalledOnce()
    expect(JSON.parse(f.mock.calls[0][1].body)).toMatchObject({ scan_token: 'tok', score: 4, comment: 'fine' })
    expect(listHistory()).toHaveLength(1)
    expect(listPending()).toEqual([])
    expect(listOutbox()).toEqual([])
  })
  it('does not queue a report the server answered, even with a 4xx', async () => {
    await submitReport({ bikeId: '9', token: 'tok', score: 4, comment: '' }, () => Promise.resolve({ status: 400 }))
    expect(listOutbox()).toEqual([])
  })
  it('queues on network error and delivers later', async () => {
    await submitReport({ bikeId: '9', token: 'tok', score: 2, comment: '' }, () => Promise.reject(new Error('offline')))
    expect(listHistory()).toHaveLength(1)
    expect(listOutbox()).toHaveLength(1)
    const f = vi.fn(ok)
    await flushOutbox(f)
    expect(f).toHaveBeenCalledOnce()
    expect(listOutbox()).toEqual([])
  })
  it('gives up after repeated failures', async () => {
    await submitReport({ bikeId: '9', token: 'tok', score: 2, comment: '' }, () => Promise.reject(new Error('x')))
    for (let i = 0; i < 6; i++) await flushOutbox(() => Promise.resolve({ status: 503 }))
    expect(listOutbox()).toEqual([])
  })
  it('keeps the report locally when there is no token', async () => {
    const f = vi.fn(ok)
    await submitReport({ bikeId: '9', token: null, score: 3, comment: '' }, f)
    expect(f).not.toHaveBeenCalled()
    expect(listHistory()).toHaveLength(1)
  })
})

describe('lastReport', () => {
  const t0 = 1_700_000_000_000
  it('returns the newest report for that bike only, within the guard window', () => {
    addHistory({ bike_id: '1', score: 1, comment: '' }, t0)
    addHistory({ bike_id: '1', score: 5, comment: '' }, t0 + 1000)
    addHistory({ bike_id: '2', score: 3, comment: '' }, t0 + 2000)
    expect(lastReport('1', t0 + 5000).score).toBe(5)
    expect(lastReport('3', t0 + 5000)).toBeUndefined()
    expect(lastReport('1', t0 + 1000 + REPORT_GUARD_MS)).toBeUndefined()
  })
})
