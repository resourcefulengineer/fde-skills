package main

import (
	"regexp"
	"sort"
	"strings"
)

// Manifest is what a skill's text tells an agent to do. It comes from reading, not running:
// a command in an example block counts the same as one the skill really executes.
type Manifest struct {
	Commands  []string `json:"commands"`
	Domains   []string `json:"domains"`
	Env       []string `json:"env"`
	Sensitive []string `json:"sensitive"`
	Risky     []string `json:"risky"`
}

type rule struct {
	re    *regexp.Regexp
	label string
}

func r(pattern, label string) rule { return rule{regexp.MustCompile(pattern), label} }

var sensitive = []rule{
	r(`~/\.ssh\b|\bid_rsa\b|\bid_ed25519\b`, "SSH keys"),
	r(`(?i)~/\.aws\b|aws_secret_access_key|\.aws/credentials`, "AWS credentials"),
	r(`(?i)~/\.kube\b|kubeconfig`, "Kubernetes config"),
	r("(^|[\\s\"'`(])\\.env\\b", ".env files"),
	r(`~/\.claude\b|~/\.codex\b`, "agent history"),
	r(`_history\b|\.zsh_history|\.bash_history`, "shell history"),
	r(`~/\.config\b`, "~/.config"),
	r(`/etc/(passwd|shadow|sudoers)`, "system accounts"),
	r(`(?i)keychain|credential manager|1password|\bop read\b`, "password stores"),
}

var risky = []rule{
	r(`(?i)(curl|wget)\b[^\n|]*\|\s*(sudo\s+)?(sh|bash|zsh|python3?)\b|\b(irm|iwr|Invoke-WebRequest)\b[^\n|]*\|\s*iex\b`, "Pipes a download into a shell"),
	r(`\bsudo\b`, "Uses sudo"),
	r(`(?i)\brm\s+-[a-z]*r[a-z]*f|\brm\s+-[a-z]*f[a-z]*r`, "Recursive delete (rm -rf)"),
	r(`\bterraform\s+(apply|destroy)\b`, "terraform apply/destroy"),
	r(`\bkubectl\s+(delete|apply|drain|cordon)\b`, "Changes a cluster (kubectl apply/delete)"),
	r(`(?i)\b(DROP|TRUNCATE)\s+(TABLE|DATABASE|SCHEMA)\b|\bDELETE\s+FROM\b`, "Destructive SQL"),
	r(`\bgit\s+push\b[^\n]*(--force|-f\b)`, "Force-pushes git"),
	r(`\bchmod\s+(\+x|7[0-7]{2})`, "Makes files executable"),
	r(`\b(ssh|scp)\s+[\w.-]+@`, "Connects over SSH"),
	r(`\baws\s+[a-z0-9-]+\s+(delete|terminate|remove)-`, "Deletes AWS resources"),
	r(`\bgcloud\s+[\w\s-]*\b(delete|destroy)\b`, "Deletes GCP resources"),
}

var (
	fence      = regexp.MustCompile("(?s)```([\\w-]*)\\n(.*?)```")
	shellLang  = regexp.MustCompile(`(?i)^(bash|sh|shell|zsh|console|terminal|powershell|ps1|pwsh)$`)
	prompt     = regexp.MustCompile(`^\s*(\$|>|PS>)\s*`)
	splitter   = regexp.MustCompile(`\s*(?:&&|\|\||\||;)\s*`)
	prefix     = regexp.MustCompile(`^(sudo|env\s+\S+=\S+)\s+`)
	cmdWord    = regexp.MustCompile(`^[a-z][a-z0-9_-]{1,30}$|^[A-Z][a-z]+-[A-Z]\w+$`)
	notCommand = regexp.MustCompile(`^(if|then|fi|do|done|for|while|else|echo|cd|export|set|true|false|end)$`)
	urlHost    = regexp.MustCompile(`(?i)https?://([a-z0-9.-]+\.[a-z]{2,})`)
	exampleDom = regexp.MustCompile(`(^|\.)example\.(com|org|net)$|^localhost$`)
	envRef     = regexp.MustCompile(`\$\{?([A-Z][A-Z0-9_]{2,})\}?|process\.env\.([A-Z][A-Z0-9_]+)|os\.environ(?:\.get)?\(?\[?["']([A-Z][A-Z0-9_]+)`)
	envSecret  = regexp.MustCompile(`KEY|TOKEN|SECRET|PASSWORD|PASSWD|CREDENTIAL|AUTH|_URL|_HOST|_USER`)
	envVendor  = regexp.MustCompile(`^(AWS|GOOGLE|GCP|CLOUDSDK|AZURE|ARM|GOVC|DD|DATADOG|ANTHROPIC|OPENAI|DATABRICKS|SNOWFLAKE|PG|KUBE|LANGFUSE|SUPABASE|GITHUB|GH)_`)
	cctld      = regexp.MustCompile(`\.(co|com|org|net|gov|ac)\.[a-z]{2}$`)
)

func manifest(blobs []string) Manifest {
	all := strings.Join(blobs, "\n")

	counts := map[string]int{}
	for _, b := range blobs {
		for _, m := range fence.FindAllStringSubmatch(b, -1) {
			if !shellLang.MatchString(m[1]) {
				continue
			}
			for _, line := range strings.Split(m[2], "\n") {
				line = strings.TrimSpace(prompt.ReplaceAllString(line, ""))
				if line == "" || strings.HasPrefix(line, "#") {
					continue
				}
				for _, part := range splitter.Split(line, -1) {
					f := strings.Fields(prefix.ReplaceAllString(part, ""))
					if len(f) > 0 && cmdWord.MatchString(f[0]) && !notCommand.MatchString(f[0]) {
						counts[f[0]]++
					}
				}
			}
		}
	}
	commands := keysByCount(counts, 14)

	domSet := map[string]bool{}
	for _, m := range urlHost.FindAllStringSubmatch(all, -1) {
		h := strings.ToLower(m[1])
		if exampleDom.MatchString(h) {
			continue
		}
		p := strings.Split(h, ".")
		n := 2
		if cctld.MatchString(h) {
			n = 3
		}
		if len(p) > n {
			p = p[len(p)-n:]
		}
		domSet[strings.Join(p, ".")] = true
	}

	envSet := map[string]bool{}
	for _, m := range envRef.FindAllStringSubmatch(all, -1) {
		v := m[1] + m[2] + m[3]
		if envSecret.MatchString(v) || envVendor.MatchString(v) {
			envSet[v] = true
		}
	}

	return Manifest{
		Commands:  commands,
		Domains:   sorted(domSet, 20),
		Env:       sorted(envSet, 20),
		Sensitive: matching(sensitive, all),
		Risky:     matching(risky, all),
	}
}

func matching(rules []rule, s string) []string {
	out := []string{}
	for _, x := range rules {
		if x.re.MatchString(s) {
			out = append(out, x.label)
		}
	}
	return out
}

func sorted(set map[string]bool, max int) []string {
	out := []string{}
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	if len(out) > max {
		out = out[:max]
	}
	return out
}

func keysByCount(m map[string]int, max int) []string {
	out := []string{}
	for k := range m {
		out = append(out, k)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if m[out[i]] != m[out[j]] {
			return m[out[i]] > m[out[j]]
		}
		return out[i] < out[j]
	})
	if len(out) > max {
		out = out[:max]
	}
	return out
}
