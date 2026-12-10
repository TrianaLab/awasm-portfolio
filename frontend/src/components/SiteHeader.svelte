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

<header class="menubar">
  <a class="brand" href="#/" onclick={closeMenu}>{DOMAIN}</a>

  <!-- One list at every viewport. Below 780px it collapses behind a text
       "Menu" button rather than an ambiguous glyph. -->
  <nav class="nav" class:open={menuOpen} id="primary-nav" aria-label="Primary">
    <ul>
      {#each NAV as item (item.href)}
        <li>
          <a
            href={item.href}
            aria-current={isCurrent(item.href) ? 'page' : undefined}
            onclick={closeMenu}
          >
            {item.label}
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
  .menubar {
    position: sticky;
    top: 0;
    z-index: 20;
    display: flex;
    align-items: center;
    gap: 1ch;
    min-height: var(--tap);
    padding: 0 var(--page-pad);
    background: var(--color-menubar);
    color: var(--color-on-menubar);
    font-size: 0.95rem;
  }

  .brand {
    display: inline-flex;
    align-items: center;
    min-height: var(--tap);
    padding: 0 1ch;
    font-family: var(--font-display);
    font-size: 1.5rem;
    color: inherit;
    text-decoration: none;
    white-space: nowrap;
  }
  .brand::before {
    content: '≡';
    margin-right: 1ch;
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
    min-height: var(--tap);
    padding: 0 1ch;
    color: inherit;
    text-decoration: none;
  }
  .nav a[aria-current='page'] {
    background: var(--color-select);
    color: var(--color-on-select);
  }
  .menubar :global(a:hover),
  .menubar :global(.btn-icon:hover) {
    background: var(--color-select);
    color: var(--color-on-select);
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
    .menubar {
      flex-wrap: wrap;
      gap: 0;
      padding: 0 0.5ch;
    }
    .menu-toggle {
      display: inline-flex;
    }
    /* Collapsed: the whole list leaves the layout and the a11y tree. Open,
       it drops down as a framed menu, the way text-mode menus did. */
    .nav {
      display: none;
      order: 3;
      flex-basis: 100%;
      margin: 0 0 0.5rem;
      border: 4px double var(--color-on-menubar);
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
