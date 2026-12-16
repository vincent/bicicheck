<script>
  import { onMount } from 'svelte'
  import { listPending } from '../lib/storage.js'
  import { route } from '../lib/router.svelte.js'
  import { t } from '../lib/i18n.svelte.js'

  // The in-app reminder: shown on every page once a scan is ready to be rated,
  // whether or not push is available.
  let now = $state(Date.now())

  onMount(() => {
    const tick = () => (now = Date.now())
    const id = setInterval(tick, 15_000)
    document.addEventListener('visibilitychange', tick)
    return () => {
      clearInterval(id)
      document.removeEventListener('visibilitychange', tick)
    }
  })

  const due = $derived(
    listPending(now).filter((p) => p.due_at <= now && route.path !== `/report/${p.bike_id}`),
  )
</script>

{#if due.length}
  <section class="pending" aria-label={t('due.aria')}>
    <strong>{t('due.title')}</strong>
    {#each due as p (p.token)}
      <div><a href="/report/{p.bike_id}?t={encodeURIComponent(p.token)}" data-link>{t('due.rate', { id: p.bike_id })}</a></div>
    {/each}
  </section>
{/if}
