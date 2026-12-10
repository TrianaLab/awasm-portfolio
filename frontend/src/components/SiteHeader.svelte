<script lang="ts">
  import ThemeToggle from './ThemeToggle.svelte';
  import DownloadButton from './DownloadButton.svelte';
  import { NAV } from '../lib/portfolio';
  import { DOMAIN } from '../lib/config';
  import type { View } from '../lib/portfolio';

  type Theme = { mode: 'dark' | 'light'; toggle: () => void };
  let { view, section, theme }: { view: View; section: string | null; theme: Theme } = $props();

  let menuOpen = $state(false);
  let toggleEl = $state<HTMLButtonElement | null>(null);

  // A nav item is current when its route matches the active view, or when it
  // points at the home section the user has navigated to.
  function isCurrent(href: string): boolean {
    const target = href.replace('#/', '');
    if (target === 'terminal') return view === target;
    return view === 'home' && section === target;
  }

  // Collapsing the menu takes the focused link out of the layout. On a real
  // route change App moves focus to the new view, but tapping the link for the
  // route you are already on fires no hashchange, so focus would fall to
  // <body>. Handing it back to the toggle covers both: App overrides it when a
  // navigation does happen.
  function closeMenu() {
    if (!menuOpen) return;
    menuOpen = false;
    toggleEl?.focus();
  }
</script>

<svelte:window
  onkeydown={(e) => {
    if (e.key === 'Escape') closeMenu();
  }}
/>

<!-- Workspace bar: each section is a numbered workspace, as in i3 or sway.
     The number is decoration (aria-hidden), so link names stay "Work" etc. -->
<header class="bar">
  <a class="brand" href="#/" onclick={closeMenu}>{DOMAIN}</a>

  <!-- One list at every viewport. Below 780px it collapses behind a text
       "Menu" button rather than an ambiguous glyph. -->
  <nav class="nav" class:open={menuOpen} id="primary-nav" aria-label="Primary">
    <ul>
      {#each NAV as item, i (item.href)}
        <li>
          <a
            href={item.href}
            aria-current={isCurrent(item.href) ? 'page' : undefined}
            onclick={closeMenu}
          >
            <span class="num" aria-hidden="true">{i + 1}</span>{item.label}
          </a>
        </li>
      {/each}
    </ul>
  </nav>

  <div class="tools">
    <DownloadButton />
    <ThemeToggle {theme} />
    <button
      type="button"
      class="btn btn-icon menu-toggle"
      aria-expanded={menuOpen}
      aria-controls="primary-nav"
      bind:this={toggleEl}
      onclick={() => (menuOpen = !menuOpen)}
    >
      {menuOpen ? 'Close' : 'Menu'}
    </button>
  </div>
</header>

<style>
  .bar {
    position: sticky;
    top: 0;
    z-index: 20;
    display: flex;
    align-items: center;
    gap: 1ch;
    min-height: var(--tap);
    padding: 0 var(--gap);
    background: var(--color-bar);
    color: var(--color-text-muted);
    font-size: 0.9rem;
  }

  .brand {
    display: inline-flex;
    align-items: center;
    min-height: var(--tap);
    padding-right: 1ch;
    color: var(--color-primary-ink);
    font-weight: 700;
    text-decoration: none;
    white-space: nowrap;
  }

  .nav {
    margin-right: auto;
  }
  .nav ul {
    display: flex;
    align-items: center;
    list-style: none;
    margin: 0;
    padding: 0;
  }
  .nav a {
    display: inline-flex;
    align-items: center;
    gap: 0.5ch;
    min-height: var(--tap);
    padding: 0 1.25ch;
    color: inherit;
    text-decoration: none;
    text-transform: lowercase;
  }
  .num::after {
    content: ':';
  }
  .nav a:hover {
    background: var(--color-bg-subtle);
    color: var(--color-text);
  }
  .nav a[aria-current='page'] {
    background: var(--color-primary);
    color: var(--color-on-primary);
    font-weight: 700;
  }

  .tools {
    display: flex;
    align-items: center;
    margin-left: auto;
  }

  .menu-toggle {
    display: none;
  }

  @media (max-width: 780px) {
    .bar {
      flex-wrap: wrap;
      gap: 0;
      padding: 0 0.5ch;
    }
    .menu-toggle {
      display: inline-flex;
    }
    /* Collapsed: the whole list leaves the layout and the a11y tree. Open,
       it drops down as a full-width list of workspaces. */
    .nav {
      display: none;
      order: 3;
      flex-basis: 100%;
      margin: 0 0 0.5rem;
      border-top: 2px solid var(--color-border);
    }
    .nav.open {
      display: block;
    }
    .nav ul {
      flex-direction: column;
      align-items: stretch;
    }
    .nav a {
      display: flex;
      padding: 0 2ch;
      font-size: 1.05rem;
    }
  }
</style>
