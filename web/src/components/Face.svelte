<script>
  // Decorative face; the word next to it carries the meaning.
  let { face = 'great', size = 24 } = $props()
</script>

<svg width={size} height={size} viewBox="0 0 32 32" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
  <circle cx="16" cy="16" r="13" />
  {#if face === 'great'}
    <path d="M10.5 18.5c1.2 2.4 3.2 3.5 5.5 3.5s4.3-1.1 5.5-3.5" />
    <path d="M11.5 12v1.6M20.5 12v1.6" />
  {:else if face === 'okay'}
    <path d="M11 20.5h10" />
    <path d="M11.5 12v1.6M20.5 12v1.6" />
  {:else}
    <path d="M10.5 22c1.2-2.4 3.2-3.5 5.5-3.5s4.3 1.1 5.5 3.5" />
    <path d="M10.5 12.5l2.4 1.2M21.5 12.5l-2.4 1.2" />
  {/if}
</svg>
