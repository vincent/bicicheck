import { deviceId } from './device.js'
import { addHistory, listOutbox, removePending, saveOutbox } from './storage.js'

// Resolves 'done' when the server answered (whatever it decided) and 'retry'
// when the report may not have arrived (network error, 5xx).
async function send(item, fetchFn) {
  try {
    const res = await fetchFn('/api/reports', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        scan_token: item.token,
        device_id: deviceId(),
        score: item.score,
        comment: item.comment,
      }),
    })
    return res.status >= 500 ? 'retry' : 'done'
  } catch {
    return 'retry'
  }
}

// Saves the report locally, then tries to send it. Never throws and never
// reports failure: the UI says "ok thank you" either way.
export async function submitReport({ bikeId, token, score, comment }, fetchFn = fetch, now = Date.now()) {
  addHistory({ bike_id: bikeId, score, comment }, now)
  if (!token) return
  removePending(token)
  const item = { token, score, comment, at: now, tries: 0 }
  if ((await send(item, fetchFn)) === 'retry') {
    saveOutbox([...listOutbox(now), { ...item, tries: 1 }])
  }
}

let flushing = false

// Retries queued reports. Safe to call often (app start, 'online' event).
export async function flushOutbox(fetchFn = fetch, now = Date.now()) {
  if (flushing) return
  flushing = true
  try {
    const kept = []
    for (const item of listOutbox(now)) {
      if ((await send(item, fetchFn)) === 'retry') kept.push({ ...item, tries: item.tries + 1 })
    }
    saveOutbox(kept.filter((o) => o.tries < 5))
  } finally {
    flushing = false
  }
}
