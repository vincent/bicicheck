<script>
  import Home from './routes/Home.svelte'
  import Bike from './routes/Bike.svelte'
  import Report from './routes/Report.svelte'
  import History from './routes/History.svelte'
  import DueBanner from './components/DueBanner.svelte'
  import { route, navigate } from './lib/router.svelte.js'
  import { i18n, LANGS, setLang, t } from './lib/i18n.svelte.js'

  const ID = '([A-Za-z0-9-]{1,32})'
  const bikeId = $derived(route.path.match(new RegExp(`^/b/${ID}/?$`))?.[1])
  const reportId = $derived(route.path.match(new RegExp(`^/report/${ID}/?$`))?.[1])
  const token = $derived(new URLSearchParams(route.search).get('t') ?? '')
  const isHistory = $derived(/^\/history\/?$/.test(route.path))

  function onClick(e) {
    const a = e.target.closest('a[data-link]')
    if (!a || e.metaKey || e.ctrlKey || e.shiftKey || e.button !== 0) return
    e.preventDefault()
    navigate(a.getAttribute('href'))
  }
</script>

<svelte:window onclick={onClick} />

<header>
  <a href="/" data-link class="brand">🚲 {t('app.name')}</a>
  <nav>
    <a href="/history" data-link class="nav">{t('nav.history')}</a>
    <select aria-label={t('lang.label')} value={i18n.lang} onchange={(e) => setLang(e.currentTarget.value)}>
      {#each Object.entries(LANGS) as [code, label]}<option value={code}>{label}</option>{/each}
    </select>
  </nav>
</header>

<main>
  <DueBanner />
  {#if bikeId}
    {#key bikeId}
      <Bike id={bikeId} />
    {/key}
  {:else if reportId}
    {#key reportId + token}
      <Report id={reportId} {token} />
    {/key}
  {:else if isHistory}
    <History />
  {:else}
    <Home />
  {/if}
</main>
