<script>
  import Scanner from '../components/Scanner.svelte'
  import { parseQr, parseManual } from '../lib/parseQr.js'
  import { navigate } from '../lib/router.svelte.js'
  import { t } from '../lib/i18n.svelte.js'

  let manual = $state('')
  // Keep the message key, not the text, so it follows a language switch.
  let errorKey = $state('')

  // One random tagline per page load; the index is shared across languages.
  const TAGLINES = 8
  const pick = 1 + Math.floor(Math.random() * TAGLINES)

  // Highlight the closing words of the title in brand red.
  const title = $derived.by(() => {
    const full = t(`home.title.${pick}`), hl = t(`home.hl.${pick}`)
    return full.endsWith(hl) ? [full.slice(0, -hl.length), hl] : [full, '']
  })

  function onScan(text) {
    const id = parseQr(text)
    if (!id) {
      errorKey = 'home.badqr'
      return false
    }
    navigate(`/b/${id}`)
    return true
  }

  function submit(e) {
    e.preventDefault()
    const id = parseManual(manual)
    if (!id) {
      errorKey = 'home.badnumber'
      return
    }
    navigate(`/b/${id}`)
  }
</script>

<h1>{title[0]}<em>{title[1]}</em></h1>
<p class="muted">{t('home.intro')}</p>

<Scanner {onScan} />

{#if errorKey}<p class="error" role="alert">{t(errorKey)}</p>{/if}

<form onsubmit={submit}>
  <label class="field" for="num">{t('home.manual')}</label>
  <p class="hint">{t('home.manualHint')}</p>
  <div class="row">
    <input id="num" bind:value={manual} inputmode="text" autocomplete="off" maxlength="32" placeholder={t('home.placeholder')} />
    <button type="submit" class="dark icon-btn" aria-label={t('home.check')}>
      <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M5 12h14M13 6l6 6-6 6" /></svg>
    </button>
  </div>
</form>
