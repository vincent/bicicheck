<script>
  import { onMount } from 'svelte'
  import { pushState, scheduleReminder, serverKey } from '../lib/push.js'
  import { t } from '../lib/i18n.svelte.js'

  let { token } = $props()

  // idle | working | set | failed ; kind comes from pushState()
  let kind = $state('unsupported')
  let phase = $state('idle')

  onMount(async () => {
    if ((await serverKey()) === null) return // push disabled server-side: stay silent
    kind = pushState()
    if (kind === 'granted') await run() // consent already given: no need to ask again
  })

  async function run() {
    phase = 'working'
    try {
      await scheduleReminder(token)
      phase = 'set'
    } catch (e) {
      if (e.denied) kind = 'denied'
      phase = 'failed'
    }
  }
</script>

<section class="card reminder" aria-live="polite">
  {#if phase === 'set'}
    <p>{t('reminder.set')}</p>
  {:else if kind === 'prompt' || (kind === 'granted' && phase === 'failed')}
    <p><strong>{t('reminder.title')}</strong></p>
    <p class="muted">{t('reminder.body')}</p>
    <button type="button" onclick={run} disabled={phase === 'working'}>
      {phase === 'working' ? t('reminder.working') : phase === 'failed' ? t('reminder.retry') : t('reminder.button')}
    </button>
  {:else if kind === 'install-ios'}
    <p><strong>{t('reminder.iosTitle')}</strong></p>
    <p class="muted">{t('reminder.iosBody')}</p>
  {:else if kind === 'denied'}
    <p class="muted">{t('reminder.denied')}</p>
  {:else if kind === 'unsupported'}
    <p class="muted">{t('reminder.unsupported')}</p>
  {/if}
</section>
