<script lang="ts">
  import type { Snippet } from 'svelte';

  // The visible text stays part of the accessible name (WCAG 2.5.3), and the
  // hidden suffix adds the context a screen-reader user would otherwise miss:
  // where the link goes and that it leaves the page.
  let {
    href,
    context,
    class: cls = '',
    children,
  }: { href: string; context?: string; class?: string; children: Snippet } = $props();
</script>

<a class="ext {cls}" {href} target="_blank" rel="noreferrer noopener">
  {@render children()}<span class="sr-only">{context ? `, ${context}` : ''} (opens in a new tab)</span>
</a>

<style>
  .ext {
    word-break: break-word;
  }
</style>
