<script lang="ts">
  import Desktop from './Desktop.svelte';
  import { TERMINAL_SUGGESTIONS } from '../lib/portfolio';

  let desktop = $state<Desktop | undefined>();
  let copied = $state<string | null>(null);

  async function copy(command: string) {
    try {
      await navigator.clipboard.writeText(command);
      copied = command;
      setTimeout(() => {
        if (copied === command) copied = null;
      }, 1600);
    } catch {
      /* clipboard blocked — the command is still selectable as text */
    }
  }
</script>

<div class="pane">
  <!-- The visible content of this view is a terminal, so there is nowhere
       natural to hang a page heading; without this the document has no h1 at
       all and its outline starts at level 2. -->
  <h1 class="sr-only">Terminal</h1>

  <div class="bar">
    <p class="lede">
      A Go CLI compiled to WebAssembly, serving the résumé as <code>kubectl</code>-style
      resources. Nothing is pre-recorded: the completion and the error messages come from the
      binary itself.
    </p>
    <button type="button" class="btn" onclick={() => desktop?.open()}>New terminal</button>
  </div>

  <div class="suggestions">
    <h2 class="sr-only">Suggested commands</h2>
    <ul>
      {#each TERMINAL_SUGGESTIONS as s (s.command)}
        <li>
          <button
            type="button"
            class="chip"
            onclick={() => copy(s.command)}
            aria-label="Copy command: {s.command}, {s.hint}"
            title={s.hint}
          >
            <code>{s.command}</code>
            <span class="chip-state" aria-hidden="true">{copied === s.command ? 'copied' : 'copy'}</span>
          </button>
        </li>
      {/each}
    </ul>
    <!-- The chip's own label is static and its 'copied' badge is decorative,
         so this is the only confirmation a screen-reader user gets. -->
    <p class="sr-only" role="status">{copied ? `Copied: ${copied}` : ''}</p>
  </div>

  <Desktop bind:this={desktop} />
</div>

<style>
  .pane {
    flex: 1;
    min-height: 0;
    display: flex;
    flex-direction: column;
  }

  .bar {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 0.75rem 2ch;
    padding: 0.6rem var(--page-pad);
  }
  .lede {
    margin: 0;
    max-width: 80ch;
    font-size: 0.9rem;
  }
  .lede code {
    color: var(--color-accent);
  }

  .suggestions {
    padding: 0 var(--page-pad) 0.75rem;
    overflow-x: auto;
  }
  .suggestions ul {
    display: flex;
    gap: 1ch;
    list-style: none;
    margin: 0;
    padding: 0 0 0.4em;
  }
  .chip {
    display: inline-flex;
    align-items: center;
    gap: 1ch;
    min-height: var(--tap);
    padding: 0 1ch;
    background: var(--color-dialog);
    color: var(--color-on-dialog);
    white-space: nowrap;
    box-shadow: 1ch 0.4em 0 var(--color-shadow);
    margin-right: 1ch;
  }
  .chip:hover {
    background: var(--color-select);
    color: var(--color-on-select);
  }
  .chip:active {
    transform: translate(1ch, 0.4em);
    box-shadow: none;
  }
  .chip code {
    font-family: var(--font-mono);
    font-size: 0.85rem;
  }
  .chip-state {
    font-size: 0.75rem;
  }

  @media (max-width: 780px) {
    .bar,
    .suggestions {
      padding-left: 1rem;
      padding-right: 1rem;
    }
  }

  /* This view pins html/body to the viewport, so the chrome above the desktop
     is space the terminal window cannot get back by scrolling. At 200% zoom on
     a laptop the lede and the chip row leave less than the window's 220px
     minimum and its bottom is clipped off unreachably, so they stand down.
     Both are redundant there: the same suggestions are printed in the terminal
     welcome banner. */
  @media (max-height: 560px) {
    .lede,
    .suggestions {
      display: none;
    }
  }
</style>
