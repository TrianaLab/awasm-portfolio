<script lang="ts">
  import DownloadButton from './DownloadButton.svelte';
  import ExternalLink from './ExternalLink.svelte';
  import TimelineEntry from './TimelineEntry.svelte';
  import type { Resume } from '../lib/schema';
  import { CONTACT, CTA, HERO_LEDE, PRINCIPLES } from '../lib/portfolio';
  import {
    currentRole,
    experienceGroups,
    featuredProjects,
    formatMonthYear,
    formatYear,
    headlineTitle,
    selectedSystems,
    shortOrgName,
    upstreamContributions,
  } from '../lib/resume-select';

  let { resume }: { resume: Resume } = $props();

  const basics = $derived(resume.basics ?? {});
  const title = $derived(headlineTitle(resume));
  const now = $derived(currentRole(resume));
  const featured = $derived(featuredProjects(resume));
  const systems = $derived(selectedSystems(resume));
  const upstream = $derived(upstreamContributions(resume));
  const groups = $derived(experienceGroups(resume));
  const certificates = $derived(resume.certificates ?? []);
  // "CKA: Certified Kubernetes Administrator" → "CKA". Entries without an
  // acronym prefix keep their full name.
  const certShort = $derived(
    certificates.map((c) => (c.name ?? '').split(':')[0].trim()).filter((n) => n.length <= 6),
  );

  /** Company header: years are enough for the outer span. */
  function span(start?: string, end?: string): string {
    const from = formatYear(start);
    const to = end ? formatYear(end) : 'Present';
    return from && from !== to ? `${from} – ${to}` : to;
  }

  /** Individual roles: months, so two promotions in one year stay distinct. */
  function roleSpan(start?: string, end?: string): string {
    const from = formatMonthYear(start);
    const to = end ? formatMonthYear(end) : 'Present';
    return from ? `${from} – ${to}` : to;
  }
</script>

