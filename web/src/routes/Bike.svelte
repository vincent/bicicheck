<script>
  import { scan, bikeStatus, nameBike } from '../lib/api.js'
  import { ago } from '../lib/format.js'
  import { addPending } from '../lib/storage.js'
  import { t, tn } from '../lib/i18n.svelte.js'
  import Reminder from '../components/Reminder.svelte'

  let { id } = $props()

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
  const stars = $derived(st?.avg_score == null ? 0 : Math.round(st.avg_score))
  const tone = $derived(st?.avg_score == null ? 'none' : st.avg_score >= 4 ? 'good' : st.avg_score >= 2.5 ? 'mid' : 'bad')
</script>

{#if errorKey}
  <p class="error" role="alert">{t(errorKey)}</p>
  <a href="/" data-link>{t('bike.back')}</a>
{:else if !data}
  <p class="muted" aria-live="polite">{t('bike.loading')}</p>
{:else}
  <h1>{t('bike.title', { name: data.bike.name ?? '#' + data.bike.id })}</h1>
  {#if data.bike.name}<p class="muted">#{data.bike.id}</p>{/if}

  <section class="card {tone}" aria-label={t('bike.status')}>
    {#if st.count === 0}
      <p>{t('bike.noreports')}</p>
    {:else}
      <p class="score" aria-label={t('bike.avg', { avg: st.avg_score.toFixed(1) })}>
        <span aria-hidden="true">{'★'.repeat(stars)}{'☆'.repeat(5 - stars)}</span>
        <strong>{st.avg_score.toFixed(1)}</strong>/5
      </p>
      <p class="muted">
        {tn('bike.reports', st.count)} · {t('bike.last', { when: ago(st.last_at) })}
      </p>
    {/if}
  </section>

  {#if !data.bike.name}
    <form class="name" onsubmit={saveName}>
      <label for="bike-name"><strong>{t('name.title')}</strong></label>
      <p class="muted">{t('name.hint')}</p>
      <div class="row">
        <input id="bike-name" bind:value={nameInput} maxlength="30" autocomplete="off" placeholder={t('name.placeholder')} />
        <button type="submit" disabled={nameBusy || nameInput.trim().length < 2}>
          {nameBusy ? t('name.saving') : t('name.save')}
        </button>
      </div>
      {#if nameErrorKey}<p class="error" role="alert">{t(nameErrorKey)}</p>{/if}
    </form>
  {/if}

  <Reminder token={data.scan_token} />

  {#if st.recent_comments.length}
    <h2>{t('bike.comments')}</h2>
    <ul class="comments">
      {#each st.recent_comments as c}<li>{c}</li>{/each}
    </ul>
  {/if}

  <a href="/" data-link class="button">{t('bike.another')}</a>
{/if}
