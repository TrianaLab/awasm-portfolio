<script lang="ts">
  import ExternalLink from './ExternalLink.svelte';
  import GitHubRepoCard from './GitHubRepoCard.svelte';
  import { GITHUB_REPO } from '../lib/config';
  import type { Resume } from '../lib/schema';

  let { resume }: { resume: Resume | null } = $props();

  const basics = $derived(resume?.basics ?? {});
</script>

<footer class="statusbar">
  <div class="inner">
    <ul class="contact tap-links">
      {#if basics.email}
        <li><a href="mailto:{basics.email}">{basics.email}</a></li>
      {/if}
      {#each basics.profiles ?? [] as profile (profile.network)}
        {#if profile.url}
          <li><ExternalLink href={profile.url}>{profile.network}</ExternalLink></li>
        {/if}
      {/each}
    </ul>

    <p class="colophon">
      Go compiled to WebAssembly, Svelte and xterm.js. This page and the PDF come from one JSON
      Resume document.
    </p>
    <GitHubRepoCard repo={GITHUB_REPO} />
  </div>
</footer>

<style>
  .statusbar {
    margin-top: auto;
    background: var(--color-select);
    color: var(--color-on-select);
  }
  .inner {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 0.5rem 3ch;
    max-width: var(--page-max);
    margin: 0 auto;
    padding: 0.75rem var(--page-pad);
    font-size: 0.9rem;
  }
  .statusbar :global(a) {
    color: inherit;
  }
  .statusbar :global(a:hover) {
    background: var(--color-on-select);
    color: var(--color-select);
  }
  .contact {
    display: flex;
    flex-wrap: wrap;
    gap: 0.5rem 3ch;
    list-style: none;
    margin: 0;
    padding: 0;
  }
  .colophon {
    flex: 1 1 36ch;
    margin: 0;
  }
</style>
