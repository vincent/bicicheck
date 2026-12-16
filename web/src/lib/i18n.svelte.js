import en from '../locales/en.js'
import es from '../locales/es.js'
import ca from '../locales/ca.js'

export const LANGS = { en: 'English', es: 'Español', ca: 'Català' }
const dicts = { en, es, ca }

// Saved choice first, then the browser's language list, then English.
export function detectLang(saved, browserLangs = []) {
  if (saved in dicts) return saved
  for (const l of browserLangs) {
    const code = String(l).slice(0, 2).toLowerCase()
    if (code in dicts) return code
  }
  return 'en'
}

function initial() {
  let saved = null
  try {
    saved = localStorage.getItem('lang')
  } catch {
    /* no storage */
  }
  return detectLang(saved, typeof navigator !== 'undefined' ? navigator.languages : [])
}

export const i18n = $state({ lang: initial() })

function apply(lang) {
  if (typeof document !== 'undefined') document.documentElement.lang = lang
}
apply(i18n.lang)

export function setLang(lang) {
  if (!(lang in dicts)) return
  i18n.lang = lang
  apply(lang)
  try {
    localStorage.setItem('lang', lang)
  } catch {
    /* no storage */
  }
}

export function interpolate(text, params = {}) {
  return text.replace(/\{(\w+)\}/g, (m, k) => (k in params ? String(params[k]) : m))
}

// Reading i18n.lang here makes every template that calls t() re-render on a language switch.
export function t(key, params) {
  return interpolate(dicts[i18n.lang][key] ?? en[key] ?? key, params)
}

// Plural-aware: looks up `key.one` / `key.other` (CLDR categories) for the count.
export function tn(key, n, params = {}) {
  const cat = new Intl.PluralRules(i18n.lang).select(n)
  const k = `${key}.${cat}`
  return t(k in dicts[i18n.lang] || k in en ? k : `${key}.other`, { n, ...params })
}
