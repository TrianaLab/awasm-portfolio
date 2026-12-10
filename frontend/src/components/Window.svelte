<script lang="ts">
  import type { Snippet } from 'svelte';
  import type { WindowState, WindowManager } from '../lib/windows.svelte';

  let {
    win,
    manager,
    desktopEl,
    children,
  }: {
    win: WindowState;
    manager: WindowManager;
    desktopEl: HTMLElement | null;
    children: Snippet;
  } = $props();

  const MIN_W = 360;
  const MIN_H = 220;

  // The window is "focused" when nothing else has a higher z-index.
  // Used to brighten the chrome border so the active window stands out.
  const focused = $derived(
    manager.windows.every((w) => w.id === win.id || w.z <= win.z),
  );

  // After a programmatic geometry change (maximize, snap, restore), the
  // manager sets win.animating=true. We clear it next frame so the
  // transitioned values are applied — drag/resize moves don't set the
  // flag, so they stay snappy.
  $effect(() => {
    if (win.animating) {
      requestAnimationFrame(() => manager.clearAnimating(win.id));
    }
  });

  // Sized from the desktop only. The viewport is taller than the desktop by
  // the header and the terminal chrome, so falling back to it would maximize
  // to a height the desktop then clips.
  function maximize() {
    const desk = desktopRect();
    if (!desk) return;
    manager.toggleMaximize(win.id, desk.w, desk.h);
  }

  // ─── Drag from the chrome bar ───────────────────────────────────────
  let dragOffset: { x: number; y: number } | null = null;
  let lastChromeClickAt = 0;
  const DBL_CLICK_MS = 350;

  function desktopRect(): { left: number; top: number; w: number; h: number } | null {
    if (!desktopEl) return null;
    const r = desktopEl.getBoundingClientRect();
    return { left: r.left, top: r.top, w: desktopEl.clientWidth, h: desktopEl.clientHeight };
  }

  /** Pointer position in desktop coordinates, the space win.x/win.y live in.
      Mixing in viewport coordinates put the window ~200px below the pointer
      when a maximized window was dragged off its snap. */
  function pointer(event: PointerEvent): { x: number; y: number } {
    const desk = desktopRect();
    return { x: event.clientX - (desk?.left ?? 0), y: event.clientY - (desk?.top ?? 0) };
  }

  function onChromePointerDown(event: PointerEvent) {
    if ((event.target as HTMLElement).closest('.ctl')) return; // control click
    manager.focus(win.id);
    // Manual double-click detection: setPointerCapture below swallows
    // the native dblclick event, so we track click cadence ourselves
    // (matching macOS / Windows: double-click chrome → toggle maximize).
    const now = performance.now();
    if (now - lastChromeClickAt < DBL_CLICK_MS) {
      lastChromeClickAt = 0;
      maximize();
      return;
    }
    lastChromeClickAt = now;
    const p = pointer(event);
    dragOffset = { x: p.x - win.x, y: p.y - win.y };
    (event.currentTarget as HTMLElement).setPointerCapture(event.pointerId);
  }

  function onChromePointerMove(event: PointerEvent) {
    if (!dragOffset) return;
    const p = pointer(event);

    // macOS/Win11 behavior: dragging a window that is currently
    // snapped or maximized restores its previous geometry as soon as
    // the user pulls it off the snap. We keep the cursor at the same
    // relative horizontal position within the (now smaller) title bar
    // so the window stays under the pointer instead of jumping.
    if (win.previousGeometry) {
      const dxFromStart = Math.abs(p.x - (win.x + dragOffset.x));
      const dyFromStart = Math.abs(p.y - (win.y + dragOffset.y));
      if (dxFromStart >= 6 || dyFromStart >= 6) {
        const prev = win.previousGeometry;
        const ratioX = win.w > 0 ? dragOffset.x / win.w : 0.5;
        dragOffset = {
          x: Math.round(Math.max(20, Math.min(prev.w - 20, ratioX * prev.w))),
          y: Math.min(40, dragOffset.y),
        };
        // resize() clears previousGeometry as a side effect — any
        // user-driven geometry change cancels the snap state.
        manager.resize(win.id, prev.w, prev.h);
      }
    }

    manager.move(win.id, p.x - dragOffset.x, p.y - dragOffset.y);
    const desk = desktopRect();
    if (desk) manager.updateSnapHint(p.x, p.y, desk.w, desk.h);
  }

  function onChromePointerUp(event: PointerEvent) {
    dragOffset = null;
    (event.currentTarget as HTMLElement).releasePointerCapture(event.pointerId);
    const desk = desktopRect();
    if (desk) {
      manager.commitSnap(win.id, desk.w, desk.h);
    } else {
      manager.clearSnapHint();
    }
  }

  // ─── Resize from any edge or corner ─────────────────────────────────
  type Edge = 'n' | 's' | 'e' | 'w' | 'ne' | 'nw' | 'se' | 'sw';
  type ResizeState = {
    edge: Edge;
    startPointerX: number;
    startPointerY: number;
    startX: number;
    startY: number;
    startW: number;
    startH: number;
  };
  let resizeState: ResizeState | null = null;

  function onResizePointerDown(edge: Edge, event: PointerEvent) {
    event.stopPropagation();
    manager.focus(win.id);
    resizeState = {
      edge,
      startPointerX: event.clientX,
      startPointerY: event.clientY,
      startX: win.x,
      startY: win.y,
      startW: win.w,
      startH: win.h,
    };
    (event.currentTarget as HTMLElement).setPointerCapture(event.pointerId);
  }

  function onResizePointerMove(event: PointerEvent) {
    if (!resizeState) return;
    const dx = event.clientX - resizeState.startPointerX;
    const dy = event.clientY - resizeState.startPointerY;
    const { edge, startX, startY, startW, startH } = resizeState;

    let newX = startX;
    let newY = startY;
    let newW = startW;
    let newH = startH;

    // Horizontal axis
    if (edge.includes('e')) {
      newW = Math.max(MIN_W, startW + dx);
    } else if (edge.includes('w')) {
      // Clamp so the right edge stays put; the left edge can't push past
      // the min-width frontier.
      const proposedW = Math.max(MIN_W, startW - dx);
      const consumedDx = startW - proposedW;
      newX = startX + consumedDx;
      newW = proposedW;
    }

    // Vertical axis
    if (edge.includes('s')) {
      newH = Math.max(MIN_H, startH + dy);
    } else if (edge.includes('n')) {
      const proposedH = Math.max(MIN_H, startH - dy);
      const consumedDy = startH - proposedH;
      newY = Math.max(0, startY + consumedDy);
      newH = proposedH;
    }

    if (newX !== startX || newY !== startY) {
      manager.move(win.id, newX, newY);
    }
    if (newW !== startW || newH !== startH) {
      manager.resize(win.id, newW, newH);
    }
  }

  function onResizePointerUp(event: PointerEvent) {
    resizeState = null;
    (event.currentTarget as HTMLElement).releasePointerCapture(event.pointerId);
  }