<!-- Hero: one sentence, one primary action (Hick's law), the terminal as an
     optional detour rather than a third competing button. -->
<section class="hero" aria-labelledby="hero-name">
  <div class="hero-inner">
    <h1 id="hero-name">{basics.name}</h1>
    <p class="hero-role">
      {title}{#if basics.location?.city}<span class="hero-place">{` in ${basics.location.city}`}</span>{/if}
    </p>
    <p class="hero-lede">{HERO_LEDE}</p>
    <div class="actions">
      <a class="btn btn-primary btn-lg" href={CTA.work.href}>{CTA.work.label}</a>
      <DownloadButton label={CTA.resume.label} />
    </div>

    <dl class="hero-facts">
      {#if now?.position}
        <div>
          <dt>Now</dt>
          <dd>{now.position}, {now.name}</dd>
        </div>
      {/if}
      {#if certShort.length > 0}
        <div>
          <dt>Certified</dt>
          <dd>{certShort.join(', ')}</dd>
        </div>
      {/if}
      <div>
        <dt>Open source</dt>
        <dd>{featured.length + systems.length} projects, {upstream.length} upstream</dd>
      </div>
    </dl>
  </div>

  <a class="hero-cmd" href={CTA.terminal.href}>
    <code><span class="prompt" aria-hidden="true">$</span> {CTA.terminal.command}</code>
    <span class="hero-cmd-text">
      This résumé also runs as a kubectl-style CLI in WebAssembly. <u>{CTA.terminal.label}</u>
    </span>
  </a>
</section>

<!-- Work --------------------------------------------------------------- -->
<section id="work" class="band" tabindex="-1" aria-labelledby="work-h">
  <header class="band-head">
    <h2 id="work-h">Work</h2>
    <p>
      My day job is internal, so open source is the part you can read. I author and maintain all of these.
    </p>
  </header>

  <div class="featured-list">
    {#each featured as { config, entry } (config.url)}
      {@const name = shortOrgName(entry.organization)}
      <article class="featured" aria-labelledby="featured-h-{name}">
        <div class="featured-head">
          <h3 id="featured-h-{name}">{name}</h3>
          <span class="since">Since {formatYear(entry.startDate)}</span>
        </div>
        <p class="thesis">{config.thesis}</p>
        <p class="featured-system">{entry.summary}</p>

        <!-- Progressive disclosure: the reasoning is there for whoever wants
             it without doubling the length of the first read. -->
        <details class="why">
          <summary>Why I built it</summary>
          <h4>The problem</h4>
          <p>{config.problem}</p>
          <h4>The approach</h4>
          <p>{config.approach}</p>
        </details>

        <p class="featured-links tap-links">
          <ExternalLink href={config.website} context="{name} project website">
            {config.websiteLabel}
          </ExternalLink>
          {#if entry.url}
            <ExternalLink href={entry.url} context="{name} on GitHub">
              View the GitHub repository
            </ExternalLink>
          {/if}
        </p>
      </article>
    {/each}
  </div>

  {#if systems.length > 0}
    <h3 class="sub-h">More projects</h3>
    <!-- The whole card is the link target (Fitts's law). -->
    <ul class="cards">
      {#each systems as system (system.url)}
        <li class="card">
          <h4>
            {#if system.url}
              <ExternalLink href={system.url}>{shortOrgName(system.organization)}</ExternalLink>
            {:else}
              {shortOrgName(system.organization)}
            {/if}
          </h4>
          <p>{system.summary}</p>
          <span class="card-meta">Since {formatYear(system.startDate)}</span>
        </li>
      {/each}
    </ul>
  {/if}

  {#if upstream.length > 0}
    <h3 class="sub-h">Upstream contributions</h3>
    <ul class="upstream tap-links">
      {#each upstream as item (item.url)}
        <li>
          <span class="upstream-org">
            {#if item.url}
              <ExternalLink href={item.url}>{item.organization}</ExternalLink>
            {:else}
              {item.organization}
            {/if}
            <span class="upstream-year">{formatYear(item.startDate)}</span>
          </span>
          <span class="upstream-summary">{item.summary}</span>
        </li>
      {/each}
    </ul>
  {/if}
</section>

<!-- Experience --------------------------------------------------------- -->
{#if groups.length > 0}
  <section id="experience" class="band" tabindex="-1" aria-labelledby="experience-h">
    <header class="band-head">
      <h2 id="experience-h">Experience</h2>
    </header>
    <ol class="timeline">
      {#each groups as group, gi (group.name + gi)}
        <li class="company" class:current={!group.roles[0].endDate}>
          <div class="company-head tap-links">
            <h3>
              {#if group.url}
                <ExternalLink href={group.url}>{group.name}</ExternalLink>
              {:else}
                {group.name}
              {/if}
            </h3>
            <span class="dates">{span(group.startDate, group.roles[0].endDate)}</span>
          </div>
          <ol class="roles">
            {#each group.roles as r, ri (ri)}
              <li class="role">
                <div class="role-head">
                  <h4>{r.position}</h4>
                  <span class="dates">{roleSpan(r.startDate, r.endDate)}</span>
                </div>
                {#if r.summary}
                  <p class="role-summary">{r.summary}</p>
                {/if}
              </li>
            {/each}
          </ol>
        </li>
      {/each}
    </ol>
  </section>
{/if}

<!-- Education ---------------------------------------------------------- -->
{#if (resume.education ?? []).length > 0 || certificates.length > 0}
  <section id="education" class="band" tabindex="-1" aria-labelledby="education-h">
    <header class="band-head">
      <h2 id="education-h">Education</h2>
    </header>
    <div class="edu-grid">
      <div class="entries">
        {#each resume.education ?? [] as e, i (i)}
          <TimelineEntry
            title={e.studyType ? `${e.studyType}, ${e.area ?? ''}` : e.area}
            subtitle={e.institution}
            startDate={e.startDate}
            endDate={e.endDate}
            url={e.url}
            summary={e.score}
            highlights={e.courses}
            highlightsLabel="Coursework"
          />
        {/each}
      </div>

      {#if certificates.length > 0}
        <div>
          <h3 class="sub-h sub-h-first">Certifications</h3>
          <div class="entries">
            {#each certificates as c, i (i)}
              <TimelineEntry title={c.name} subtitle={c.issuer} startDate={c.date} url={c.url} point />
            {/each}
          </div>
        </div>
      {/if}
    </div>
  </section>
{/if}

<!-- About -------------------------------------------------------------- -->
<section id="about" class="band" tabindex="-1" aria-labelledby="about-h">
  <header class="band-head">
    <h2 id="about-h">About</h2>
    {#if basics.summary}<p>{basics.summary}</p>{/if}
  </header>

  <h3 class="sub-h sub-h-first">How I work</h3>
  <ul class="principles">
    {#each PRINCIPLES as p (p.title)}
      <li>
        <h4>{p.title}</h4>
        <p>{p.body}</p>
      </li>
    {/each}
  </ul>

  {#if resume.skills && resume.skills.length > 0}
    <h3 class="sub-h">Tools I reach for</h3>
    <dl class="skills">
      {#each resume.skills as skill (skill.name)}
        <div>
          <dt>{skill.name}</dt>
          <dd>
            <ul class="chips">
              {#each skill.keywords ?? [] as k (k)}<li>{k}</li>{/each}
            </ul>
          </dd>
        </div>
      {/each}
    </dl>
  {/if}

  <div class="about-grid">
    {#if (resume.languages ?? []).length > 0}
      <div>
        <h3 class="sub-h">Languages</h3>
        <dl class="pairs">
          {#each resume.languages ?? [] as lang (lang.language)}
            <div>
              <dt>{lang.language}</dt>
              <dd>{lang.fluency ?? ''}</dd>
            </div>
          {/each}
        </dl>
      </div>
    {/if}

    {#if (resume.interests ?? []).length > 0}
      <div>
        <h3 class="sub-h">Outside work</h3>
        <dl class="pairs">
          {#each resume.interests ?? [] as interest (interest.name)}
            <div>
              <dt>{interest.name}</dt>
              <dd>{(interest.keywords ?? []).join(', ')}</dd>
            </div>
          {/each}
        </dl>
      </div>
    {/if}
  </div>
</section>

<!-- Contact: the page ends on a clear next step (peak-end rule). -->
<section class="band contact" aria-labelledby="contact-h">
  <h2 id="contact-h">{CONTACT.heading}</h2>
  <p>{CONTACT.body}</p>
  <div class="actions">
    {#if basics.email}
      <a class="btn btn-primary btn-lg" href="mailto:{basics.email}">{CTA.contact.label}</a>
    {/if}
    <DownloadButton label={CTA.resume.label} />
  </div>
</section>

<style>
  /* Shared page column ------------------------------------------------ */
  .hero,
  .band {
    /* width:100% is load-bearing: <main> is a column flex container, and a
       cross-axis `margin: auto` cancels the default stretch, leaving each
       band shrink-wrapped to its own content instead of the page width. */
    width: 100%;
    max-width: var(--page-max);
    margin: 0 auto;
    padding-inline: var(--page-pad);
  }

  /* Hero -------------------------------------------------------------- */
  .hero {
    padding-block: clamp(3rem, 10vw, 7rem) clamp(2.5rem, 6vw, 4rem);
  }
  .hero h1 {
    margin: 0;
    font-size: clamp(3rem, 11vw, 7.5rem);
    font-weight: 800;
    font-variation-settings: 'opsz' 96;
    line-height: 0.92;
    letter-spacing: -0.045em;
  }
  .hero-role {
    margin: 1rem 0 0;
    font-family: var(--font-display);
    font-size: clamp(1.25rem, 2.8vw, 1.75rem);
    font-weight: 600;
    color: var(--color-accent);
  }
  .hero-place {
    color: var(--color-text-muted);
  }
  .hero-lede {
    margin: 1.5rem 0 2rem;
    max-width: 38ch;
    font-size: clamp(1.15rem, 2.1vw, 1.45rem);
    line-height: 1.45;
  }
  .actions {
    display: flex;
    flex-wrap: wrap;
    gap: 0.75rem;
  }
  .btn-lg {
    min-height: 52px;
    padding: 0 1.5rem;
    font-size: 1.02rem;
  }

  .hero-facts {
    display: flex;
    flex-wrap: wrap;
    gap: 1rem 2.5rem;
    margin: 3rem 0 0;
  }
  .hero-facts dt {
    font-size: 0.85rem;
    color: var(--color-text-muted);
  }
  .hero-facts dd {
    margin: 0.1rem 0 0;
    font-weight: 700;
  }

  .hero-cmd {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 0.5rem 1.25rem;
    margin-top: 2.5rem;
    padding: 0.9rem 1.1rem;
    border: 1px dashed var(--color-border-strong);
    border-radius: var(--radius-md);
    color: var(--color-text-muted);
    text-decoration: none;
    transition:
      border-color var(--transition),
      background var(--transition);
  }
  .hero-cmd:hover {
    border-color: var(--color-accent);
    background: var(--color-accent-soft);
    text-decoration: none;
  }
  .hero-cmd code {
    font-family: var(--font-mono);
    font-size: 0.95rem;
    color: var(--color-text);
  }
  .prompt {
    color: var(--color-accent);
  }
  .hero-cmd-text {
    font-size: 0.92rem;
  }
  .hero-cmd u {
    color: var(--color-accent);
    text-underline-offset: 0.2em;
  }

  /* Bands ------------------------------------------------------------- */
  .band {
    padding-block: clamp(3rem, 7vw, 5rem);
  }
  /* Scroll targets are focused programmatically after in-page navigation so
     assistive tech follows along. They are not tab stops or controls, so they
     take the focus without drawing a ring around a whole page section. */
  .band:focus,
  .band:focus-visible {
    outline: none;
  }
  .band-head {
    margin-bottom: 2rem;
  }
  .band-head h2,
  .contact h2 {
    margin: 0;
    font-size: clamp(2rem, 5vw, 3rem);
    font-weight: 800;
  }
  .band-head p {
    margin: 0.75rem 0 0;
    max-width: 66ch;
    color: var(--color-text-muted);
    font-size: 1.05rem;
  }
  .sub-h {
    margin: 3.5rem 0 1.1rem;
    font-size: 1.3rem;
    font-weight: 600;
  }
  .sub-h-first {
    margin-top: 0;
  }
  .entries {
    display: flex;
    flex-direction: column;
    gap: 0.75rem;
  }
  .dates,
  .since,
  .card-meta,
  .upstream-year {
    font-size: 0.85rem;
    font-variant-numeric: tabular-nums;
    color: var(--color-text-muted);
    white-space: nowrap;
  }

  /* Featured projects ------------------------------------------------- */
  .featured-list {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 440px), 1fr));
    gap: 1.25rem;
  }
  .featured {
    display: flex;
    flex-direction: column;
    padding: clamp(1.4rem, 3vw, 2.1rem);
    border: 1px solid var(--color-border);
    border-radius: var(--radius-lg);
    background: var(--color-bg-elevated);
  }
  .featured-head {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    gap: 1rem;
  }
  .featured h3 {
    margin: 0;
    font-size: clamp(2rem, 4.5vw, 2.75rem);
    font-weight: 800;
  }
  .thesis {
    margin: 0.75rem 0 1rem;
    font-family: var(--font-display);
    font-size: clamp(1.1rem, 1.8vw, 1.3rem);
    font-weight: 600;
    line-height: 1.35;
  }
  .featured-system {
    margin: 0;
    color: var(--color-text-muted);
  }
  .why {
    margin-top: 1.25rem;
    border-top: 1px solid var(--color-border);
  }
  .why summary {
    display: flex;
    align-items: center;
    min-height: var(--tap);
    font-weight: 700;
    list-style: none;
    cursor: pointer;
  }
  .why summary::-webkit-details-marker {
    display: none;
  }
  .why summary::after {
    content: '';
    width: 0.5em;
    height: 0.5em;
    margin-left: 0.6em;
    border-right: 2px solid currentColor;
    border-bottom: 2px solid currentColor;
    transform: translateY(-0.15em) rotate(45deg);
    transition: transform var(--transition);
  }
  .why[open] summary::after {
    transform: translateY(0.1em) rotate(-135deg);
  }
  .why summary:hover {
    color: var(--color-accent);
  }
  .why h4 {
    margin: 0.5rem 0 0.25rem;
    font-size: 1rem;
  }
  .why p {
    margin: 0 0 0.75rem;
    color: var(--color-text-muted);
  }
  .featured-links {
    display: flex;
    flex-wrap: wrap;
    /* Row gap clears the .tap-links hit boxes when these wrap on a phone. */
    gap: 0.6rem 1.5rem;
    margin: auto 0 0;
    padding-top: 1.25rem;
    font-weight: 700;
  }

  /* Project cards ----------------------------------------------------- */
  .cards {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 280px), 1fr));
    gap: 1rem;
    list-style: none;
    margin: 0;
    padding: 0;
  }
  .card {
    position: relative;
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
    padding: 1.25rem 1.35rem;
    border: 1px solid var(--color-border);
    border-radius: var(--radius-md);
    background: var(--color-bg-elevated);
    transition: border-color var(--transition);
  }
  .card:has(:global(a:hover)) {
    border-color: var(--color-accent);
  }
  .card:has(:global(a:focus-visible)) {
    outline: 2px solid var(--color-accent);
    outline-offset: 2px;
  }
  .card h4 {
    margin: 0;
    font-size: 1.3rem;
  }
  /* Stretch the title link over the whole card. */
  .card :global(a::after) {
    content: '';
    position: absolute;
    inset: 0;
    border-radius: inherit;
  }
  .card :global(a:focus-visible) {
    outline: none;
  }
  .card p {
    margin: 0;
    font-size: 0.95rem;
    color: var(--color-text-muted);
  }
  .card-meta {
    margin-top: auto;
  }

  /* Upstream ---------------------------------------------------------- */
  .upstream {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 320px), 1fr));
    gap: 1.25rem 2.5rem;
    list-style: none;
    margin: 0;
    padding: 0;
  }
  .upstream li {
    padding-left: 1rem;
    border-left: 2px solid var(--color-border);
  }
  .upstream-org {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    gap: 1rem;
    font-weight: 700;
  }
  .upstream-summary {
    display: block;
    /* Clears the .tap-links hit-box overlay on the organisation link above. */
    margin-top: 0.5rem;
    font-size: 0.92rem;
    color: var(--color-text-muted);
  }

  /* Experience -------------------------------------------------------- */
  .timeline {
    list-style: none;
    margin: 0;
    padding: 0;
  }
  .company {
    position: relative;
    padding: 0 0 2.25rem 1.75rem;
    border-left: 2px solid var(--color-border);
  }
  .company:last-child {
    padding-bottom: 0;
  }
  .company::before {
    content: '';
    position: absolute;
    left: -7px;
    top: 0.45rem;
    width: 12px;
    height: 12px;
    border-radius: 50%;
    background: var(--color-bg);
    border: 2px solid var(--color-border-strong);
  }
  .company.current::before {
    background: var(--color-accent);
    border-color: var(--color-accent);
  }
  .company-head,
  .role-head {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    justify-content: space-between;
    gap: 0.25rem 1rem;
  }
  .company-head h3 {
    margin: 0;
    font-size: 1.5rem;
  }
  .roles {
    list-style: none;
    margin: 0;
    padding: 0;
  }
  .role {
    padding-top: 1rem;
  }
  .role-head h4 {
    margin: 0;
    font-family: var(--font-body);
    font-size: 1.05rem;
    letter-spacing: 0;
  }
  .role-summary {
    margin: 0.35rem 0 0;
    max-width: 72ch;
    color: var(--color-text-muted);
  }

  /* Education --------------------------------------------------------- */
  .edu-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 420px), 1fr));
    gap: 2.5rem;
    align-items: start;
  }

  /* About ------------------------------------------------------------- */
  .principles {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 260px), 1fr));
    gap: 1.5rem 2.5rem;
    list-style: none;
    margin: 0;
    padding: 0;
  }
  .principles h4 {
    margin: 0 0 0.4rem;
    font-size: 1.15rem;
  }
  .principles p {
    margin: 0;
    color: var(--color-text-muted);
  }
  .skills {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 340px), 1fr));
    gap: 1.25rem 2.5rem;
    margin: 0;
  }
  .skills dt,
  .pairs dt {
    font-weight: 700;
  }
  .skills dd {
    margin: 0.5rem 0 0;
  }
  .chips {
    display: flex;
    flex-wrap: wrap;
    gap: 0.4rem;
    list-style: none;
    margin: 0;
    padding: 0;
  }
  .chips li {
    padding: 0.2rem 0.65rem;
    border-radius: 999px;
    background: var(--color-bg-subtle);
    font-size: 0.88rem;
  }
  .about-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 340px), 1fr));
    gap: 0 2.5rem;
  }
  .pairs {
    margin: 0;
    display: flex;
    flex-direction: column;
    gap: 0.6rem;
  }
  .pairs div {
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    gap: 0.25rem 1rem;
    padding-bottom: 0.6rem;
    border-bottom: 1px solid var(--color-border);
  }
  .pairs dd {
    margin: 0;
    color: var(--color-text-muted);
  }

  /* Contact ----------------------------------------------------------- */
  .contact {
    padding-block: clamp(3rem, 8vw, 6rem);
    border-top: 1px solid var(--color-border);
  }
  .contact p {
    margin: 0.75rem 0 1.75rem;
    max-width: 52ch;
    font-size: 1.15rem;
    color: var(--color-text-muted);
  }
</style>
