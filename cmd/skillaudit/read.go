package main

import (
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// Layer 1: read, don't run.

type Finding struct {
	Code  string `json:"code"`
	Title string `json:"title"`
}

type Audit struct {
	Auditor  string    `json:"auditor"`
	Verdict  string    `json:"verdict"`
	URL      string    `json:"url"`
	Date     *string   `json:"date"`
	Risk     *string   `json:"risk"`
	Findings []Finding `json:"findings"`
	// current: audited on or after SKILL.md last changed; older: SKILL.md changed since;
	// same-day: can't tell (audits carry a date, not a time); unknown: no date to compare.
	Version string `json:"version"`
}

type Changed struct {
	Date string `json:"date"`
	SHA  string `json:"sha"`
}

type Entry struct {
	SkillsSh       string    `json:"skillsSh"`
	Listed         bool      `json:"listed"`
	Audits         []Audit   `json:"audits"`
	SkillMdChanged *Changed  `json:"skillMdChanged"`
	Reads          *Manifest `json:"reads"`
	FilesRead      int       `json:"filesRead"`
}

var auditors = [][2]string{{"agent-trust-hub", "Gen Agent Trust Hub"}, {"socket", "Socket"}, {"snyk", "Snyk"}}

var (
	scriptStyle = regexp.MustCompile(`(?s)<script.*?</script>|<style.*?</style>`)
	tag         = regexp.MustCompile(`<[^>]+>`)
	snykCode    = regexp.MustCompile(`^([WE]\d{3}): (.+)$`)
	hubCode     = regexp.MustCompile(`^[A-Z_]{4,}$`)
	verdictRe   = regexp.MustCompile(`^(Pass|Warn|Fail)$`)
)

// lines turns a page into its visible text, one trimmed line per element.
func lines(page []byte) []string {
	t := scriptStyle.ReplaceAllString(string(page), "")
	t = html.UnescapeString(tag.ReplaceAllString(t, "\n"))
	var out []string
	for _, l := range strings.Split(t, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	return out
}

func index(ls []string, s string, from int) int {
	for i := from; i < len(ls); i++ {
		if ls[i] == s {
			return i
		}
	}
	return -1
}

// politely fetches a skills.sh page, one request at a time with a pause.
func (e *env) page(u string) []string {
	b, code, err := e.get(u)
	time.Sleep(300 * time.Millisecond)
	if err != nil || code != 200 {
		return nil
	}
	return lines(b)
}

func verdicts(ls []string) map[string]string {
	out := map[string]string{}
	i := index(ls, "Security Audits", 0)
	if i < 0 {
		return out
	}
	for _, a := range auditors {
		if j := index(ls, a[1], i); j > 0 && j+1 < len(ls) && verdictRe.MatchString(ls[j+1]) {
			out[a[1]] = ls[j+1]
		}
	}
	return out
}

func detail(ls []string, label string, a *Audit) {
	a.Findings = []Finding{}
	if ls == nil {
		return
	}
	if i := index(ls, "Audited by", 0); i >= 0 && i+3 < len(ls) && ls[i+2] == "on" {
		d := ls[i+3]
		a.Date = &d
	}
	r := index(ls, "Risk Level:", 0)
	if r >= 0 && r+1 < len(ls) {
		risk := ls[r+1]
		a.Risk = &risk
	}
	switch label {
	case "Snyk":
		for _, l := range ls {
			if m := snykCode.FindStringSubmatch(l); m != nil && !hasCode(a.Findings, m[1]) {
				a.Findings = append(a.Findings, Finding{m[1], m[2]})
			}
		}
	case "Gen Agent Trust Hub":
		end := index(ls, "Full Analysis", 0)
		for k := r + 2; r >= 0 && k < end; k++ {
			if hubCode.MatchString(ls[k]) {
				a.Findings = append(a.Findings, Finding{ls[k], strings.ToLower(strings.ReplaceAll(ls[k], "_", " "))})
			}
		}
	}
}

func hasCode(fs []Finding, c string) bool {
	for _, f := range fs {
		if f.Code == c {
			return true
		}
	}
	return false
}

func (e *env) lastChanged(repo, path string) *Changed {
	var cs []struct {
		SHA    string `json:"sha"`
		Commit struct {
			Committer struct {
				Date string `json:"date"`
			} `json:"committer"`
		} `json:"commit"`
	}
	if err := e.getJSON("https://api.github.com/repos/"+repo+"/commits?per_page=1&path="+url.QueryEscape(path), &cs); err != nil || len(cs) == 0 {
		return nil
	}
	return &Changed{Date: cs[0].Commit.Committer.Date, SHA: cs[0].SHA[:7]}
}

func version(auditDate *string, ch *Changed) string {
	if auditDate == nil || ch == nil {
		return "unknown"
	}
	ad, err1 := time.Parse("Jan 2, 2006", *auditDate)
	cd, err2 := time.Parse("2006-01-02", ch.Date[:10])
	switch {
	case err1 != nil || err2 != nil:
		return "unknown"
	case cd.After(ad):
		return "older"
	case cd.Equal(ad):
		return "same-day"
	}
	return "current"
}

var scriptFile = regexp.MustCompile(`\.(sh|bash|ps1|py|js|mjs|ts|md)$`)

func read(e *env) error {
	var mds struct {
		Skills map[string]SkillMd `json:"skills"`
	}
	if err := readJSON("data/skillmd.json", &mds); err != nil {
		return fmt.Errorf("run `skillaudit files` first: %w", err)
	}
	out := struct {
		GeneratedAt string           `json:"generatedAt"`
		Skills      map[string]Entry `json:"skills"`
	}{now(), map[string]Entry{}}

	for _, s := range e.skills {
		base := "https://www.skills.sh/" + strings.ToLower(s.Repo) + "/" + s.Name
		main := e.page(base)
		v := verdicts(main)
		md, hasMd := mds.Skills[s.ID]
		var ch *Changed
		if hasMd {
			ch = e.lastChanged(s.Repo, md.Path)
		}
		audits := []Audit{}
		for _, a := range auditors {
			verdict, ok := v[a[1]]
			if !ok {
				continue
			}
			au := Audit{Auditor: a[1], Verdict: verdict, URL: base + "/security/" + a[0]}
			detail(e.page(au.URL), a[1], &au)
			au.Version = version(au.Date, ch)
			audits = append(audits, au)
		}
		entry := Entry{SkillsSh: base, Listed: main != nil, Audits: audits, SkillMdChanged: ch}
		if hasMd {
			dir := strings.TrimSuffix(strings.TrimSuffix(md.Path, "SKILL.md"), "/")
			paths := []string{md.Path}
			for _, f := range md.Files {
				if scriptFile.MatchString(f) && len(paths) < 13 {
					if dir != "" {
						f = dir + "/" + f
					}
					paths = append(paths, f)
				}
			}
			var blobs []string
			for _, p := range paths {
				if b, code, err := e.get(raw(s.Repo, p)); err == nil && code == 200 {
					blobs = append(blobs, string(b))
				}
			}
			m := manifest(blobs)
			entry.Reads, entry.FilesRead = &m, len(blobs)
		}
		out.Skills[s.ID] = entry

		var sum []string
		for _, a := range audits {
			x := a.Auditor[strings.LastIndex(a.Auditor, " ")+1:] + ":" + a.Verdict
			if a.Version == "older" {
				x += "(old)"
			}
			sum = append(sum, x)
		}
		status := strings.Join(sum, " ")
		if status == "" {
			status = map[bool]string{true: "no audits", false: "NOT ON skills.sh"}[main != nil]
		}
		fmt.Printf("%-38s %s\n", s.ID, status)
	}
	withAudits := 0
	for _, en := range out.Skills {
		if len(en.Audits) > 0 {
			withAudits++
		}
	}
	fmt.Printf("read: audits for %d of %d skills\n", withAudits, len(e.skills))
	if err := enough("read (skills.sh audits)", withAudits, len(e.skills)); err != nil {
		return err
	}
	return writeJSON("data/audits.json", out)
}
