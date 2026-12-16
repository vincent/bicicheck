<script>
  import { scan, bikeStatus, nameBike } from '../lib/api.js'
  import { ago } from '../lib/format.js'
  import { addPending } from '../lib/storage.js'
  import { t, tn } from '../lib/i18n.svelte.js'
  import Reminder from '../components/Reminder.svelte'
  import Face from '../components/Face.svelte'
  import { moodFor, FACE_OF_MOOD } from '../lib/mood.js'

  let { id } = $props()

  // Android only: tapping the verdict launches the bike-share app, or opens its Play Store page if missing.
  const APP_PACKAGE = 'cat.bcn.smoubcn'
  const IS_ANDROID = /android/i.test(navigator.userAgent)
  const OPEN_APP_INTENT =
    `intent:#Intent;action=android.intent.action.MAIN;category=android.intent.category.LAUNCHER;package=${APP_PACKAGE};` +
    `S.browser_fallback_url=${encodeURIComponent('https://play.google.com/store/apps/details?id=' + APP_PACKAGE)};end`

  let data = $state(null)
  let errorKey = $state('')

  // Bike naming: first name wins, so the form disappears once a name exists.
  let nameInput = $state('')
  let nameBusy = $state(false)
  let nameErrorKey = $state('')

  $effect(() => {
    scan(id)
      .then((d) => {
        addPending({ bike_id: d.bike.id, token: d.scan_token })
        data = d
      })
      .catch((e) => (errorKey = e.status === 400 ? 'bike.invalid' : 'bike.loadfail'))
  })

  async function saveName(e) {
    e.preventDefault()
    nameBusy = true
    nameErrorKey = ''
    try {
      data.bike.name = (await nameBike(id, nameInput, data.scan_token)).name
    } catch (err) {
      if (err.status === 409) {
        // Someone named it first: show their name instead.
        data.bike.name = (await bikeStatus(id).catch(() => null))?.bike.name ?? null
      } else {
        nameErrorKey = err.status === 400 ? 'name.invalid' : 'name.error'
      }
    } finally {
      nameBusy = false
    }
  }

  const st = $derived(data?.status)
  const tone = $derived(moodFor(st?.avg_score))
  const face = $derived(FACE_OF_MOOD[tone])
  // One random "good" verdict per page load; the index is shared across languages.
  const GOOD_VERDICTS = 6
  const goodPick = 1 + Math.floor(Math.random() * GOOD_VERDICTS)
  const verdictKey = $derived({ good: `verdict.good.${goodPick}`, mid: 'verdict.mid', bad: 'verdict.bad', none: 'verdict.none' }[tone])
</script>

{#if errorKey}
  <p class="error" role="alert">{t(errorKey)}</p>
{:else if !data}
  <p class="muted" aria-live="polite">{t('bike.loading')}</p>
{:else}
  <section class="verdict {tone}" aria-label={t('bike.status')}>
    <p class="kicker">
      {t('bike.title', { name: data.bike.name ? `${data.bike.name} (#${data.bike.id})` : '#' + data.bike.id })}
    </p>
    <h1>
      {#if IS_ANDROID}
        <a class="open-app" href={OPEN_APP_INTENT}>{t(verdictKey)}</a>
      {:else}
        {t(verdictKey)}
      {/if}
    </h1>
    {#if st.count > 0}
      <span class="face"><Face {face} size={44} /><span class="sr">{t('face.' + face)}</span></span>
      <p class="meta">
        {tn('bike.reports', st.count)} · {t('bike.last', { when: ago(st.last_at) })}
      </p>
    {/if}
  </section>

  {#if st.recent_comments.length}
    <h2>{t('bike.comments')}</h2>
    <ul class="comments">
      {#each st.recent_comments as c}<li>{c}</li>{/each}
    </ul>
  {:else if st.count === 0}
    <p class="muted" style="margin-top: 1rem">{t('bike.noreports')}</p>
  {/if}

  {#if !data.bike.name}
    <form class="name" onsubmit={saveName}>
      <div class="split">
        <label class="field" for="bike-name">{t('name.title')}</label>
        <span class="hint">{t('report.optional')}</span>
      </div>
      <p class="hint">{t('name.hint')}</p>
      <div class="row">
        <input class="dashed" id="bike-name" bind:value={nameInput} maxlength="30" autocomplete="off" placeholder={t('name.placeholder')} />
        <button type="submit" class="dark" disabled={nameBusy || nameInput.trim().length < 2}>
          {nameBusy ? t('name.saving') : t('name.save')}
        </button>
      </div>
      {#if nameErrorKey}<p class="error" role="alert">{t(nameErrorKey)}</p>{/if}
    </form>
  {/if}

  <Reminder token={data.scan_token} />

  <div class="row" style="margin-top: 1.75rem">
    <a href="/report/{data.bike.id}" data-link class="button dark big">
      <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M5 21V4M5 4h11l-2 4 2 4H5" /></svg>
      {t('bike.report')}
    </a>
  </div>
{/if}
