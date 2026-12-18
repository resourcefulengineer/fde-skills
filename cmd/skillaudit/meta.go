package main

import (
	"fmt"
	"os"
	"sort"
)

type RepoMeta struct {
	Stars    int     `json:"stars"`
	License  *string `json:"license"`
	PushedAt string  `json:"pushedAt"`
	Archived bool    `json:"archived"`
	Owner    string  `json:"owner"`
	Avatar   string  `json:"avatar"`
}

func meta(e *env) error {
	seen := map[string]bool{}
	var repos []string
	for _, s := range e.skills {
		if !seen[s.Repo] {
			seen[s.Repo] = true
			repos = append(repos, s.Repo)
		}
	}
	sort.Strings(repos)
	out := struct {
		GeneratedAt  string              `json:"generatedAt"`
		Repositories map[string]RepoMeta `json:"repositories"`
	}{now(), map[string]RepoMeta{}}
	for _, repo := range repos {
		var r struct {
			Stars    int    `json:"stargazers_count"`
			PushedAt string `json:"pushed_at"`
			Archived bool   `json:"archived"`
			License  *struct {
				SPDX string `json:"spdx_id"`
			} `json:"license"`
			Owner struct {
				Login  string `json:"login"`
				Avatar string `json:"avatar_url"`
			} `json:"owner"`
		}
		if err := e.getJSON("https://api.github.com/repos/"+repo, &r); err != nil {
			fmt.Fprintln(os.Stderr, repo+":", err)
			continue
		}
		m := RepoMeta{Stars: r.Stars, PushedAt: r.PushedAt, Archived: r.Archived, Owner: r.Owner.Login, Avatar: r.Owner.Avatar}
		if r.License != nil {
			l := r.License.SPDX
			m.License = &l
		}
		out.Repositories[repo] = m
	}
	fmt.Printf("meta: %d of %d repos\n", len(out.Repositories), len(repos))
	if err := enough("meta", len(out.Repositories), len(repos)); err != nil {
		return err
	}
	return writeJSON("data/github.json", out)
}
