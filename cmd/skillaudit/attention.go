package main

import (
	"fmt"
	"os"
	"sort"
	"strings"
)

// attention lists skills that need a human decision (removed SKILL.md, archived repo,
// gone from skills.sh) and writes them to bin/attention.md for the workflow to post.
func attention(e *env) error {
	var md struct {
		Missing map[string]string `json:"missing"`
	}
	var gh struct {
		Repositories map[string]RepoMeta `json:"repositories"`
	}
	var au struct {
		Skills map[string]Entry `json:"skills"`
	}
	if err := readJSON("data/skillmd.json", &md); err != nil {
		return err
	}
	if err := readJSON("data/github.json", &gh); err != nil {
		return err
	}
	if err := readJSON("data/audits.json", &au); err != nil {
		return err
	}
	var lines []string
	for _, s := range e.skills {
		var why []string
		if r, ok := md.Missing[s.ID]; ok {
			why = append(why, r)
		}
		if r, ok := gh.Repositories[s.Repo]; ok && r.Archived {
			why = append(why, "The repo is archived.")
		}
		if en, ok := au.Skills[s.ID]; ok && !en.Listed {
			why = append(why, "No longer listed on skills.sh.")
		}
		if len(why) > 0 {
			lines = append(lines, fmt.Sprintf("- **%s** (`%s`): %s", s.ID, s.Repo, strings.Join(why, " ")))
		}
	}
	sort.Strings(lines)
	_ = os.MkdirAll("bin", 0o755)
	if len(lines) == 0 {
		_ = os.Remove("bin/attention.md")
		fmt.Println("attention: none")
		return nil
	}
	body := "These listed skills need a decision: fix the entry in `data/skills.yaml`, or remove it.\n\n" + strings.Join(lines, "\n") + "\n"
	fmt.Print("attention:\n" + strings.Join(lines, "\n") + "\n")
	return os.WriteFile("bin/attention.md", []byte(body), 0o644)
}
