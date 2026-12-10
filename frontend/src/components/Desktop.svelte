<script lang="ts">
  import { onMount } from 'svelte';
  import Window from './Window.svelte';
  import Terminal from './Terminal.svelte';
  import { createWindowManager } from '../lib/windows.svelte';

  const manager = createWindowManager();
  let desktopEl = $state<HTMLDivElement | null>(null);
  // Last real measurement, so the "New terminal" button has something to size
  // against between resizes.
  let lastSize: { w: number; h: number } | null = null;
  let openedFirst = false;

  /**
   * The desktop's own box, or null while it has none. Window geometry has to
   * come from this element and never from the viewport: the viewport is taller
   * by the site header and the terminal chrome, so a window sized against
   * `innerHeight` hangs below the desktop and is cut off by its overflow.
   * The pane mounts hidden whenever its lazy chunk resolves after the user has
   * navigated away, and a hidden element has no box to measure at all.
   */
  function measure(): { w: number; h: number } | null {
    const w = desktopEl?.clientWidth ?? 0;
    const h = desktopEl?.clientHeight ?? 0;
    if (w < 1 || h < 1) return null;
    lastSize = { w, h };
    return lastSize;
  }

  onMount(() => {
    // An observer rather than a measurement at mount time: when the pane
    // mounts hidden there is nothing to measure yet, and the first window has
    // to wait for the layer to be shown instead of guessing.
    const observer = new ResizeObserver(() => {
      const previous = lastSize;
      const size = measure();
      if (!size) return;
      if (!openedFirst) {
        openedFirst = true;
        manager.open('kubectl', size.w, size.h);
      } else if (!previous || previous.w !== size.w || previous.h !== size.h) {
        manager.clampToDesktop(size.w, size.h);
      }
    });
    if (desktopEl) observer.observe(desktopEl);
    return () => observer.disconnect();
  });

  function openTerminal() {
    const size = measure() ?? lastSize;
    // Off screen: the observer opens the first window once there is a desktop
    // to place it on.
    if (!size) return;
    manager.open(`kubectl #${manager.windows.length + 1}`, size.w, size.h);
  }

  export function open() {
    openTerminal();
  }
</script>

<div class="desktop" bind:this={desktopEl}>
  {#each manager.windows as win (win.id)}
    <Window {win} {manager} {desktopEl}>
      <Terminal />
    </Window>
  {/each}

  <!-- Snap-to-edge preview overlay (visible while a window is being
       dragged within ~24 px of an edge). -->
  {#if manager.snapHint.rect}
    <div
      class="snap-preview"
      aria-hidden="true"
      style:left="{manager.snapHint.rect.x}px"
      style:top="{manager.snapHint.rect.y}px"
      style:width="{manager.snapHint.rect.w}px"
      style:height="{manager.snapHint.rect.h}px"
    ></div>
  {/if}

  <!-- Dock for minimized windows. -->
  {#if manager.windows.some((w) => w.minimized)}
    <div class="dock" role="toolbar" aria-label="Minimized windows">
      {#each manager.windows.filter((w) => w.minimized) as win (win.id)}
        <button class="dock-item" onclick={() => manager.restore(win.id)} title={win.title}>
          <span aria-hidden="true">■</span>
          <span>{win.title}</span>
        </button>
      {/each}
    </div>
  {/if}

  <!-- Hint when no windows are open. -->
  {#if manager.windows.length === 0}
    <div class="empty">
      <p>No windows open.</p>
      <button class="action" onclick={openTerminal}>Open a terminal</button>
    </div>
  {/if}
</div>

<style>
  .desktop {
    position: relative;
    flex: 1;
    min-height: 0;
    overflow: hidden;
    background: var(--color-bg);
  }

  .empty {
    position: absolute;
    inset: 0;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 1rem;
  }
  .empty p {
    margin: 0;
    padding: 0.25rem 2ch;
    color: var(--color-text-muted);
  }
  .action {
    min-height: var(--tap);
    padding: 0 2ch;
    background: var(--color-primary);
    color: var(--color-on-primary);
    font-weight: 700;
  }

  /* Minimized windows sit in a bar along the bottom edge. */
  .dock {
    position: absolute;
    left: 0;
    right: 0;
    bottom: 0;
    display: flex;
    gap: 1ch;
    padding: 0 1ch;
    background: var(--color-bar);
    color: var(--color-text-muted);
    z-index: 1000;
  }
  .dock-item {
    display: inline-flex;
    align-items: center;
    gap: 1ch;
    min-height: var(--tap);
    padding: 0 1ch;
    font-size: 0.85rem;
    color: inherit;
  }
  .dock-item:hover {
    background: var(--color-bg-subtle);
    color: var(--color-text);
  }

  .snap-preview {
    position: absolute;
    pointer-events: none;
    border: 2px dashed var(--color-primary);
    z-index: 5;
  }
</style>
