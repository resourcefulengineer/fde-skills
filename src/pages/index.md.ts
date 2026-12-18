import { load } from '../lib/data';
import { homeMd } from '../lib/md';

export async function GET() {
  return new Response(homeMd(await load()), { headers: { 'Content-Type': 'text/markdown; charset=utf-8' } });
}
