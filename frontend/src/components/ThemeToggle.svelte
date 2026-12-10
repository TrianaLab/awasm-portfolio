<script lang="ts">
  type Theme = { mode: 'dark' | 'light'; toggle: () => void };
  let { theme }: { theme: Theme } = $props();

  // The visible word names the theme you switch to, and the accessible name
  // contains it (WCAG 2.5.3).
  const next = $derived(theme.mode === 'dark' ? 'Light' : 'Dark');
</script>

<button
  type="button"
  class="btn btn-icon"
  onclick={theme.toggle}
  aria-label="Switch to {next.toLowerCase()} theme"
>
  {next}
</button>
