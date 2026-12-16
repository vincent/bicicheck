<script>
  import { onMount } from 'svelte'
  import QrScanner from 'qr-scanner'
  import { t } from '../lib/i18n.svelte.js'

  // onScan(text) returns true when the text was accepted (scanner then stops).
  let { onScan } = $props()

  let video
  let state = $state('idle') // idle | starting | running | denied | unavailable
  let scanner
  let lastText = ''
  let lastAt = 0

  async function start() {
    if (!(await QrScanner.hasCamera())) {
      state = 'unavailable'
      return
    }
    state = 'starting'
    scanner = new QrScanner(
      video,
      (r) => {
        // Don't spam the same rejected code while it stays in view.
        const now = Date.now()
        if (r.data === lastText && now - lastAt < 3000) return
        lastText = r.data
        lastAt = now
        if (onScan(r.data)) scanner?.stop()
      },
      { preferredCamera: 'environment', highlightScanRegion: true, returnDetailedScanResult: true },
    )
    try {
      await scanner.start()
      state = 'running'
    } catch {
      state = 'denied'
    }
  }

  onMount(() => () => scanner?.destroy())
</script>

<div class="scanner">
  <!-- svelte-ignore a11y_media_has_caption -->
  <video bind:this={video} playsinline muted class:hidden={state !== 'running'}></video>
  {#if state === 'idle' || state === 'starting'}
    <button type="button" class="scan" onclick={start} disabled={state === 'starting'}>
      <span class="tile" aria-hidden="true">
        <svg width="26" height="26" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="M4 8V6a2 2 0 012-2h2M16 4h2a2 2 0 012 2v2M20 16v2a2 2 0 01-2 2h-2M8 20H6a2 2 0 01-2-2v-2M8 12h8" /></svg>
      </span>
      <span>
        <span class="title">{state === 'starting' ? t('home.starting') : t('home.scan')}</span>
        <span class="sub">{t('home.scanHint')}</span>
      </span>
    </button>
  {:else if state === 'denied'}
    <p class="error" role="alert">{t('home.denied')}</p>
  {:else if state === 'unavailable'}
    <p class="muted">{t('home.nocamera')}</p>
  {/if}
</div>
