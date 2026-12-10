<script lang="ts">
  import DownloadButton from './DownloadButton.svelte';
  import ExternalLink from './ExternalLink.svelte';
  import type { Resume } from '../lib/schema';
  import { CONTACT, CTA, HERO_ART, HERO_LEDE, PRINCIPLES } from '../lib/portfolio';
  import { DOMAIN } from '../lib/config';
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
  // neofetch's `user@host` line: first name @ the site's domain.
  const user = $derived((basics.name ?? 'user').split(' ')[0].toLowerCase());
  // "CKA: Certified Kubernetes Administrator" → "CKA". Entries without a
  // short acronym prefix are left out of the one-line summary.
  const certShort = $derived(
    certificates.map((c) => (c.name ?? '').split(':')[0].trim()).filter((n) => n.length <= 6),
  );
  // neofetch ends with the terminal's colour swatches: Tango's eight.
  const SWATCHES = ['#555753', '#cc0000', '#4e9a06', '#c4a000', '#3465a4', '#75507b', '#06989a', '#d3d7cf'];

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

<div class="desk">
  <!-- Hero: neofetch. Block lettering beside `key: value` facts, then one
       sentence and one primary action (Hick's law); the terminal is offered
       as a prompt rather than a third button. -->
  <section class="win focus hero" aria-labelledby="hero-name">
    <p class="win-title" aria-hidden="true">{user}@{DOMAIN}: ~</p>
    <div class="win-body">
      <div class="neofetch">
        <div class="art" aria-hidden="true">
          {#each art as word, i (i)}
            <svg viewBox="0 0 {word.width} {word.height}" shape-rendering="crispEdges">
              {#each word.rects as r, j (j)}<rect x={r.x} y={r.y} width={r.w} height={r.h} />{/each}
            </svg>
          {/each}
        </div>
        <div class="info">
          <h1 id="hero-name" class="sr-only">{basics.name}</h1>
          <p class="userhost" aria-hidden="true">{user}<span>@</span>{DOMAIN}</p>
          <p class="rule" aria-hidden="true">{'-'.repeat(user.length + DOMAIN.length + 1)}</p>
          <dl class="kv">
            {#if title}
              <div><dt>Role</dt><dd>{title}</dd></div>
            {/if}
            {#if basics.location?.city}
              <div>
                <dt>Location</dt>
                <dd>{basics.location.city}{basics.location.countryCode ? `, ${basics.location.countryCode}` : ''}</dd>
              </div>
            {/if}
            {#if now?.position}
              <div><dt>Now</dt><dd>{now.position}, {now.name}</dd></div>
            {/if}
            {#if certShort.length > 0}
              <div><dt>Certified</dt><dd>{certShort.join(', ')}</dd></div>
            {/if}
            <div>
              <dt>Open source</dt>
              <dd>{featured.length + systems.length} projects, {upstream.length} upstream</dd>
            </div>
          </dl>
          <p class="swatches" aria-hidden="true">
            {#each SWATCHES as c (c)}<span style:background={c}></span>{/each}
          </p>
        </div>
      </div>

      <p class="lede">{HERO_LEDE}</p>
      <div class="actions">
        <a class="btn btn-primary" href={CTA.work.href}>{CTA.work.label}</a>
        <DownloadButton label={CTA.resume.label} />
      </div>

      <a class="prompt-link" href={CTA.terminal.href}>
        <span class="ps1" aria-hidden="true"><b>{user}@{DOMAIN.split('.')[0]}</b>:<i>~</i>$</span>
        <span class="cmd">{CTA.terminal.command}</span><span class="cursor" aria-hidden="true"></span>
        <span class="prompt-text">{CTA.terminal.label}</span>
      </a>
    </div>
  </section>

  <!-- Work: one tile per featured project, then the listings. -->
  <section id="work" class="tiles" tabindex="-1" aria-labelledby="work-h">
    <h2 id="work-h" class="sr-only">Work</h2>
    {#each featured as { config, entry } (config.url)}
      {@const name = shortOrgName(entry.organization)}
      <article class="win featured" aria-labelledby="featured-h-{name}">
        <p class="win-title" aria-hidden="true">~/work/{name}</p>
        <div class="win-body">
          <div class="featured-head">
            <h3 id="featured-h-{name}">{name}</h3>
            <span class="dates">since {formatYear(entry.startDate)}</span>
          </div>
          <p class="thesis">{config.thesis}</p>
          <p class="muted">{entry.summary}</p>

          <!-- Progressive disclosure: the reasoning is there for whoever
               wants it without doubling the length of the first read. -->
          <details class="why">
            <summary>Why I built it</summary>
            <h4>The problem</h4>
            <p>{config.problem}</p>
            <h4>The approach</h4>
            <p>{config.approach}</p>
          </details>

          <p class="links">
            <ExternalLink class="btn btn-primary" href={config.website} context="{name} project website">
              {config.websiteLabel}
            </ExternalLink>
            {#if entry.url}
              <ExternalLink class="btn" href={entry.url} context="{name} on GitHub">
                View the GitHub repository
              </ExternalLink>
            {/if}
          </p>
        </div>
      </article>
    {/each}

    <!-- Listings: tables, because that is what this content is, and rows
         are easy to scan down (chunking). -->
    {#if systems.length > 0}
      <div class="win wide">
        <p class="win-title" aria-hidden="true">~/work/projects</p>
        <div class="win-body">
          <h3 class="list-h">More projects</h3>
          <p class="muted note">
            My day job is internal, so open source is the part you can read. I author and maintain
            all of these.
          </p>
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
        </div>
      </div>
    {/if}

    {#if upstream.length > 0}
      <div class="win wide">
        <p class="win-title" aria-hidden="true">~/work/upstream</p>
        <div class="win-body">
          <h3 class="list-h">Upstream contributions</h3>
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
        </div>
      </div>
    {/if}
  </section>

  <!-- Experience: a tree, employer as the node and each role a branch. -->
  {#if groups.length > 0}
    <section id="experience" class="win" tabindex="-1" aria-labelledby="experience-h">
      <h2 id="experience-h" class="win-title"><span aria-hidden="true">~/</span>experience</h2>
      <div class="win-body">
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
      </div>
    </section>
  {/if}

  <!-- Education ------------------------------------------------------- -->
  {#if (resume.education ?? []).length > 0 || certificates.length > 0}
    <section id="education" class="win" tabindex="-1" aria-labelledby="education-h">
      <h2 id="education-h" class="win-title"><span aria-hidden="true">~/</span>education</h2>
      <div class="win-body">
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
          <h3 class="list-h">Certifications</h3>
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
      </div>
    </section>
  {/if}

  <!-- About ------------------------------------------------------------ -->
  <section id="about" class="win" tabindex="-1" aria-labelledby="about-h">
    <h2 id="about-h" class="win-title"><span aria-hidden="true">~/</span>about</h2>
    <div class="win-body">
      {#if basics.summary}<p class="intro">{basics.summary}</p>{/if}

      <h3 class="list-h">How I work</h3>
      <ul class="principles">
        {#each PRINCIPLES as p (p.title)}
          <li>
            <h4>{p.title}</h4>
            <p>{p.body}</p>
          </li>
        {/each}
      </ul>

      {#if resume.skills && resume.skills.length > 0}
        <h3 class="list-h">Tools I reach for</h3>
        <dl class="kv kv-wide">
          {#each resume.skills as skill (skill.name)}
            <div>
              <dt>{skill.name}</dt>
              <dd>{(skill.keywords ?? []).join(', ')}</dd>
            </div>
          {/each}
        </dl>
      {/if}

      <div class="pair">
        {#if (resume.languages ?? []).length > 0}
          <div>
            <h3 class="list-h">Languages</h3>
            <dl class="kv">
              {#each resume.languages ?? [] as lang (lang.language)}
                <div><dt>{lang.language}</dt><dd>{lang.fluency ?? ''}</dd></div>
              {/each}
            </dl>
          </div>
        {/if}
        {#if (resume.interests ?? []).length > 0}
          <div>
            <h3 class="list-h">Outside work</h3>
            <dl class="kv">
              {#each resume.interests ?? [] as interest (interest.name)}
                <div><dt>{interest.name}</dt><dd>{(interest.keywords ?? []).join(', ')}</dd></div>
              {/each}
            </dl>
          </div>
        {/if}
      </div>
    </div>
  </section>

  <!-- Contact: the page ends on a clear next step (peak-end rule). -->
  <section class="win contact" aria-labelledby="contact-h">
    <h2 id="contact-h" class="win-title"><span aria-hidden="true">~/</span>{CONTACT.heading.toLowerCase()}</h2>
    <div class="win-body">
      <p>{CONTACT.body}</p>
      <div class="actions">
        {#if basics.email}
          <a class="btn btn-primary" href="mailto:{basics.email}">{CTA.contact.label}</a>
        {/if}
        <DownloadButton label={CTA.resume.label} />
      </div>
    </div>
  </section>
</div>

<style>
  /* Desktop: windows tile with a fixed gap, like i3's `gaps inner`. --------- */
  .desk {
    display: flex;
    flex-direction: column;
    gap: var(--gap);
    width: 100%;
    max-width: var(--page-max);
    margin: 0 auto;
    padding: var(--gap);
  }
  .tiles {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 440px), 1fr));
    gap: var(--gap);
  }
  .wide {
    grid-column: 1 / -1;
  }
  /* Scroll targets are focused programmatically after in-page navigation so
     assistive tech follows along. They are not tab stops or controls. */
  section:focus,
  section:focus-visible {
    outline: none;
  }
  .muted {
    color: var(--color-text-muted);
  }
  .dates,
  .year {
    font-size: 0.85rem;
    font-variant-numeric: tabular-nums;
    color: var(--color-text-muted);
    white-space: nowrap;
  }
  .list-h {
    margin: 2rem 0 0.75rem;
    font-size: 1.75rem;
    color: var(--color-accent);
  }
  .win-body > .list-h:first-child {
    margin-top: 0;
  }

  /* Hero: neofetch ------------------------------------------------------ */
  .neofetch {
    display: flex;
    flex-wrap: wrap;
    align-items: flex-start;
    gap: 1.5rem 4ch;
  }
  .art {
    display: flex;
    flex-direction: column;
    gap: 0.9rem;
    width: min(100%, 30rem);
    color: var(--color-primary-ink);
  }
  .art svg {
    display: block;
    width: 100%;
    height: auto;
    fill: currentColor;
  }
  /* DIAZ is 27 columns to EDUARDO's 58; keep the letters the same size. */
  .art svg:last-child {
    width: calc(100% * 27 / 58);
  }
  .info {
    flex: 1 1 32ch;
    min-width: 0;
  }
  .userhost {
    margin: 0;
    font-weight: 700;
    color: var(--color-primary-ink);
  }
  .userhost span {
    color: var(--color-text);
  }
  .rule {
    margin: 0;
    color: var(--color-border-strong);
    overflow: hidden;
  }

  /* neofetch's `Key: value` rows. */
  .kv {
    margin: 0;
  }
  .kv div {
    display: flex;
    flex-wrap: wrap;
    gap: 0 1ch;
  }
  .kv dt {
    color: var(--color-accent);
    font-weight: 700;
  }
  .kv dt::after {
    content: ':';
    color: var(--color-text-muted);
  }
  .kv dd {
    margin: 0;
  }
  .kv-wide div {
    padding: 0.2rem 0;
  }
  .swatches {
    display: flex;
    margin: 0.75rem 0 0;
  }
  .swatches span {
    width: 3ch;
    height: 1.1rem;
  }

  .lede {
    margin: 1.75rem 0 1.25rem;
    max-width: 62ch;
    font-size: 1.05rem;
  }
  .actions {
    display: flex;
    flex-wrap: wrap;
    gap: 0.6rem 1ch;
  }

  .prompt-link {
    display: inline-flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: 0.25rem 1ch;
    margin-top: 1.5rem;
    color: var(--color-text);
    text-decoration: none;
  }
  .ps1 b {
    font-weight: 400;
    color: var(--color-primary-ink);
  }
  .ps1 i {
    font-style: normal;
    color: var(--color-link);
  }
  .prompt-text {
    margin-left: 2ch;
    color: var(--color-link);
    text-decoration: underline;
    text-underline-offset: 0.2em;
  }
  .prompt-link:hover .prompt-text {
    color: var(--color-text);
  }

  /* Featured project tiles ---------------------------------------------- */
  .featured {
    display: flex;
    flex-direction: column;
  }
  .featured .win-body {
    display: flex;
    flex: 1;
    flex-direction: column;
  }
  .featured-head {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    gap: 2ch;
  }
  .featured h3 {
    margin: 0;
    font-size: 2.6rem;
    color: var(--color-accent);
  }
  .thesis {
    margin: 0.5rem 0 0.75rem;
    font-weight: 700;
  }
  .featured p {
    margin-top: 0;
  }
  .why {
    margin-top: 0.25rem;
  }
  .why summary {
    display: inline-flex;
    align-items: center;
    min-height: var(--tap);
    font-weight: 700;
    color: var(--color-link);
    list-style: none;
    cursor: pointer;
  }
  .why summary::-webkit-details-marker {
    display: none;
  }
  .why summary::before {
    content: '▸';
    width: 2ch;
  }
  .why[open] summary::before {
    content: '▾';
  }
  .why summary:hover {
    color: var(--color-text);
  }
  .why h4 {
    margin: 0.5rem 0 0.2rem;
    font-size: 1.4rem;
    color: var(--color-accent);
  }
  .why p {
    margin: 0 0 0.5rem;
    color: var(--color-text-muted);
  }
  .links {
    display: flex;
    flex-wrap: wrap;
    gap: 0.6rem 1ch;
    margin: auto 0 0;
    padding-top: 1rem;
  }

  /* Listings ------------------------------------------------------------ */
  .note {
    margin: -0.25rem 0 1rem;
    max-width: 72ch;
  }
  .listing {
    width: 100%;
    border-collapse: collapse;
    font-size: 0.95rem;
  }
  .listing thead th {
    padding: 0.25rem 1ch;
    border-bottom: 2px solid var(--color-border);
    color: var(--color-text-muted);
    font-weight: 400;
    text-align: left;
    text-transform: lowercase;
  }
  .listing th[scope='row'],
  .listing td {
    padding: 0.6rem 1ch;
    vertical-align: top;
    text-align: left;
  }
  .listing th[scope='row'] {
    width: 22ch;
  }
  .listing .year {
    width: 10ch;
  }
  .listing tbody tr + tr {
    border-top: 1px solid var(--color-border);
  }
  .listing tbody tr:hover {
    background: var(--color-bg-subtle);
  }

  /* Tree ---------------------------------------------------------------- */
  .tree,
  .branches,
  .courses {
    list-style: none;
    margin: 0;
    padding: 0;
  }
  .company + .company {
    margin-top: 1.75rem;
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
    font-size: 1.8rem;
  }
  .company h3::before {
    content: '● ';
    color: var(--color-border-strong);
  }
  .company.current h3::before {
    color: var(--color-primary-ink);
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
    border-left: 2px solid var(--color-border-strong);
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
    border-top: 2px solid var(--color-border-strong);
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

  /* About --------------------------------------------------------------- */
  .intro {
    margin: 0;
    max-width: 72ch;
  }
  .principles {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 30ch), 1fr));
    gap: 1.25rem 4ch;
    list-style: none;
    margin: 0;
    padding: 0;
  }
  .principles h4 {
    margin: 0 0 0.3rem;
    font-size: 1.45rem;
  }
  .principles p {
    margin: 0;
    color: var(--color-text-muted);
  }
  .pair {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 340px), 1fr));
    gap: 0 4ch;
  }

  /* Contact ------------------------------------------------------------- */
  .contact p {
    margin: 0 0 1.25rem;
    max-width: 60ch;
  }

  /* Phones -------------------------------------------------------------- */
  @media (max-width: 640px) {
    .art {
      width: 100%;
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
    }
    .listing th[scope='row'],
    .listing td {
      padding: 0 0.5ch;
      width: auto;
    }
    .listing td:last-child {
      grid-column: 1 / -1;
      margin-top: 0.3rem;
    }
  }
</style>
