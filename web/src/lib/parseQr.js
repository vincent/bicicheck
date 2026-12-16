// Extracts a bike id from whatever the official Bicing QR code encodes.
// The real format is NOT confirmed yet (see plan, "Open items"), so this is
// deliberately permissive: a bare id, a URL ending in an id, or a URL with an
// id-like query parameter. Returns null when nothing usable is found.
const ID = /^[A-Za-z0-9-]{1,32}$/
const PARAMS = ['bike', 'bike_id', 'bikeId', 'id', 'code', 'number']

export function parseQr(text) {
  const raw = String(text ?? '').trim()
  if (!raw) return null
  if (ID.test(raw)) return raw

  let url
  try {
    url = new URL(raw)
  } catch {
    return null
  }
  for (const p of PARAMS) {
    const v = url.searchParams.get(p)
    if (v && ID.test(v)) return v
  }
  const last = url.pathname.split('/').filter(Boolean).pop()
  return last && ID.test(last) ? last : null
}

// Validates what a user typed by hand.
export function parseManual(text) {
  const v = String(text ?? '').trim()
  return ID.test(v) ? v : null
}
