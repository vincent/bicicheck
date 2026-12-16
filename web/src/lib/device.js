// A random id kept on the device; it is never sent in clear text to be stored
// (the server only keeps a keyed hash, deleted after 2 days).
const KEY = 'device_id'

export function deviceId() {
  let id = localStorage.getItem(KEY)
  if (!id) {
    id = crypto.randomUUID()
    localStorage.setItem(KEY, id)
  }
  return id
}
