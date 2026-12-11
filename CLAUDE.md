# fde-skills: notes for agents

- This repo is public. The test runner and its test cases live in a separate private repo;
  only their results land here, in `data/runs/`.
- Public copy (pages, markdown, README, issues) says what we check and what we found,
  never how the tests are run.
- The site never claims testing that hasn't happened.
- `llms.txt`, `/index.md` and `/skills/<id>.md` are generated from the same data as the
  HTML (`src/lib/md.ts`), so every deploy refreshes them. When a release changes what the
  pages say, change `md.ts` in the same pass.
- Commits use `thecloudranger <30345929+thecloudranger@users.noreply.github.com>` as both
  author and committer. Nothing else identifying goes in commits or files.
- Ask before merging or pushing to `main` (it deploys fde-skills.com). Never commit `.env`.
