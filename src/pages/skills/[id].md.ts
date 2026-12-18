import { load } from '../../lib/data';
import { skillMd } from '../../lib/md';

export async function getStaticPaths() {
  const { skills } = await load();
  return skills.map((s) => ({ params: { id: s.id } }));
}

export async function GET({ params }: { params: { id: string } }) {
  const { skills } = await load();
  const s = skills.find((x) => x.id === params.id)!;
  return new Response(skillMd(s), { headers: { 'Content-Type': 'text/markdown; charset=utf-8' } });
}
