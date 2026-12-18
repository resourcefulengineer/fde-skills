import { defineCollection } from 'astro:content';
import { file } from 'astro/loaders';
import { z } from 'astro/zod';

const categories = defineCollection({
  loader: file('data/categories.yaml'),
  schema: z.object({ name: z.string(), blurb: z.string(), order: z.number() }),
});

const skills = defineCollection({
  loader: file('data/skills.yaml'),
  schema: z.object({
    name: z.string(),
    repo: z.string().regex(/^[\w.-]+\/[\w.-]+$/, 'owner/repo'),
    path: z.string().optional(),          // folder of the skill inside the repo
    category: z.string(),
    summary: z.string().max(160),         // what it does, our words
    why: z.string(),                      // why an FDE would want it
    installs: z.string().optional(),      // as shown on skills.sh, copied with the date seen
    ours: z.boolean().default(false),
    platform: z.enum(['aws','gcp','azure','kubernetes','postgres','data','onprem','terraform','observability','any']).optional(), // estate only     // a Resourceful Engineer skill
  }),
});

const gaps = defineCollection({
  loader: file('data/gaps.yaml'),
  schema: z.object({ name: z.string(), note: z.string() }),
});

export const collections = { categories, skills, gaps };
