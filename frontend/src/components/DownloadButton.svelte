<script lang="ts">
  import { fetchResume } from '../lib/wasm';
  import { downloadResumePdf } from '../lib/pdf';
  import { CTA } from '../lib/portfolio';

  let { label, primary = false }: { label?: string; primary?: boolean } = $props();

  let downloading = $state(false);

  // Always refetch on click so the PDF reflects the in-WASM state at
  // download time (the user can mutate it via the terminal between views).
  async function handleClick() {
    if (downloading) return;
    downloading = true;
    try {
      const fresh = await fetchResume();
      await downloadResumePdf(fresh);
    } finally {
      downloading = false;
    }
  }
</script>

<button
  type="button"
  class="btn"
  class:btn-primary={primary}
  class:btn-icon={!label}
  onclick={handleClick}
  aria-disabled={downloading}
  aria-busy={downloading}
  aria-label={label ? undefined : CTA.resume.label}
  title={label ? undefined : CTA.resume.label}
>
  {#if label}
    <span aria-live="polite">{downloading ? 'Generating…' : label}</span>
  {:else}
    <span aria-live="polite">{downloading ? 'Wait…' : 'PDF'}</span>
  {/if}
</button>
