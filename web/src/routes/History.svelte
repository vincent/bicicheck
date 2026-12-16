<script>
  import { listHistory } from '../lib/storage.js'
  import { ago } from '../lib/format.js'
  import { t } from '../lib/i18n.svelte.js'

  const items = listHistory().toReversed()
</script>

<h1>{t('history.title')}</h1>
<p class="muted">{t('history.note')}</p>

{#if items.length === 0}
  <p>{t('history.empty')}</p>
{:else}
  <ul class="history">
    {#each items as r}
      <li>
        <a href="/b/{r.bike_id}" data-link>#{r.bike_id}</a>
        <span aria-label={t('report.score', { n: r.score })}>{'★'.repeat(r.score)}{'☆'.repeat(5 - r.score)}</span>
        <span class="muted">{ago(r.at / 1000)}</span>
        {#if r.comment}<div>{r.comment}</div>{/if}
      </li>
    {/each}
  </ul>
{/if}
