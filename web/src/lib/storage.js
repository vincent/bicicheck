// Everything the app remembers lives in localStorage; the server keeps nothing
// that links a report to a person.
//   pending_reports: scans waiting for their report  [{bike_id, token, scanned_at, due_at}]
//   reports:         the user's own report history   [{bike_id, score, comment, at}]
//   outbox:          reports that could not be sent  [{token, score, comment, at, tries}]
const TOKEN_LIFETIME_MS = 2 * 60 * 60 * 1000 // server rejects tokens older than 2 h
export const REPORT_DELAY_MS = 10 * 60 * 1000

function read(key) {
  try {
    const v = JSON.parse(localStorage.getItem(key))
    return Array.isArray(v) ? v : []
  } catch {
    return []
  }
}

function write(key, value) {
  try {
    localStorage.setItem(key, JSON.stringify(value))
  } catch {
    /* storage full or blocked: the app keeps working without persistence */
  }
}

// --- pending scans ---------------------------------------------------------

export function listPending(now = Date.now()) {
  return read('pending_reports').filter((p) => now - p.scanned_at < TOKEN_LIFETIME_MS)
}

export function addPending({ bike_id, token }, now = Date.now()) {
  const others = listPending(now).filter((p) => p.bike_id !== bike_id)
  const entry = { bike_id, token, scanned_at: now, due_at: now + REPORT_DELAY_MS }
  write('pending_reports', [...others, entry].slice(-20))
  return entry
}

export function removePending(token) {
  write('pending_reports', read('pending_reports').filter((p) => p.token !== token))
}

export function findPending(bikeId, now = Date.now()) {
  return listPending(now).findLast((p) => p.bike_id === bikeId)
}

// --- history ---------------------------------------------------------------

export function listHistory() {
  return read('reports')
}

// Mirrors the server's one-report-per-bike-per-device window.
export const REPORT_GUARD_MS = 48 * 60 * 60 * 1000

// The rider's latest report on this bike, if recent enough to still matter.
export function lastReport(bikeId, now = Date.now()) {
  return listHistory().findLast((r) => r.bike_id === bikeId && now - r.at < REPORT_GUARD_MS)
}

export function addHistory({ bike_id, score, comment }, now = Date.now()) {
  write('reports', [...read('reports'), { bike_id, score, comment, at: now }].slice(-200))
}

// --- outbox ----------------------------------------------------------------

export const MAX_TRIES = 5

export function listOutbox(now = Date.now()) {
  return read('outbox').filter((o) => now - o.at < TOKEN_LIFETIME_MS && o.tries < MAX_TRIES)
}

export function saveOutbox(items) {
  write('outbox', items)
}
