import { t, tn } from './i18n.svelte.js'

// "5 min ago" in the current language.
export function ago(unixSeconds, nowMs = Date.now()) {
  const s = Math.max(0, Math.round(nowMs / 1000 - unixSeconds))
  if (s < 90) return t('ago.now')
  const m = Math.round(s / 60)
  if (m < 90) return t('ago.min', { n: m })
  const h = Math.round(m / 60)
  if (h < 36) return t('ago.hour', { n: h })
  return tn('ago.day', Math.round(h / 24))
}
