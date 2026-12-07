package main

import (
	"fmt"
	"os"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

type SkillMd struct {
	Path        string   `json:"path"`
	Description string   `json:"description"`
	Lines       int      `json:"lines"`
	Headings    []string `json:"headings"`
	Files       []string `json:"files"`
}

var (
	frontmatter = regexp.MustCompile(`(?s)^---\n(.*?)\n---`)
	heading     = regexp.MustCompile(`(?m)^#{2,3} (.+)$`)
)

// tree lists every file path in a repo at HEAD.
func (e *env) tree(repo string, cache map[string][]string) []string {
	if t, ok := cache[repo]; ok {
		return t
	}
	var r struct {
		Tree []struct {
			Path string `json:"path"`
			Type string `json:"type"`
		} `json:"tree"`
	}
	var paths []string
	if err := e.getJSON("https://api.github.com/repos/"+repo+"/git/trees/HEAD?recursive=1", &r); err == nil {
		for _, n := range r.Tree {
			if n.Type == "blob" {
				paths = append(paths, n.Path)
			}
		}
	}
	cache[repo] = paths
	return paths
}

func findSkillMd(s Skill, paths []string) string {
	if s.Path != "" {
		return s.Path + "/SKILL.md"
	}
	for _, p := range paths {
		if p == s.Name+"/SKILL.md" || strings.HasSuffix(p, "/"+s.Name+"/SKILL.md") {
			return p
		}
	}
	return ""
}

func raw(repo, path string) string {
	return "https://raw.githubusercontent.com/" + repo + "/HEAD/" + path
}

func files(e *env) error {
	trees := map[string][]string{}
	out := struct {
		GeneratedAt string             `json:"generatedAt"`
		Skills      map[string]SkillMd `json:"skills"`
		Missing     map[string]string  `json:"missing"` // skill id -> why its SKILL.md could not be read
	}{now(), map[string]SkillMd{}, map[string]string{}}
	for _, s := range e.skills {
		paths := e.tree(s.Repo, trees)
		md := findSkillMd(s, paths)
		if md == "" {
			fmt.Fprintln(os.Stderr, s.ID+": SKILL.md not found")
			out.Missing[s.ID] = "No SKILL.md for this skill in the repo any more."
			continue
		}
		b, code, err := e.get(raw(s.Repo, md))
		if err != nil || code != 200 {
			fmt.Fprintf(os.Stderr, "%s: fetching %s: %v %d\n", s.ID, md, err, code)
			out.Missing[s.ID] = fmt.Sprintf("Could not read %s (HTTP %d).", md, code)
			continue
		}
		text := string(b)
		var desc string
		body := text
		if m := frontmatter.FindStringSubmatch(text); m != nil {
			var fm struct {
				Description string `yaml:"description"`
			}
			_ = yaml.Unmarshal([]byte(m[1]), &fm)
			desc = strings.TrimSpace(fm.Description)
			body = text[len(m[0]):]
		}
		var heads []string
		for _, m := range heading.FindAllStringSubmatch(body, -1) {
			if len(heads) == 12 {
				break
			}
			heads = append(heads, strings.TrimSpace(strings.NewReplacer("`", "", "*", "").Replace(m[1])))
		}
		dir := strings.TrimSuffix(strings.TrimSuffix(md, "SKILL.md"), "/")
		var extra []string
		if dir != "" {
			for _, p := range paths {
				if strings.HasPrefix(p, dir+"/") && p != md && len(extra) < 40 {
					extra = append(extra, strings.TrimPrefix(p, dir+"/"))
				}
			}
		}
		out.Skills[s.ID] = SkillMd{Path: md, Description: desc, Lines: strings.Count(text, "\n") + 1, Headings: nonNil(heads), Files: nonNil(extra)}
	}
	fmt.Printf("files: %d of %d skills\n", len(out.Skills), len(e.skills))
	if err := enough("files", len(out.Skills), len(e.skills)); err != nil {
		return err
	}
	return writeJSON("data/skillmd.json", out)
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