</script>

{#if !win.minimized}
  <div
    class="window"
    class:animating={win.animating}
    class:focused
    role="dialog"
    aria-label={win.title}
    tabindex="-1"
    style:left="{win.x}px"
    style:top="{win.y}px"
    style:width="{win.w}px"
    style:height="{win.h}px"
    style:z-index={win.z}
    onpointerdown={() => manager.focus(win.id)}
  >
    <div
      class="chrome"
      role="toolbar"
      aria-label="Window controls and drag handle"
      tabindex="0"
      onpointerdown={onChromePointerDown}
      onpointermove={onChromePointerMove}
      onpointerup={onChromePointerUp}
      onpointercancel={onChromePointerUp}
    >
      <!-- Text-mode window controls: close on the left, minimize and zoom on
           the right, each a bracketed glyph like the DOS-era originals. -->
      <button class="ctl" aria-label="Close window" title="Close" onclick={() => manager.close(win.id)}
        >[■]</button
      >
      <span class="title">{win.title}</span>
      <button class="ctl" aria-label="Minimize window" title="Minimize" onclick={() => manager.minimize(win.id)}
        >[↓]</button
      >
      <button class="ctl" aria-label="Maximize window" title="Maximize" onclick={maximize}>[↑]</button>
    </div>

    <div class="content">{@render children()}</div>

    <!-- 4 edges + 4 corners; each one is a thin transparent strip with
         the appropriate resize cursor and a pointer-handler that drives
         the same generic resize logic. -->
    {#each ['n', 's', 'e', 'w', 'ne', 'nw', 'se', 'sw'] as const as edge (edge)}
      <div
        class="rz rz-{edge}"
        role="separator"
        aria-label="Resize {edge}"
        aria-orientation={edge === 'n' || edge === 's' ? 'horizontal' : 'vertical'}
        onpointerdown={(e) => onResizePointerDown(edge, e)}
        onpointermove={onResizePointerMove}
        onpointerup={onResizePointerUp}
        onpointercancel={onResizePointerUp}
      ></div>
    {/each}
  </div>
{/if}

<style>
  .window {
    position: absolute;
    display: flex;
    flex-direction: column;
    background: #000000;
    border: 4px double var(--color-dialog);
    box-shadow: var(--shadow-md);
    min-width: 360px;
    min-height: 220px;
  }
  /* Programmatic geometry changes (maximize/snap/restore) step instead of
     gliding: text-mode screens redrew, they did not tween. Drag and
     edge-resize stay frame-perfect. */
  .window.animating {
    transition:
      left 120ms steps(3),
      top 120ms steps(3),
      width 120ms steps(3),
      height 120ms steps(3);
  }
  .window.focused {
    border-color: var(--color-border-strong);
  }

  .chrome {
    display: flex;
    align-items: center;
    gap: 1ch;
    padding: 0 0.5ch;
    background: var(--color-dialog);
    color: var(--color-on-dialog);
    font-family: var(--font-display);
    font-size: 1.25rem;
    cursor: default;
    user-select: none;
    touch-action: none;
  }
  .window.focused .chrome {
    background: var(--color-select);
    color: var(--color-on-select);
  }
  .chrome:active {
    cursor: grabbing;
  }

  .ctl {
    min-width: 32px;
    min-height: 32px;
    padding: 0 0.25ch;
    font: inherit;
    color: inherit;
  }
  .ctl:hover {
    background: var(--color-on-select);
    color: var(--color-select);
  }

  .title {
    flex: 1;
    text-align: center;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .content {
    flex: 1;
    min-height: 0;
    display: flex;
    overflow: hidden;
  }

  /* ─── Resize handles ───────────────────────────────────────────────
     Hit areas are 6 px thick along edges, 12 px at corners. Corners
     sit on top of edges so diagonal cursors win at the intersection. */
  .rz {
    position: absolute;
    touch-action: none;
    background: transparent;
    z-index: 2;
  }
  .rz-n {
    top: 0;
    left: 0;
    right: 0;
    height: 6px;
    cursor: ns-resize;
  }
  .rz-s {
    bottom: 0;
    left: 0;
    right: 0;
    height: 6px;
    cursor: ns-resize;
  }
  .rz-e {
    top: 0;
    right: 0;
    bottom: 0;
    width: 6px;
    cursor: ew-resize;
  }
  .rz-w {
    top: 0;
    left: 0;
    bottom: 0;
    width: 6px;
    cursor: ew-resize;
  }
  .rz-nw {
    top: 0;
    left: 0;
    width: 12px;
    height: 12px;
    cursor: nwse-resize;
    z-index: 3;
  }
  .rz-ne {
    top: 0;
    right: 0;
    width: 12px;
    height: 12px;
    cursor: nesw-resize;
    z-index: 3;
  }
  .rz-sw {
    bottom: 0;
    left: 0;
    width: 12px;
    height: 12px;
    cursor: nesw-resize;
    z-index: 3;
  }
  .rz-se {
    bottom: 0;
    right: 0;
    width: 14px;
    height: 14px;
    cursor: nwse-resize;
    z-index: 3;
    /* Keep the classic visible grip on the SE corner so users know
       the window is resizable. */
    /* Text-mode resize grip. */
    display: flex;
    align-items: flex-end;
    justify-content: flex-end;
    color: var(--color-dialog);
    font-size: 12px;
    line-height: 1;
  }
  .rz-se::after {
    content: '◢';
  }

  /* ─── Mobile (phone) ─────────────────────────────────────────────────
     Below 640 px the windowing metaphor breaks down — a 360-px wide
     window and an 18-row terminal don't fit. Force
     the window to fill the desktop, hide the resize handles, and shrink
     the chrome so it doesn't eat half the height. The drag handle stays
     enabled but harmless (the window already fills the viewport). */
  @media (max-width: 640px) {
    .window {
      left: 0 !important;
      top: 0 !important;
      width: 100% !important;
      height: 100% !important;
      border: none;
      box-shadow: none;
    }
    .rz {
      display: none;
    }
  }
</style>
