<script>
  // Brand mark: a bike with a check mark in the front wheel. Decorative; the wordmark names it.
  let { size = 32 } = $props()
</script>

<svg width={size} height={size} viewBox="0 0 64 64" aria-hidden="true">
  <circle cx="32" cy="32" r="32" fill="currentColor" />
  <g fill="none" stroke="#fffcf6" stroke-width="3.6" stroke-linecap="round" stroke-linejoin="round">
    <circle cx="17" cy="40" r="9.5" />
    <circle cx="47" cy="40" r="9.5" />
    <path d="M17 40l10-13h14M27 27l6 13 8-13M17 40h16M27 27v-4.5M23.5 22.5h7M41 27l-1-5h5.5M41 27l2 4.4" />
    <path d="M42.8 40.5l3.2 3.3 5.8-7.4" stroke-width="3.4" />
  </g>
</svg>
