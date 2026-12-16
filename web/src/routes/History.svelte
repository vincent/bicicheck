<script>
  import { listHistory } from '../lib/storage.js'
  import { ago } from '../lib/format.js'
  import { t } from '../lib/i18n.svelte.js'
  import Face from '../components/Face.svelte'
  import { moodFor, FACE_OF_MOOD } from '../lib/mood.js'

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
        <a href="/b/{r.bike_id}" data-link><strong>#{r.bike_id}</strong></a>
        <span class="face-word"><Face face={FACE_OF_MOOD[moodFor(r.score)]} size={20} />{t('face.' + FACE_OF_MOOD[moodFor(r.score)])}</span>
        <span class="muted">{ago(r.at / 1000)}</span>
        {#if r.comment}<div class="note">{r.comment}</div>{/if}
      </li>
    {/each}
  </ul>
{/if}
