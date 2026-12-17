<script>
  import { pushState, scheduleReminder, serverKey } from '../lib/push.js'
  import { addPending, findPending } from '../lib/storage.js'
  import { t } from '../lib/i18n.svelte.js'

  let { bikeId, token } = $props()

  // The reminder only exists once the rider says they unlocked the bike:
  // scanning to check a bike must never trigger a notification or a banner.
  //   idle     - not asked for yet, show the button
  //   working  - setting up push
  //   set      - reminder is armed (push, or in-app banner only)
  //   failed   - push could not be set up; the in-app banner still works
  // `kind` is the push situation on this device, only shown after the tap.
  const armed = !!findPending(bikeId) // page re-opened after tapping: don't arm a second push
  let phase = $state(armed ? 'set' : 'idle')
  let kind = $state(armed ? 'in-app' : 'prompt')

  async function run() {
    phase = 'working'
    addPending({ bike_id: bikeId, token }) // in-app banner works whatever happens to push
    const key = await serverKey()
    kind = key === null ? 'unsupported' : pushState()
    if (kind !== 'prompt' && kind !== 'granted') {
      phase = 'set'
      return
    }
    try {
      await scheduleReminder(token)
      kind = 'push'
      phase = 'set'
    } catch (e) {
      if (e.denied) {
        kind = 'denied'
        phase = 'set'
      } else {
        phase = 'failed'
      }
    }
  }
</script>

<section class="reminder" aria-live="polite">
  {#if phase === 'set'}
    <div class="note">
    {#if kind === 'push' || kind === 'in-app'}
      <p>{t('reminder.set')}</p>
    {:else if kind === 'install-ios'}
      <p>{t('reminder.setInApp')}</p>
      <p><strong>{t('reminder.iosTitle')}</strong></p>
      <p class="muted">{t('reminder.iosBody')}</p>
    {:else if kind === 'denied'}
      <p class="muted">{t('reminder.denied')}</p>
    {:else}
      <p class="muted">{t('reminder.unsupported')}</p>
    {/if}
    </div>
  {:else}
    <button type="button" class="big" onclick={run} disabled={phase === 'working'}>
      {phase === 'working' ? t('reminder.working') : phase === 'failed' ? t('reminder.retry') : t('reminder.button')}
    </button>
    <p class="hint">{phase === 'failed' ? t('reminder.failed') : t('reminder.hint')}</p>
  {/if}
</section>
