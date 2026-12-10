// Portfolio presentation model.
//
// Boundary: resume.json (JSON Resume) owns every factual claim — biography,
// employment, education, skills, project descriptions, dates. This file owns
// presentation and editorial emphasis only: navigation, ordering, CTA copy,
// headings, terminal suggestions and SEO strings.
//
// Résumé entries are referenced by their canonical `url` (a stable key that
// already exists in the document) and never copied. resume-schema.test.ts runs
// the real CLI over the canonical document and fails if any URL or resource
// name referenced below stops resolving — that is the intended guard rail.

export type View = 'home' | 'terminal';

/** Home-page section ids that double as routes (`#/work` → home + scroll). */
export const HOME_SECTIONS = ['work', 'experience', 'education', 'about'] as const;

export type Location = { view: View; section: string | null };

/** Parses `window.location.hash` into a view + optional home section. */
export function parseHash(hash: string): Location {
  const path = hash.replace(/^#\/?/, '').replace(/\/+$/, '').toLowerCase();
  if (path === 'terminal') return { view: 'terminal', section: null };
  if ((HOME_SECTIONS as readonly string[]).includes(path)) {
    return { view: 'home', section: path };
  }
  return { view: 'home', section: null };
}

export const NAV: { href: string; label: string }[] = [
  { href: '#/work', label: 'Work' },
  { href: '#/experience', label: 'Experience' },
  { href: '#/education', label: 'Education' },
  { href: '#/about', label: 'About' },
  { href: '#/terminal', label: 'Terminal' },
];

// One primary action per screen (Hick's law): the hero leads to the work,
// the résumé is the secondary path, the terminal an optional detour.
export const CTA = {
  work: { href: '#/work', label: 'See my work' },
  terminal: { href: '#/terminal', label: 'Open the terminal', command: 'kubectl get all' },
  resume: { label: 'Download résumé (PDF)' },
  contact: { label: 'Email me' },
} as const;

/**
 * Hero lede: one sentence a visitor can take in at a glance. The long
 * `basics.summary` stays the canonical biography and is shown under About.
 */
export const HERO_LEDE =
  'I build platform tooling in the open: contracts that say what a change breaks before it ships, telemetry an agent can read directly, and test results you only pay for once.';

/**
 * Decorative block lettering of the name for the hero (ANSI Shadow style).
 * aria-hidden in the markup: the real <h1> text comes from `basics.name`.
 */
export const HERO_ART: string[] = [
  `███████╗██████╗ ██╗   ██╗ █████╗ ██████╗ ██████╗  ██████╗
██╔════╝██╔══██╗██║   ██║██╔══██╗██╔══██╗██╔══██╗██╔═══██╗
█████╗  ██║  ██║██║   ██║███████║██████╔╝██║  ██║██║   ██║
██╔══╝  ██║  ██║██║   ██║██╔══██║██╔══██╗██║  ██║██║   ██║
███████╗██████╔╝╚██████╔╝██║  ██║██║  ██║██████╔╝╚██████╔╝
╚══════╝╚═════╝  ╚═════╝ ╚═╝  ╚═╝╚═╝  ╚═╝╚═════╝  ╚═════╝`,
  `██████╗ ██╗ █████╗ ███████╗
██╔══██╗██║██╔══██╗╚══███╔╝
██║  ██║██║███████║  ███╔╝
██║  ██║██║██╔══██║ ███╔╝
██████╔╝██║██║  ██║███████╗
╚═════╝ ╚═╝╚═╝  ╚═╝╚══════╝`,
];

/** Closing section copy (peak-end rule: the page ends on a clear next step). */
export const CONTACT = {
  heading: 'Contact',
  body: 'Working on something similar? I am happy to talk about platform engineering, contract-driven delivery or any of these projects.',
} as const;

export type FeaturedConfig = {
  url: string;
  // Presentation, not résumé data: JSON Resume has one `url` per entry and
  // that one is the repository. The project site belongs here instead of as a
  // proprietary field in the canonical document.
  website: string;
  websiteLabel: string;
  thesis: string;
  problem: string;
  approach: string;
};

/**
 * The projects the home page is built around, in display order. Each is
 * referenced by the canonical URL of its JSON Resume entry; the copy below is
 * editorial framing, not a restatement of the entry's own description.
 */
export const FEATURED: FeaturedConfig[] = [
  {
    url: 'https://github.com/TrianaLab/mira',
    website: 'https://miradb.dev',
    websiteLabel: 'Visit the Mira website',
    thesis:
      'Short-term memory for autonomous systems: when an agent is handed a live incident, it reads the telemetry itself and reasons over it directly.',
    problem:
      'Every telemetry backend I have run converts OTLP into something else on the way in: rows in a column store, Parquet files, a time series index. Each conversion is a place fidelity can go missing, and most of them want a cluster and a database alongside before you get to ask the first question.',
    approach:
      'Keep the OpenTelemetry model as the on-disk layout, so there is nothing to convert. Blocks are Arrow IPC, aligned so a query reads the buffers straight out of the page cache, and the block directory is the only state there is, which is what removes the coordination layer. One binary then serves a query API, an MCP endpoint, a browser UI and a terminal UI off that same read path.',
  },
  {
    url: 'https://github.com/TrianaLab/pacto',
    website: 'https://pacto.run',
    websiteLabel: 'Visit the Pacto website',
    thesis:
      'Operational contracts a machine can check, so a release names the services it breaks before production finds out.',
    problem:
      'What a service needs to run, and what it promises back, is rarely written down anywhere a machine can read it. It lives in Helm values and in whoever was on call last quarter, and it goes stale as soon as the code or the cluster moves. Ask what a change will break and someone has to go and find out.',
    approach:
      'Write the contract once and push it to the same OCI registry as the image. Every contract declares which versions of its dependencies it accepts, so the contracts together form a graph: pacto impact walks it to name the consumers a release breaks, and the operator and an eBPF agent compare what is running with what each contract declares. Delivery, which ships only what the graph clears, is opt-in and still alpha.',
  },
];

/**
 * Projects surfaced as "Selected systems", in display order. Every entry is a
 * canonical `volunteer[].url` from the résumé document. The FEATURED urls are
 * shown separately above this list and are deliberately excluded here.
 */
export const SELECTED_SYSTEM_URLS = [
  'https://github.com/TrianaLab/aval',
  'https://edudiaz.dev',
  'https://github.com/TrianaLab/remake',
] as const;

/**
 * Editorial "how I work" statements. These are opinions about practice, not
 * résumé facts, so they belong here rather than in the canonical document.
 */
export const PRINCIPLES: { title: string; body: string }[] = [
  {
    title: 'Rules a machine can check',
    body: 'Conventions that only live in a README go stale and nobody notices for a while. That is most of what Pacto is about: the check fails instead of a reviewer catching it.',
  },
  {
    title: 'Nothing important kept in someone’s head',
    body: 'If I had to remember a specific trick to get a deploy through, it goes into the CLI or the operator afterwards.',
  },
  {
    title: 'Boring underneath',
    body: 'The unusual part should be the thing engineers type into. Below that I would rather run stock components other people have already debugged.',
  },
];

/** Suggested commands shown in the terminal welcome and on its entry screen. */
export const TERMINAL_SUGGESTIONS: { command: string; hint: string }[] = [
  { command: 'kubectl get all', hint: 'every résumé resource at once' },
  { command: 'kubectl get work', hint: 'employment history as a table' },
  { command: 'kubectl describe volunteer volunteer-trianalab-pacto', hint: 'drill into one project' },
  { command: 'kubectl get resume main-resume -o yaml', hint: 'the raw JSON Resume document' },
];

export const SEO = {
  /** Runtime <title>: {name} and {role} are filled from the canonical résumé. */
  titleTemplate: '{name} · {role}',
} as const;
