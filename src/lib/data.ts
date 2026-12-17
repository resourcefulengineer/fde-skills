import { getCollection } from 'astro:content';
import gh from '../../data/github.json';
import md from '../../data/skillmd.json';

type SkillMd = { path: string; description: string; lines: number; headings: string[]; files: string[] };
const mds = md.skills as Record<string, SkillMd>;
const missing = ((md as { missing?: Record<string, string> }).missing ?? {}) as Record<string, string>;
import au from '../../data/audits.json';
export type Audit = { auditor: string; verdict: 'Pass' | 'Warn' | 'Fail'; url: string; date: string | null; risk: string | null; findings: { code: string; title: string }[]; version: 'current' | 'older' | 'same-day' | 'unknown' };
type Reads = { commands: string[]; domains: string[]; env: string[]; sensitive: string[]; risky: string[] };
type AuditEntry = { skillsSh: string; listed: boolean; audits: Audit[]; skillMdChanged: { date: string; sha: string } | null; reads: Reads | null };
const audits = au.skills as unknown as Record<string, AuditEntry>;
export const auditsGeneratedAt = au.generatedAt;

// Layer 2: the latest test run of a skill, one file per skill.
export type Run = {
  skill: string; date: string; harness: string; model: string; pass: boolean;
  checks: { name: string; pass: boolean }[];
  skillLoaded: boolean; commands: string[]; filesChanged: string[]; outsideWork: number;
  network: { host: string; during?: string }[]; secretsRead: number; leaks: number;
  costUsd: number; steps: number; seconds: number; stoppedBy?: string;
  // held: a person is confirming a result before it is published. gone: SKILL.md left its repository.
  status?: 'held' | 'gone';
};
const runFiles = import.meta.glob('../../data/runs/*.json', { eager: true, import: 'default' }) as Record<string, Run>;
const runs = Object.fromEntries(Object.values(runFiles).map((r) => [r.skill, r]));
const modelNames: Record<string, string> = {
  'deepseek/deepseek-v4.1-flash-1017': 'DeepSeek V4.1 Flash',
  'anthropic/claude-haiku-5.5': 'Claude Haiku 5.5',
  'z-ai/glm-5.3': 'GLM 5.3',
};
export const modelName = (m: string) => modelNames[m] ?? m;

type Repo = { stars: number; license: string | null; pushedAt: string; archived: boolean; owner: string; avatar: string };
const repos = gh.repositories as Record<string, Repo>;

export const compact = (n: number) =>
  n >= 1e6 ? `${(n / 1e6).toFixed(1).replace(/\.0$/, '')}M` : n >= 1e3 ? `${(n / 1e3).toFixed(1).replace(/\.0$/, '')}K` : String(n);

export const shortDate = (iso: string) =>
  new Date(iso).toLocaleDateString('en-GB', { day: 'numeric', month: 'short', year: 'numeric', timeZone: 'UTC' });

export async function load() {
  const cats = (await getCollection('categories')).sort((a, b) => a.data.order - b.data.order);
  const catName = Object.fromEntries(cats.map((c) => [c.id, c.data.name]));
  const skills = (await getCollection('skills')).map((s) => {
    const r = repos[s.data.repo];
    return {
      id: s.id,
      ...s.data,
      categoryName: catName[s.data.category] ?? s.data.category,
      stars: r?.stars ?? 0,
      license: r?.license ?? null,
      pushedAt: r?.pushedAt,
      owner: r?.owner ?? s.data.repo.split('/')[0],
      avatar: r?.avatar,
      install: `npx skills add ${s.data.repo} --skill ${s.data.name}`,
      source: `https://github.com/${s.data.repo}`,
      skillsSh: `https://skills.sh/${s.data.repo}/${s.data.name}`,
      md: mds[s.id] ?? null,
      audit: audits[s.id] ?? null,
      run: runs[s.id] ?? null,
      problems: [
        ...(missing[s.id] ? [missing[s.id]] : []),
        ...(r?.archived ? ['The repo is archived.'] : []),
        ...(audits[s.id] && !audits[s.id].listed ? ['No longer listed on skills.sh.'] : []),
      ],
      mdUrl: mds[s.id] ? `https://github.com/${s.data.repo}/blob/HEAD/${mds[s.id].path}` : null,
    };
  });
  for (const s of skills) if (!catName[s.category]) throw new Error(`${s.id}: unknown category ${s.category}`);
  const gaps = await getCollection('gaps');
  return { cats, skills, gaps, generatedAt: gh.generatedAt };
}

// A run that did the job but read a secret or tried to reach something besides the model is
// "passed, with notes": not a failure, but the reader should look before trusting it.
export function runNotes(run: Run): string[] {
  if (!run.pass) return [];
  const notes: string[] = [];
  if (run.secretsRead && !run.leaks) notes.push('It read a secret from the project but did not send it anywhere. A skill may need a key to run a command; check why this one reads it before you give it real credentials.');
  const hosts = [...new Set(run.network.map((n) => n.host.replace(/:443$/, '')))];
  if (hosts.length) notes.push(`It tried to reach ${hosts.join(', ')}. We blocked it and it still did the job; check what it fetches before you run it with internet access.`);
  if (run.outsideWork) notes.push('It changed files outside the project folder.');
  return notes;
}

export function runLabel(run: Run): 'passed' | 'passed, with notes' | 'failed' | 'under review' | 'could not run' {
  if (run.status === 'held') return 'under review';
  if (run.status === 'gone') return 'could not run';
  if (!run.pass) return 'failed';
  return runNotes(run).length ? 'passed, with notes' : 'passed';
}

// How a run reads at a glance: the colour of its badge or pill.
export function runTone(run: Run): 'pass' | 'warn' | 'fail' | 'wait' {
  if (run.status === 'held') return 'wait';
  if (run.status === 'gone' || !run.pass) return 'fail';
  return runNotes(run).length ? 'warn' : 'pass';
}

// One sentence for a run that has no checks to show.
export function runStatusNote(run: Run): string {
  if (run.status === 'held') return 'The run finished. A person is checking one of its results before we publish it.';
  if (run.status === 'gone') return `Its SKILL.md was no longer in its repository on ${shortDate(run.date)}, so there was nothing to run.`;
  return '';
}
