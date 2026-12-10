<script lang="ts">
  import DownloadButton from './DownloadButton.svelte';
  import ExternalLink from './ExternalLink.svelte';
  import type { Resume } from '../lib/schema';
  import { CONTACT, CTA, HERO_ART, HERO_LEDE, PRINCIPLES } from '../lib/portfolio';
  import { blockLetters } from '../lib/blockletters';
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
  const art = HERO_ART.map(blockLetters);
  // "CKA: Certified Kubernetes Administrator" → "CKA". Entries without a
  // short acronym prefix are left out of the one-line summary.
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

<!-- Hero: the name in block letters, one sentence, one primary action
     (Hick's law). The terminal is offered as a prompt, not a third button. -->
<section class="hero" aria-labelledby="hero-name">
  <h1 id="hero-name" class="sr-only">{basics.name}</h1>
  <div class="art" aria-hidden="true">
    {#each art as word, i (i)}
      <svg
        viewBox="0 0 {word.width} {word.height}"
        style:width="{word.width / 10}ch"
        shape-rendering="crispEdges"
      >
        {#each word.rects as r, j (j)}<rect x={r.x} y={r.y} width={r.w} height={r.h} />{/each}
      </svg>
    {/each}
  </div>

  <p class="hero-role">
    {title}{#if basics.location?.city}<span class="hero-place">{`, ${basics.location.city}`}</span
      >{/if}
  </p>
  <p class="hero-lede">{HERO_LEDE}</p>

  <div class="actions">
    <a class="btn btn-primary" href={CTA.work.href}>{CTA.work.label}</a>
    <DownloadButton label={CTA.resume.label} />
  </div>

  <dl class="leaders hero-facts">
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
      <dd>{featured.length + systems.length} projects, {upstream.length} upstream contributions</dd>
    </div>
  </dl>

  <a class="prompt-link" href={CTA.terminal.href}>
    <span class="prompt-line"
      ><span aria-hidden="true">&gt;</span> {CTA.terminal.command}<span
        class="cursor"
        aria-hidden="true"
      ></span></span
    >
    <span class="prompt-text">{CTA.terminal.label}: this résumé also runs as a kubectl-style CLI</span>
  </a>
</section>

<!-- Work --------------------------------------------------------------- -->
<section id="work" class="band frame" tabindex="-1" aria-labelledby="work-h">
  <h2 id="work-h" class="frame-title">Work</h2>
  <p class="intro">
    My day job is internal, so open source is the part you can read. I author and maintain all of
    these.
  </p>

  <div class="featured-list">
    {#each featured as { config, entry } (config.url)}
      {@const name = shortOrgName(entry.organization)}
      <article class="featured frame dialog" aria-labelledby="featured-h-{name}">
        <h3 id="featured-h-{name}" class="frame-title">{name}</h3>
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

        <p class="featured-links">
          <ExternalLink class="btn btn-primary" href={config.website} context="{name} project website">
            {config.websiteLabel}
          </ExternalLink>
          {#if entry.url}
            <ExternalLink class="btn" href={entry.url} context="{name} on GitHub">
              View the GitHub repository
            </ExternalLink>
          {/if}
        </p>
        <p class="since">Since {formatYear(entry.startDate)}</p>
      </article>
    {/each}
  </div>

  <!-- Directory listings: name, year, description. Tables, because that is
       what this content is, and rows are easy to scan down (chunking). -->
  {#if systems.length > 0}
    <h3 class="sub-h">More projects</h3>
    <table class="listing">
      <thead>
        <tr><th scope="col">Name</th><th scope="col">Since</th><th scope="col">Description</th></tr>
      </thead>
      <tbody class="tap-links">
        {#each systems as system (system.url)}
          <tr>
            <th scope="row">
              {#if system.url}
                <ExternalLink href={system.url}>{shortOrgName(system.organization)}</ExternalLink>
              {:else}
                {shortOrgName(system.organization)}
              {/if}
            </th>
            <td class="year">{formatYear(system.startDate)}</td>
            <td>{system.summary}</td>
          </tr>
        {/each}
      </tbody>
    </table>
  {/if}

  {#if upstream.length > 0}
    <h3 class="sub-h">Upstream contributions</h3>
    <table class="listing">
      <thead>
        <tr><th scope="col">Project</th><th scope="col">Year</th><th scope="col">Change</th></tr>
      </thead>
      <tbody class="tap-links">
        {#each upstream as item (item.url)}
          <tr>
            <th scope="row">
              {#if item.url}
                <ExternalLink href={item.url}>{item.organization}</ExternalLink>
              {:else}
                {item.organization}
              {/if}
            </th>
            <td class="year">{formatYear(item.startDate)}</td>
            <td class="upstream-summary">{item.summary}</td>
          </tr>
        {/each}
      </tbody>
    </table>
  {/if}
</section>

<!-- Experience: a tree, employer as the node and each role a branch. -->
{#if groups.length > 0}
  <section id="experience" class="band frame" tabindex="-1" aria-labelledby="experience-h">
    <h2 id="experience-h" class="frame-title">Experience</h2>
    <ol class="tree">
      {#each groups as group, gi (group.name + gi)}
        <li class="company" class:current={!group.roles[0].endDate}>
          <div class="node tap-links">
            <h3>
              {#if group.url}
                <ExternalLink href={group.url}>{group.name}</ExternalLink>
              {:else}
                {group.name}
              {/if}
            </h3>
            <span class="dates">{span(group.startDate, group.roles[0].endDate)}</span>
          </div>
          <ol class="branches">
            {#each group.roles as r, ri (ri)}
              <li>
                <div class="node">
                  <h4>{r.position}</h4>
                  <span class="dates">{roleSpan(r.startDate, r.endDate)}</span>
                </div>
                {#if r.summary}<p>{r.summary}</p>{/if}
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
  <section id="education" class="band frame" tabindex="-1" aria-labelledby="education-h">
    <h2 id="education-h" class="frame-title">Education</h2>
    <ol class="tree">
      {#each resume.education ?? [] as e, i (i)}
        <li class="company">
          <div class="node tap-links">
            <h3>
              {#if e.url}
                <ExternalLink href={e.url}>{e.institution ?? ''}</ExternalLink>
              {:else}
                {e.institution}
              {/if}
            </h3>
          </div>
          <ol class="branches">
            <li>
              <div class="node">
                <h4>{e.studyType ? `${e.studyType}, ${e.area ?? ''}` : e.area}</h4>
                <span class="dates">{roleSpan(e.startDate, e.endDate)}</span>
              </div>
              {#if e.score}<p>{e.score}</p>{/if}
              {#if (e.courses ?? []).length > 0}
                <details class="why">
                  <summary>Coursework ({e.courses?.length})</summary>
                  <ul class="courses">
                    {#each e.courses ?? [] as course (course)}<li>{course}</li>{/each}
                  </ul>
                </details>
              {/if}
            </li>
          </ol>
        </li>
      {/each}
    </ol>

    {#if certificates.length > 0}
      <h3 class="sub-h">Certifications</h3>
      <table class="listing">
        <thead>
          <tr><th scope="col">Certificate</th><th scope="col">Date</th><th scope="col">Issuer</th></tr>
        </thead>
        <tbody class="tap-links">
          {#each certificates as c, i (i)}
            <tr>
              <th scope="row">
                {#if c.url}
                  <ExternalLink href={c.url}>{c.name ?? ''}</ExternalLink>
                {:else}
                  {c.name}
                {/if}
              </th>
              <td class="year">{formatMonthYear(c.date)}</td>
              <td>{c.issuer}</td>
            </tr>
          {/each}
        </tbody>
      </table>
    {/if}
  </section>
{/if}

<!-- About -------------------------------------------------------------- -->
<section id="about" class="band frame" tabindex="-1" aria-labelledby="about-h">
  <h2 id="about-h" class="frame-title">About</h2>
  {#if basics.summary}<p class="intro">{basics.summary}</p>{/if}

  <h3 class="sub-h">How I work</h3>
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
    <dl class="leaders">
      {#each resume.skills as skill (skill.name)}
        <div>
          <dt>{skill.name}</dt>
          <dd>{(skill.keywords ?? []).join(', ')}</dd>
        </div>
      {/each}
    </dl>
  {/if}

  {#if (resume.languages ?? []).length > 0}
    <h3 class="sub-h">Languages</h3>
    <dl class="leaders">
      {#each resume.languages ?? [] as lang (lang.language)}
        <div>
          <dt>{lang.language}</dt>
          <dd>{lang.fluency ?? ''}</dd>
        </div>
      {/each}
    </dl>
  {/if}

  {#if (resume.interests ?? []).length > 0}
    <h3 class="sub-h">Outside work</h3>
    <dl class="leaders">
      {#each resume.interests ?? [] as interest (interest.name)}
        <div>
          <dt>{interest.name}</dt>
          <dd>{(interest.keywords ?? []).join(', ')}</dd>
        </div>
      {/each}
    </dl>
  {/if}
</section>

<!-- Contact: the page ends on a clear next step (peak-end rule). -->
<section class="contact frame dialog" aria-labelledby="contact-h">
  <h2 id="contact-h" class="frame-title">{CONTACT.heading}</h2>
  <p>{CONTACT.body}</p>
  <div class="actions">
    {#if basics.email}
      <a class="btn btn-primary" href="mailto:{basics.email}">{CTA.contact.label}</a>
    {/if}
    <DownloadButton label={CTA.resume.label} />
  </div>
</section>

<style>
  /* Page column ----------------------------------------------------------- */
  .hero,
  .band,
  .contact {
    /* An explicit width is load-bearing: <main> is a column flex container,
       and a cross-axis `margin: auto` cancels the default stretch, leaving
       each band shrink-wrapped to its own content instead of the column. */
    width: calc(100% - 2 * var(--page-pad));
    max-width: var(--page-max);
    margin-inline: auto;
  }

  /* Hero ------------------------------------------------------------------ */
  .hero {
    padding-block: clamp(2.5rem, 7vw, 4.5rem) 1rem;
  }
  .art {
    display: flex;
    flex-direction: column;
    gap: 1.25rem;
    /* 58 columns at most; one column is 1ch of this font size. */
    font-family: var(--font-mono);
    font-size: clamp(6px, calc((100vw - 6ch) / 36), 1.25rem);
    color: var(--color-accent);
  }
  .art svg {
    display: block;
    max-width: 100%;
    height: auto;
    fill: currentColor;
  }
  .hero-role {
    margin: 1.5rem 0 0;
    font-family: var(--font-display);
    font-size: clamp(1.9rem, 4.5vw, 2.75rem);
    line-height: 1.1;
  }
  .hero-place {
    color: var(--color-text-muted);
  }
  .hero-lede {
    margin: 1rem 0 1.75rem;
    max-width: 62ch;
    font-size: clamp(1rem, 1.6vw, 1.1rem);
  }
  .actions {
    display: flex;
    flex-wrap: wrap;
    gap: 0.75rem 1ch;
  }

  /* BIOS-setup style key/value rows with dot leaders. */
  .leaders {
    margin: 0;
    max-width: 96ch;
  }
  .leaders div {
    display: flex;
    gap: 1ch;
    padding: 0.15rem 0;
  }
  .leaders dt {
    flex: none;
    display: flex;
    width: 32ch;
    max-width: 45%;
    overflow: hidden;
    color: var(--color-accent);
    white-space: nowrap;
  }
  .leaders dt::after {
    content: ' ........................................................................';
    color: var(--color-text-muted);
    overflow: hidden;
  }
  .leaders dd {
    margin: 0;
  }
  .hero-facts {
    margin-top: 2.25rem;
  }
  .hero-facts dt {
    width: 14ch;
  }

  .prompt-link {
    display: inline-flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: 0.25rem 2ch;
    margin-top: 2rem;
    padding: 0.5rem 1ch;
    color: var(--color-text);
    text-decoration: none;
  }
  .prompt-line {
    font-family: var(--font-display);
    font-size: 1.6rem;
    color: var(--color-accent);
  }
  .prompt-text {
    text-decoration: underline;
    text-underline-offset: 0.2em;
  }
  .prompt-link:hover .prompt-line {
    color: inherit;
  }

  /* Framed bands ---------------------------------------------------------- */
  .band {
    margin-top: 3.5rem;
  }
  /* Scroll targets are focused programmatically after in-page navigation so
     assistive tech follows along. They are not tab stops or controls, so they
     take the focus without drawing a ring around a whole page section. */
  .band:focus,
  .band:focus-visible {
    outline: none;
  }
  .intro {
    margin: 0 0 1.5rem;
    max-width: 72ch;
  }
  .sub-h {
    display: flex;
    align-items: center;
    gap: 1ch;
    margin: 2.75rem 0 1rem;
    font-size: 1.75rem;
    color: var(--color-accent);
  }
  .sub-h::after {
    content: '';
    flex: 1;
    border-top: 2px solid var(--color-border);
  }

  /* Featured projects: grey dialogs ---------------------------------------- */
  .featured-list {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 46ch), 1fr));
    gap: 3rem 4ch;
    margin: 2.5rem 2ch 1rem 0;
  }
  .featured {
    display: flex;
    flex-direction: column;
    padding-top: 2.25rem;
  }
  .thesis {
    margin: 0 0 1rem;
    font-family: var(--font-display);
    font-size: 1.6rem;
    line-height: 1.15;
  }
  .featured-system {
    margin: 0;
  }
  .why {
    margin-top: 1rem;
  }
  .why summary {
    display: inline-flex;
    align-items: center;
    min-height: var(--tap);
    font-weight: 700;
    list-style: none;
    cursor: pointer;
  }
  .why summary::-webkit-details-marker {
    display: none;
  }
  .why summary::before {
    content: '[+]';
    margin-right: 1ch;
  }
  .why[open] summary::before {
    content: '[-]';
  }
  .why summary:hover {
    background: var(--color-select);
    color: var(--color-on-select);
  }
  .why h4 {
    margin: 0.75rem 0 0.25rem;
    font-size: 1.4rem;
  }
  .why p {
    margin: 0;
  }
  .featured-links {
    display: flex;
    flex-wrap: wrap;
    gap: 0.75rem 1ch;
    margin: auto 0 0;
    padding-top: 1.5rem;
  }
  .since {
    margin: 0.75rem 0 0;
    font-size: 0.85rem;
  }

  /* Directory listing ----------------------------------------------------- */
  .listing {
    width: 100%;
    border-collapse: collapse;
    font-size: 0.95rem;
  }
  .listing thead th {
    padding: 0.25rem 1ch;
    border-bottom: var(--frame);
    color: var(--color-accent);
    font-weight: 400;
    font-family: var(--font-display);
    font-size: 1.35rem;
    text-align: left;
  }
  .listing th[scope='row'],
  .listing td {
    padding: 0.6rem 1ch;
    vertical-align: top;
    text-align: left;
  }
  .listing th[scope='row'] {
    width: 22ch;
    font-weight: 700;
  }
  .listing td + td,
  .listing th + td,
  .listing thead th + th {
    border-left: 2px solid var(--color-border);
  }
  .listing .year {
    width: 10ch;
    white-space: nowrap;
    font-variant-numeric: tabular-nums;
  }
  .listing tbody tr:hover {
    background: var(--color-select);
    color: var(--color-on-select);
  }
  .listing tbody tr:hover :global(a) {
    color: inherit;
  }

  /* Tree ------------------------------------------------------------------ */
  .tree,
  .branches,
  .courses {
    list-style: none;
    margin: 0;
    padding: 0;
  }
  .company + .company {
    margin-top: 2rem;
  }
  .node {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    justify-content: space-between;
    gap: 0.25rem 2ch;
  }
  .company h3 {
    margin: 0;
    font-size: 1.9rem;
  }
  .company h3::before {
    content: '■ ';
    color: var(--color-text-muted);
  }
  .company.current h3::before {
    color: var(--color-accent);
  }
  .dates {
    font-size: 0.9rem;
    font-variant-numeric: tabular-nums;
    color: var(--color-text-muted);
    white-space: nowrap;
  }
  .branches {
    margin-left: 0.55ch;
  }
  .branches > li {
    position: relative;
    padding: 0.75rem 0 0 4ch;
  }
  /* ├─ and └─ drawn with borders, so they line up at any font size. */
  .branches > li::before {
    content: '';
    position: absolute;
    left: 0;
    top: 0;
    bottom: 0;
    border-left: 2px solid var(--color-border);
  }
  .branches > li:last-child::before {
    bottom: auto;
    height: 1.55rem;
  }
  .branches > li::after {
    content: '';
    position: absolute;
    left: 0;
    top: 1.55rem;
    width: 3ch;
    border-top: 2px solid var(--color-border);
  }
  .branches h4 {
    margin: 0;
    font-family: var(--font-body);
    font-size: 1rem;
    font-weight: 700;
  }
  .branches p {
    margin: 0.25rem 0 0;
    max-width: 78ch;
    color: var(--color-text-muted);
  }
  .courses {
    columns: 2 26ch;
    gap: 4ch;
  }
  .courses li::before {
    content: '- ';
    color: var(--color-text-muted);
  }

  /* About ----------------------------------------------------------------- */
  .principles {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 30ch), 1fr));
    gap: 1.5rem 4ch;
    list-style: none;
    margin: 0;
    padding: 0;
  }
  .principles h4 {
    margin: 0 0 0.35rem;
    font-size: 1.5rem;
  }
  .principles h4::before {
    content: '► ';
    color: var(--color-accent);
  }
  .principles p {
    margin: 0;
    color: var(--color-text-muted);
  }

  /* Contact dialog -------------------------------------------------------- */
  .contact {
    max-width: 72ch;
    margin-block: 5rem;
    padding-top: 2.5rem;
    text-align: center;
  }
  .contact p {
    margin: 0 auto 1.75rem;
    max-width: 56ch;
  }
  .contact .actions {
    justify-content: center;
  }

  /* Phones ---------------------------------------------------------------- */
  @media (max-width: 640px) {
    .leaders div {
      flex-direction: column;
      gap: 0;
    }
    .leaders dt {
      width: auto;
      max-width: none;
    }
    .leaders dt::after {
      content: none;
    }
    .featured-list {
      margin-right: 1ch;
    }
    /* Listing rows stack: name and year on one line, description below. */
    .listing thead {
      display: none;
    }
    .listing,
    .listing tbody {
      display: block;
    }
    .listing tr {
      display: grid;
      grid-template-columns: 1fr auto;
      padding: 0.6rem 0;
      border-bottom: 2px solid var(--color-border);
    }
    .listing th[scope='row'],
    .listing td {
      padding: 0 0.5ch;
      width: auto;
    }
    .listing td + td,
    .listing th + td {
      border-left: 0;
    }
    .listing td:last-child {
      grid-column: 1 / -1;
      margin-top: 0.4rem;
    }
  }
</style>
