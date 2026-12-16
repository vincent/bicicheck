<script>
  import { submitReport } from '../lib/reports.js'
  import { findPending } from '../lib/storage.js'
  import { t } from '../lib/i18n.svelte.js'

  let { id, token } = $props()

  // The notification link carries the token; opening the page by hand falls back
  // to the pending scan stored on this device.
  const tok = $derived(token || findPending(id)?.token || null)

  let score = $state(0)
  let comment = $state('')
  let done = $state(false)

  async function submit(e) {
    e.preventDefault()
    if (!score) return
    // Shown whatever happens next: the server may decline, and we never say so.
    done = true
    await submitReport({ bikeId: id, token: tok, score, comment: comment.trim() })
  }
</script>

{#if done}
  <h1>{t('report.thanks')}</h1>
  <a href="/" data-link class="button">{t('report.another')}</a>
{:else}
  <h1>{t('report.title', { id })}</h1>
  <form onsubmit={submit}>
    <fieldset>
      <legend>{t('report.condition')}</legend>
      <div class="stars">
        {#each [1, 2, 3, 4, 5] as n}
          <label class:on={n <= score}>
            <input type="radio" name="score" value={n} bind:group={score} />
            <span aria-hidden="true">{n <= score ? '★' : '☆'}</span>
            <span class="sr">{t('report.score', { n })}</span>
          </label>
        {/each}
      </div>
      <p class="muted">{t('report.scale')}</p>
    </fieldset>

    <label for="c">{t('report.comment')}</label>
    <textarea id="c" bind:value={comment} maxlength="500" rows="3"></textarea>

    <button type="submit" disabled={!score}>{t('report.send')}</button>
  </form>
{/if}
