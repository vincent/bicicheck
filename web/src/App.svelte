<script>
  import Home from './routes/Home.svelte'
  import Bike from './routes/Bike.svelte'
  import Report from './routes/Report.svelte'
  import History from './routes/History.svelte'
  import Logo from './components/Logo.svelte'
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
  {#if bikeId || reportId}
    <a href={bikeId ? '/' : `/b/${reportId}`} data-link class="back">
      <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M15 5l-7 7 7 7" /></svg>
      {bikeId ? t('bike.another') : t('bike.title', { name: '#' + reportId })}
    </a>
  {:else}
    <a href="/" data-link class="brand">
      <Logo />
      {t('app.name')}
    </a>
  {/if}
  <nav>
    {#if !bikeId && !reportId}<a href="/history" data-link class="nav">{t('nav.history')}</a>{/if}
    <span class="lang">
      <select aria-label={t('lang.label')} value={i18n.lang} onchange={(e) => setLang(e.currentTarget.value)}>
        {#each Object.entries(LANGS) as [code, label]}<option value={code} aria-label={label}>{code.toUpperCase()}</option>{/each}
      </select>
    </span>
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
