// Machine-readable list for agents and CLIs.
import { load } from '../../../lib/data';

export async function GET() {
  const { skills, cats } = await load();
  return new Response(JSON.stringify({
    name: 'fde-skills',
    url: 'https://fde-skills.com',
    categories: cats.map((c) => ({ id: c.id, name: c.data.name })),
    skills: skills.map((s) => ({
      id: s.id, name: s.name, repo: s.repo, category: s.category, summary: s.summary,
      install: s.install, source: s.source, license: s.license, verified: null,
    })),
  }, null, 2), { headers: { 'Content-Type': 'application/json' } });
}
