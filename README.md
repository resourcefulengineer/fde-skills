# fde-skills

A curated list of agent skills for forward deployed engineers: the people who build and ship AI inside a customer's own systems. It's made by [The Resourceful Engineer](https://resourcefulengineer.com) and lives at [fde-skills.com](https://fde-skills.com).

Each skill is listed under the part of an FDE's week it helps with: discovery calls, the data line and security, someone else's estate, building with models, scope and pricing, handover, and presenting. Its page shows:

- who wrote it, the licence, and how many people installed and starred it
- the security audits skills.sh ran on it, and whether they cover the current version
- what its text tells an agent to do (commands, files, settings, sites)
- our own test result, for skills we've tested: the checks, what the agent ran and changed, whether it touched secrets, what it tried to reach, and the cost

Skills we haven't tested say "Not yet tested". We add tests a few at a time and re-run them weekly.

## Suggest a skill, or report one

Open an issue with a link to the skill and the FDE task it helps with. A broken install, a dead repo or a skill that does something it shouldn't is worth an issue too.

## How the data is made

`data/skills.yaml`, `data/categories.yaml` and `data/gaps.yaml` are written by hand. The rest of `data/` comes from `skillaudit`, a Go command in `cmd/skillaudit`, which runs every day in GitHub Actions:

```
npm run refresh          # builds bin/skillaudit and runs every step
bin/skillaudit meta      # data/github.json: stars, licence, last push
bin/skillaudit files     # data/skillmd.json: each skill's SKILL.md description, headings, files
bin/skillaudit read      # data/audits.json: skills.sh audits, and what the text tells the agent to do
```

`read` only reads a skill and never runs it. Test results in `data/runs/` come from our separate test runner, which isn't in this repo.

## The site

Astro, built into `site/`. `npm run dev` to work on it, `npm run build` to build. Every page also has a markdown version (`/index.md`, `/skills/<id>.md`), and `/llms.txt` lists them all. Pushing `main` deploys to Cloudflare Pages.

## Licences

Each listed skill keeps its author's licence, shown on its page.
