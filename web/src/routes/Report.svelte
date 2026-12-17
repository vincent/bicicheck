<script>
  import { submitReport } from '../lib/reports.js'
  import { bikeStatus, nameBike } from '../lib/api.js'
  import { findPending } from '../lib/storage.js'
  import { t } from '../lib/i18n.svelte.js'
  import Face from '../components/Face.svelte'
  import { FACE_SCORE } from '../lib/mood.js'

  let { id, token } = $props()

  // The notification link carries the token; opening the page by hand falls back
  // to the pending scan stored on this device.
  const tok = $derived(token || findPending(id)?.token || null)

  let score = $state(0)
  let comment = $state('')
  let done = $state(false)

  // Optional: name the bike, only offered while it has no name (first name wins).
  let unnamed = $state(false)
  let nameInput = $state('')
  let nameErrorKey = $state('')

  $effect(() => {
    if (!tok) return
    bikeStatus(id)
      .then((s) => (unnamed = !s.bike.name))
      .catch(() => {})
  })

  async function submit(e) {
    e.preventDefault()
    if (!score) return
    nameErrorKey = ''
    if (unnamed && nameInput.trim()) {
      try {
        await nameBike(id, nameInput, tok)
      } catch (err) {
        // A bad name is the rider's to fix; anything else must not block the report.
        if (err.status === 400) {
          nameErrorKey = 'name.invalid'
          return
        }
      }
    }
    // Shown whatever happens next: the server may decline, and we never say so.
    done = true
    await submitReport({ bikeId: id, token: tok, score, comment: comment.trim() })
  }
</script>

{#if done}
  <h1>{t('report.thanks')}</h1>
  <a href="/" data-link class="button big" style="margin-top: 1rem">{t('report.another')}</a>
{:else}
  <h1>{t('report.title')}</h1>
  <form onsubmit={submit} style="margin-top: 0">
    <fieldset class="picker">
      <legend class="sr">{t('report.title')}</legend>
      {#each Object.entries(FACE_SCORE) as [face, n]}
        <label class={face}>
          <input type="radio" name="score" value={n} bind:group={score} />
          <Face {face} size={34} />
          {t('face.' + face)}
        </label>
      {/each}
    </fieldset>

    <label class="field" for="c" style="display: block; margin-top: 1.75rem">{t('report.comment')}</label>
    <textarea id="c" bind:value={comment} maxlength="500" rows="3" style="margin: .6rem 0 1.5rem"></textarea>

    {#if unnamed}
      <div class="name">
        <div class="split">
          <label class="field" for="bike-name">{t('name.title')}</label>
          <span class="hint">{t('report.optional')}</span>
        </div>
        <p class="hint">{t('name.hint')}</p>
        <input class="dashed" id="bike-name" style="margin: .6rem 0 1.5rem" bind:value={nameInput} maxlength="30" autocomplete="off" placeholder={t('name.placeholder')} />
        {#if nameErrorKey}<p class="error" role="alert" style="margin-top: -1rem">{t(nameErrorKey)}</p>{/if}
      </div>
    {/if}

    <button type="submit" class="big" disabled={!score}>{t('report.send')}</button>
  </form>
{/if}
