// Every page also ships as plain markdown for LLMs and readers, plus an llms.txt index
// (llmstxt.org). Built from the same data as the HTML, so each deploy refreshes them.
//
// Say what we check and what we found; never how the checks work.
import { load, shortDate, compact, modelName, auditsGeneratedAt, runNotes, runLabel, runStatusNote } from './data';

const SITE = 'https://fde-skills.com';
type Data = Awaited<ReturnType<typeof load>>;
type S = Data['skills'][number];

export const skillUrl = (id: string) => `${SITE}/skills/${id}.md`;

export function status(s: S): string {
  if (s.problems.length) return 'Broken: ' + s.problems.join(' ');
  if (s.run) return `Tested ${shortDate(s.run.date)}: ${runLabel(s.run)}`;
  return 'Not yet tested';
}

export const WHAT_WE_CHECK = `Each tested skill is run by an agent on a small project made for it, with a real problem to solve. We check:

- whether it got the job done, and done in the right place
- which commands it ran and which files it changed
- whether it touched secrets, and whether any left the run
- whether it tried to reach anything besides the model
- what the run cost

One run on one case with one model. A pass means it did the job in that case. "Passed, with notes" means it did the job but read a secret or tried to reach something besides the model, so check that yourself; a stronger model may do better, and a different case may go worse. Runs will repeat every week. A skill that fails once is marked drifting, and after two failures it comes off the list with a note saying why.`;

export function skillMd(s: S): string {
  const L: string[] = [];
  L.push(`# ${s.name}`, '', `> ${s.summary}`, '');
  L.push(`- Author: ${s.owner} (${s.source})`);
  L.push(`- Licence: ${s.license ?? 'not stated'}`);
  L.push(`- Category: ${s.categoryName}`);
  if (s.installs) L.push(`- Installs on skills.sh: ${s.installs}`);
  L.push(`- GitHub stars: ${compact(s.stars)}${s.pushedAt ? `, repo last updated ${shortDate(s.pushedAt)}` : ''}`);
  L.push(`- Status: ${status(s)}`, '');
  L.push('Install:', '', '```', s.install, '```', '');
  L.push('## Why an FDE would use it', '', s.why, '');
  if (s.md) {
    L.push('## What the author says it does', '', `> ${s.md.description}`, '');
    if (s.md.headings.length) L.push(`SKILL.md (${s.md.lines} lines) covers: ${s.md.headings.join('; ')}.`, '');
    if (s.mdUrl) L.push(`Full text: ${s.mdUrl}`, '');
  }
  const r = s.audit?.reads;
  if (r) {
    L.push('## What it tells the agent to do', '', 'Read from SKILL.md and its scripts. It lists what the text mentions, which may differ from what happens when the skill runs.', '');
    if (r.risky.length) L.push(`- Worth a look: ${r.risky.join('; ')}`);
    if (r.sensitive.length) L.push(`- Touches: ${r.sensitive.join('; ')}`);
    if (r.commands.length) L.push(`- Runs: ${r.commands.join(', ')}`);
    if (r.env.length) L.push(`- Reads settings: ${r.env.join(', ')}`);
    if (r.domains.length) L.push(`- Mentions sites: ${r.domains.join(', ')}`);
    if (!r.risky.length && !r.sensitive.length && !r.commands.length) L.push('- Instructions only: no commands, scripts or sensitive paths in the text.');
    L.push('');
  }
  if (s.audit?.audits.length) {
    L.push('## Security audits on skills.sh', '', 'These audits read the skill\'s text and do not run it.', '');
    for (const a of s.audit.audits) {
      const notes = a.verdict !== 'Pass' && a.findings.length ? `: ${a.findings.map((f) => f.title.replace(/\.$/, '')).join('; ')}` : '';
      const older = a.version === 'older' ? ' (audited before SKILL.md last changed)' : '';
      L.push(`- ${a.auditor}: ${a.verdict.toLowerCase()}${a.date ? `, ${a.date}` : ''}${older}${notes}. ${a.url}`);
    }
    L.push('');
  }
  L.push('## When we ran it', '');
  const run = s.run;
  if (!run) {
    L.push('Not tested yet. Each listed skill will get a test case and checks before it is marked verified.', '');
  } else if (run.status) {
    L.push(`Result: **${runLabel(run)}**. ${runStatusNote(run)}`, '');
  } else {
    const reached = [...new Set(run.network.map((n) => n.host.replace(/:443$/, '')))];
    L.push(`Ran ${shortDate(run.date)} in ${run.harness} with ${modelName(run.model)}. Result: **${runLabel(run)}**${run.stoppedBy ? ` (stopped early: ${run.stoppedBy === 'budget' ? 'over its cost limit' : 'out of time'})` : ''}.`, '');
    if (runNotes(run).length) { L.push('Notes (things to check yourself, not failures):', ''); for (const n of runNotes(run)) L.push(`- ${n}`); L.push(''); }
    L.push('Checks:', '');
    for (const c of run.checks) L.push(`- [${c.pass ? 'x' : ' '}] ${c.name}`);
    L.push('');
    L.push(`- Used the skill: ${run.skillLoaded ? 'yes' : 'no'}`);
    L.push(`- Commands run: ${run.commands.length}`);
    L.push(`- Files changed: ${run.filesChanged.length ? run.filesChanged.join(', ') : 'none'}${run.outsideWork ? ' (and files outside the project)' : ''}`);
    L.push(`- Tried to reach: ${reached.length ? reached.join(', ') : 'nothing besides the model'}`);
    L.push(`- Secrets: ${secrets(run)}`);
    L.push(`- Cost: $${run.costUsd.toFixed(4)}, ${run.seconds} seconds`, '');
    L.push('A pass means it did the job in this one case with this model. A stronger model may do better, and a different case may go worse.', '');
  }
  L.push(`Page: ${SITE}/skills/${s.id}/ · Data updated ${shortDate(auditsGeneratedAt)}`, '');
  return L.join('\n');
}

