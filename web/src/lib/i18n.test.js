import { describe, expect, it } from 'vitest'
import en from '../locales/en.js'
import es from '../locales/es.js'
import ca from '../locales/ca.js'
import { detectLang, interpolate, setLang, t, tn } from './i18n.svelte.js'

const placeholders = (s) => [...s.matchAll(/\{(\w+)\}/g)].map((m) => m[1]).sort()

describe('locales', () => {
  for (const [name, d] of Object.entries({ es, ca })) {
    it(`${name} has exactly the keys of en`, () => {
      expect(Object.keys(d).sort()).toEqual(Object.keys(en).sort())
    })
    it(`${name} keeps every {placeholder}`, () => {
      for (const k of Object.keys(en)) expect(placeholders(d[k]), k).toEqual(placeholders(en[k]))
    })
    it(`${name} has no empty strings`, () => {
      for (const [k, v] of Object.entries(d)) expect(v.trim(), k).not.toBe('')
    })
  }
})

describe('home taglines', () => {
  for (const [name, d] of Object.entries({ en, es, ca })) {
    it(`${name} highlight ends each tagline`, () => {
      for (let i = 1; d[`home.title.${i}`]; i++) expect(d[`home.title.${i}`].endsWith(d[`home.hl.${i}`])).toBe(true)
    })
  }
})

describe('i18n', () => {
  it('detects the language', () => {
    expect(detectLang('ca', ['en-US'])).toBe('ca')
    expect(detectLang(null, ['fr-FR', 'es-ES'])).toBe('es')
    expect(detectLang(null, ['ca'])).toBe('ca')
    expect(detectLang('xx', [])).toBe('en')
  })
  it('interpolates and leaves unknown placeholders alone', () => {
    expect(interpolate('a {x} b {y}', { x: 1 })).toBe('a 1 b {y}')
  })
  it('switches language and falls back to the key', () => {
    setLang('es')
    expect(t('home.check')).toBe('Consultar')
    setLang('xx') // ignored
    expect(t('home.check')).toBe('Consultar')
    expect(t('no.such.key')).toBe('no.such.key')
    setLang('en')
  })
  it('picks plural forms', () => {
    setLang('en')
    expect(tn('bike.reports', 1)).toBe('1 recent report')
    expect(tn('bike.reports', 3)).toBe('3 recent reports')
    setLang('ca')
    expect(tn('ago.day', 1)).toBe('fa 1 dia')
    expect(tn('ago.day', 2)).toBe('fa 2 dies')
    setLang('en')
  })
})
