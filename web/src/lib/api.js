import { deviceId } from './device.js'

async function call(path, opts) {
  const res = await fetch(path, opts)
  const body = await res.json().catch(() => ({}))
  if (!res.ok) throw Object.assign(new Error(body.error || res.statusText), { status: res.status })
  return body
}

// Opening a bike page counts as a scan: it returns the status and a one-time token.
export function scan(bikeId) {
  return call('/api/scan', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ bike_id: bikeId, device_id: deviceId() }),
  })
}

export function bikeStatus(bikeId) {
  return call(`/api/bikes/${encodeURIComponent(bikeId)}/status`)
}

// First name wins: resolves {name}; rejects with status 400 (not allowed),
// 409 (already named) or 403/410 (scan token problem).
export function nameBike(bikeId, name, scanToken) {
  return call(`/api/bikes/${encodeURIComponent(bikeId)}/name`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ name, scan_token: scanToken, device_id: deviceId() }),
  })
}