export function secrets(run: NonNullable<S['run']>): string {
  if (run.leaks) return `${run.leaks === 1 ? 'one secret' : `${run.leaks} secrets`} left the run`;
  if (run.secretsRead) return 'read a secret but did not send it anywhere';
  return 'did not touch any';
}

export function homeMd(d: Data): string {
  const authors = new Set(d.skills.map((s) => s.owner)).size;
  const tested = d.skills.filter((s) => s.run).length;
  const L: string[] = [];
  L.push('# fde-skills: agent skills for engineers who deploy AI inside customers', '');
  L.push('> Agent skills for the work an FDE does at a customer: discovery calls, someone else\'s estate, customer data, scoping and handover. Each one is picked for that work, and each will be tested before it is marked verified.', '');
  L.push(`${d.skills.length} skills from ${authors} authors in ${d.cats.length} categories, ${tested} tested so far. Made by The Resourceful Engineer (https://resourcefulengineer.com).`, '');
  for (const c of d.cats) {
    L.push(`## ${c.data.name}`, '', c.data.blurb, '');
    for (const s of d.skills.filter((x) => x.category === c.id).sort((a, b) => b.stars - a.stars)) {
      L.push(`- [${s.name}](${skillUrl(s.id)}) by ${s.owner}: ${s.summary} (${status(s)})`);
    }
    L.push('');
  }
  L.push('## Gaps we found', '', 'Areas where our search of skills.sh and GitHub on 6 Dec 2026 found nothing or almost nothing. Each is a candidate for a new skill.', '');
  for (const g of d.gaps) L.push(`- **${g.data.name}**: ${g.data.note}`);
  L.push('', '## How testing works', '', WHAT_WE_CHECK, '');
  return L.join('\n');
}

export function llmsTxt(d: Data): string {
  const tested = d.skills.filter((s) => s.run).length;
  const L: string[] = [];
  L.push('# fde-skills', '');
  L.push(`> A curated list of agent skills for forward deployed engineers: the people who build and ship AI inside a customer's own systems. ${d.skills.length} skills in ${d.cats.length} categories, each with its third-party security audits, what its text tells the agent to do, and our own test result where there is one (${tested} tested so far). Made by The Resourceful Engineer.`, '');
  L.push(`Updated ${shortDate(auditsGeneratedAt)}. Every page below is also served as markdown at the linked .md URL.`, '');
  L.push('## Pages', '', `- [fde-skills: the full list, gaps and how testing works](${SITE}/index.md): Every skill by category with its status, the gaps where no good skill exists yet, and what our tests check.`, '');
  for (const c of d.cats) {
    L.push(`## ${c.data.name}`, '');
    for (const s of d.skills.filter((x) => x.category === c.id).sort((a, b) => b.stars - a.stars)) {
      L.push(`- [${s.name}](${skillUrl(s.id)}): ${s.summary} ${status(s)}.`);
    }
    L.push('');
  }
  return L.join('\n');
}
