<script>
  import Scanner from '../components/Scanner.svelte'
  import { parseQr, parseManual } from '../lib/parseQr.js'
  import { navigate } from '../lib/router.svelte.js'
  import { t } from '../lib/i18n.svelte.js'

  let manual = $state('')
  // Keep the message key, not the text, so it follows a language switch.
  let errorKey = $state('')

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

<h1>{t('home.title')}</h1>
<p class="muted">{t('home.intro')}</p>

<Scanner {onScan} />

{#if errorKey}<p class="error" role="alert">{t(errorKey)}</p>{/if}

<form onsubmit={submit}>
  <label for="num">{t('home.manual')}</label>
  <div class="row">
    <input id="num" bind:value={manual} inputmode="text" autocomplete="off" maxlength="32" />
    <button type="submit">{t('home.check')}</button>
  </div>
</form>
