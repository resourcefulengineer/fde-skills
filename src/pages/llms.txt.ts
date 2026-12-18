import { load } from '../lib/data';
import { llmsTxt } from '../lib/md';

export async function GET() {
  return new Response(llmsTxt(await load()), { headers: { 'Content-Type': 'text/plain; charset=utf-8' } });
}
