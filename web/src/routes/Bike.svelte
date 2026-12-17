<script>
  import { scan } from '../lib/api.js'
  import { ago } from '../lib/format.js'
  import { lastReport } from '../lib/storage.js'
  import { i18n, t, tn } from '../lib/i18n.svelte.js'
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

  $effect(() => {
    scan(id)
      .then((d) => (data = d))
      .catch((e) => (errorKey = e.status === 400 ? 'bike.invalid' : 'bike.loadfail'))
  })

  const st = $derived(data?.status)
  // The rider's own recent report on this bike (device-local), if any.
  const mine = $derived(data ? lastReport(data.bike.id) : null)
  const tone = $derived(moodFor(mine ? mine.score : st?.avg_score))
  const reportedOn = $derived(
    mine ? new Intl.DateTimeFormat(i18n.lang, { day: 'numeric', month: 'short' }).format(mine.at) : '',
  )
  const face = $derived(FACE_OF_MOOD[tone])
  // One random "good" verdict per page load; the index is shared across languages.
  const GOOD_VERDICTS = 6
  const goodPick = 1 + Math.floor(Math.random() * GOOD_VERDICTS)
  const verdictKey = $derived({ good: `verdict.good.${goodPick}`, mid: 'verdict.mid', bad: 'verdict.bad', none: 'verdict.none' }[tone])
  const headline = $derived(mine ? t('bike.youSaid', { face: t('face.' + face) }) : t(verdictKey))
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
        <a class="open-app" href={OPEN_APP_INTENT}>{headline}</a>
      {:else}
        {headline}
      {/if}
    </h1>
    {#if mine || st.count > 0}
      <span class="face"><Face {face} size={44} /><span class="sr">{t('face.' + face)}</span></span>
      <p class="meta">
        {#if mine}
          {t('bike.youReported', { date: reportedOn })}
        {:else}
          {tn('bike.reports', st.count)} · {t('bike.last', { when: ago(st.last_at) })}
        {/if}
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

  <Reminder bikeId={data.bike.id} token={data.scan_token} />

  <a href="/" data-link class="button dark big" style="margin-top: 1rem">{t('bike.another')}</a>
{/if}
